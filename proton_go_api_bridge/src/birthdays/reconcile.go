package birthdays

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ProtonMail/go-proton-api"
	"github.com/ProtonMail/gopenpgp/v2/crypto"
	"github.com/emersion/go-vcard"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"proton_go_api_bridge/native/auth"
	"proton_go_api_bridge/native/database/models"
	"proton_go_api_bridge/native/utils"
)

var (
	uidNamespace      = uuid.MustParse("c92371e5-8c93-4f65-baea-44a6592a4a3d")
	errCreateSettling = errors.New("an interrupted calendar create may still be settling")
)

const createTimeout = 20 * time.Second
const createLookupGrace = time.Minute

func createMayStillCommit(record models.BirthdaySeries) bool {
	return record.CreateAttemptedAt != 0 &&
		time.Since(time.Unix(record.CreateAttemptedAt, 0)) < createLookupGrace
}

type seriesKey struct {
	contactID string
	kind      string
}

type desiredSeries struct {
	key   seriesKey
	title string
	month time.Month
	day   int
}

func (d desiredSeries) matchesDate(date time.Time) bool {
	return d.month == date.Month() && d.day == date.Day()
}

func (d desiredSeries) nextDate() time.Time {
	today := time.Now()
	year, month, day := today.Date()
	today = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	for {
		date := time.Date(year, d.month, d.day, 0, 0, 0, 0, time.UTC)
		if d.matchesDate(date) && !date.Before(today) {
			return date
		}
		year++
	}
}

type reconciliation struct {
	ctx       context.Context
	db        *gorm.DB
	settings  *models.BirthdaySync
	client    *proton.Client
	addresses map[string]*crypto.KeyRing
	progress  func(int, int)

	targetAccess  calendarAccess
	deleteMembers map[string]string
}

func (r *reconciliation) loadDesired() ([]desiredSeries, map[seriesKey]bool, error) {
	var contacts []models.Contact
	if err := r.db.Select("id", "decrypted_v_card").Order("id").Find(&contacts).Error; err != nil {
		return nil, nil, err
	}
	var desired []desiredSeries
	unreadable := make(map[seriesKey]bool)
	for _, contact := range contacts {
		card, err := vcard.NewDecoder(strings.NewReader(contact.DecryptedVCard)).Decode()
		for _, dateKind := range []struct{ kind, field, label string }{
			{"birthday", vcard.FieldBirthday, "Birthday"},
			{"anniversary", vcard.FieldAnniversary, "Anniversary"},
		} {
			key := seriesKey{contact.ID, dateKind.kind}
			if err != nil {
				unreadable[key] = true
				continue
			}
			field := card.Get(dateKind.field)
			if field == nil || strings.TrimSpace(field.Value) == "" {
				continue
			}
			_, month, day, ok := utils.ParseContactDate(field.Value)
			if !ok {
				unreadable[key] = true
				continue
			}
			title := dateKind.label
			if name := strings.TrimSpace(card.PreferredValue(vcard.FieldFormattedName)); name != "" {
				title += ": " + name
			}
			desired = append(desired, desiredSeries{key, title, month, day})
		}
	}
	return desired, unreadable, nil
}

func (r *reconciliation) records() ([]models.BirthdaySeries, error) {
	var records []models.BirthdaySeries
	err := r.db.Where("account_id = ?", r.settings.AccountID).Order("uid").Find(&records).Error
	return records, err
}

func (r *reconciliation) sync() error {
	desired, unreadable, err := r.loadDesired()
	if err != nil {
		return err
	}
	if err := r.pollCalendar(); err != nil {
		return err
	}
	records, err := r.records()
	if err != nil {
		return err
	}

	current := make(map[seriesKey]models.BirthdaySeries, len(records))
	for _, record := range records {
		if record.CalendarID == r.settings.CalendarID {
			current[seriesKey{record.ContactID, record.Kind}] = record
		}
	}
	wanted := make(map[seriesKey]bool, len(desired))
	synced := make(map[seriesKey]bool, len(desired))
	for _, series := range desired {
		wanted[series.key] = true
	}

	// Only remove the old copy of a still-wanted series after its replacement
	// has been confirmed. Unparseable source dates are kept for a later sync.
	var cleanup []models.BirthdaySeries
	for _, record := range records {
		key := seriesKey{record.ContactID, record.Kind}
		if !unreadable[key] && (!wanted[key] || record.CalendarID != r.settings.CalendarID) {
			cleanup = append(cleanup, record)
		}
	}
	total, processed := len(desired)+len(cleanup), 0
	r.progress(processed, total)
	defer func() { r.targetAccess.clear() }()

	var failures []error
	for _, series := range desired {
		if err := r.ctx.Err(); err != nil {
			return err
		}
		record := current[series.key]
		if err := r.upsert(series, record); err != nil {
			if stopAfter(err) {
				return err
			}
			failures = append(failures, err)
		} else {
			synced[series.key] = true
		}
		processed++
		r.progress(processed, total)
	}

	r.deleteMembers = make(map[string]string)
	for _, record := range cleanup {
		key := seriesKey{record.ContactID, record.Kind}
		if !wanted[key] || synced[key] {
			if err := r.remove(record); err != nil {
				if stopAfter(err) {
					return err
				}
				failures = append(failures, err)
			}
		}
		processed++
		r.progress(processed, total)
	}
	return errors.Join(failures...)
}

func (r *reconciliation) reset() error {
	records, err := r.records()
	if err != nil {
		return err
	}
	r.progress(0, len(records))
	r.deleteMembers = make(map[string]string)
	var failures []error
	for index, record := range records {
		if err := r.remove(record); err != nil {
			if stopAfter(err) {
				return err
			}
			failures = append(failures, err)
		}
		r.progress(index+1, len(records))
	}
	if err := errors.Join(failures...); err != nil {
		return err
	}
	if err := r.db.Delete(r.settings).Error; err != nil {
		return err
	}
	*r.settings = models.BirthdaySync{}
	return nil
}

func stopAfter(err error) bool {
	var apiErr *proton.APIError
	var netErr *proton.NetError
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded), errors.Is(err, errCalendarAccess):
		return true
	case errors.As(err, &netErr):
		return true
	case errors.As(err, &apiErr):
		return apiErr.Status == 401 || apiErr.Status == 429 || apiErr.Status >= 500
	default:
		return false
	}
}

func (r *reconciliation) pollCalendar() error {
	calendarID := r.settings.CalendarID
	if r.settings.Cursor == "" {
		return r.rebaseCursor()
	}
	for {
		delta, err := r.client.GetCalendarModelEvents(r.ctx, calendarID, r.settings.Cursor)
		if notFound(err) || (err == nil && delta.Refresh != 0) {
			return r.rebaseCursor()
		}
		if err != nil {
			return err
		}
		if delta.CalendarModelEventID == "" {
			return r.rebaseCursor()
		}
		if delta.More != 0 && delta.CalendarModelEventID == r.settings.Cursor {
			return errors.New("Proton returned a non-advancing calendar change cursor")
		}
		var deletedIDs []string
		for _, change := range delta.CalendarEvents {
			if change.Action == proton.EventDelete && change.ID != "" {
				deletedIDs = append(deletedIDs, change.ID)
			}
		}
		if len(deletedIDs) != 0 || delta.CalendarModelEventID != r.settings.Cursor {
			err := r.db.Transaction(func(tx *gorm.DB) error {
				if len(deletedIDs) != 0 {
					err := tx.Model(&models.BirthdaySeries{}).
						Where("account_id = ? AND calendar_id = ? AND event_id IN ?", r.settings.AccountID, calendarID, deletedIDs).
						Update("needs_lookup", true).Error
					if err != nil {
						return err
					}
				}
				return tx.Model(r.settings).Update("cursor", delta.CalendarModelEventID).Error
			})
			if err != nil {
				return err
			}
			r.settings.Cursor = delta.CalendarModelEventID
		}
		if delta.More == 0 {
			return nil
		}
	}
}

func (r *reconciliation) rebaseCursor() error {
	cursor, err := r.client.GetLatestCalendarModelEventID(r.ctx, r.settings.CalendarID)
	if err != nil {
		return err
	}
	if cursor == "" {
		return errors.New("Proton returned no calendar change cursor")
	}
	err = r.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&models.BirthdaySeries{}).
			Where("account_id = ? AND calendar_id = ?", r.settings.AccountID, r.settings.CalendarID).
			Update("needs_lookup", true).Error
		if err != nil {
			return err
		}
		return tx.Model(r.settings).Update("cursor", cursor).Error
	})
	if err == nil {
		r.settings.Cursor = cursor
	}
	return err
}

func (r *reconciliation) upsert(desired desiredSeries, record models.BirthdaySeries) error {
	if record.UID == "" {
		input := strings.Join([]string{r.settings.AccountID, r.settings.CalendarID, desired.key.contactID, desired.key.kind}, "\x00")
		record = models.BirthdaySeries{
			UID:       uuid.NewSHA1(uidNamespace, []byte(input)).String() + "@cbue.dev",
			AccountID: r.settings.AccountID, CalendarID: r.settings.CalendarID,
			ContactID: desired.key.contactID, Kind: desired.key.kind, NeedsLookup: true,
		}
	}
	start, err := time.Parse(time.DateOnly, record.StartDate)
	sameDate := err == nil && desired.matchesDate(start)
	if record.EventID != "" && !record.NeedsLookup && sameDate && record.Title == desired.title {
		return nil
	}

	event, err := r.resolve(record)
	if err != nil {
		return err
	}
	if event != nil && event.RecurrenceID != nil {
		return errors.New("calendar event ID now points to an occurrence")
	}
	if !sameDate {
		start = desired.nextDate()
	}

	if r.targetAccess.primary == nil {
		r.targetAccess, err = getCalendarAccess(r.ctx, r.client, r.addresses, record.CalendarID, true)
		if err != nil {
			return err
		}
	}

	if event == nil && createMayStillCommit(record) {
		return errCreateSettling
	}
	if event != nil {
		if event.SharedKeyPacket == "" || len(event.SharedEvents) == 0 {
			full, err := r.client.GetCalendarEvent(r.ctx, record.CalendarID, event.ID)
			if err != nil {
				return err
			}
			event = &full
		}
		if event.UID != record.UID || event.RecurrenceID != nil {
			return errors.New("calendar series identity changed")
		}
		if bool(event.FullDay) && event.StartTime > 0 {
			remoteStart := time.Unix(event.StartTime, 0).UTC()
			if desired.matchesDate(remoteStart) {
				start = remoteStart
			}
		}
		// Remember adopted series before an update so reset can still remove
		// them if the process stops during the update.
		record.EventID = event.ID
		if err := r.db.Save(&record).Error; err != nil {
			return err
		}
		if matchesSeries(*event, desired, r.targetAccess) {
			return r.markApplied(record, event.ID, start, desired.title)
		}
	}

	payload, err := r.targetAccess.prepare(record.UID, desired.title, start, event)
	if err != nil {
		return err
	}
	var result proton.CalendarEvent
	if event == nil {
		// Persist intent before writing so an interrupted create can be recovered
		// by UID even if the source contact was deleted in the meantime.
		record.EventID, record.NeedsLookup = "", true
		record.StartDate, record.CreateAttemptedAt = start.Format(time.DateOnly), time.Now().Unix()
		if err := r.db.Save(&record).Error; err != nil {
			return err
		}
		createCtx, cancel := context.WithTimeout(auth.CalendarCreateContext(r.ctx), createTimeout)
		result, err = r.client.CreateCalendarEvent(createCtx, record.CalendarID, r.targetAccess.memberID, payload)
		if err != nil && errors.Is(createCtx.Err(), context.DeadlineExceeded) {
			err = context.DeadlineExceeded
		}
		cancel()
	} else {
		result, err = r.client.UpdateCalendarEvent(r.ctx, record.CalendarID, r.targetAccess.memberID, event.ID, payload)
	}
	if err != nil {
		return err
	}
	if result.ID == "" || (result.UID != "" && result.UID != record.UID) {
		return errors.New("Proton returned an unexpected calendar series")
	}
	return r.markApplied(record, result.ID, start, desired.title)
}

func (r *reconciliation) markApplied(record models.BirthdaySeries, eventID string, start time.Time, title string) error {
	record.EventID, record.StartDate, record.Title = eventID, start.Format(time.DateOnly), title
	record.NeedsLookup, record.CreateAttemptedAt = false, 0
	return r.db.Save(&record).Error
}

func (r *reconciliation) resolve(record models.BirthdaySeries) (*proton.CalendarEvent, error) {
	if !record.NeedsLookup && record.EventID != "" {
		event, err := r.client.GetCalendarEvent(r.ctx, record.CalendarID, record.EventID)
		if !notFound(err) {
			return &event, err
		}
	}
	return findSeries(r.ctx, r.client, record.CalendarID, record.UID)
}

func (r *reconciliation) remove(record models.BirthdaySeries) error {
	if err := r.ctx.Err(); err != nil {
		return err
	}
	// When a create was interrupted, the remote series may exist before its
	// ID was saved. Use the same UID to resolve reset and switch cleanup.
	eventID := record.EventID
	if record.NeedsLookup || eventID == "" {
		event, err := findSeries(r.ctx, r.client, record.CalendarID, record.UID)
		if err != nil {
			return err
		}
		if event == nil {
			if createMayStillCommit(record) {
				return errCreateSettling
			}
			return r.db.Delete(&record).Error
		}
		eventID = event.ID
	}

	memberID := r.deleteMembers[record.CalendarID]
	if memberID == "" {
		access, err := getCalendarAccess(r.ctx, r.client, r.addresses, record.CalendarID, false)
		if err != nil {
			if !stopAfter(err) || errors.Is(err, errCalendarAccess) {
				event, lookupErr := findSeries(r.ctx, r.client, record.CalendarID, record.UID)
				if lookupErr == nil && event == nil {
					return r.db.Delete(&record).Error
				}
				return errors.Join(err, lookupErr)
			}
			return err
		}
		memberID = access.memberID
		r.deleteMembers[record.CalendarID] = memberID
	}
	err := r.client.DeleteCalendarEvent(auth.CalendarDeleteContext(r.ctx, memberID), record.CalendarID, eventID)
	if err != nil {
		if stopAfter(err) {
			return err
		}
		event, lookupErr := findSeries(r.ctx, r.client, record.CalendarID, record.UID)
		if lookupErr != nil || event != nil {
			return errors.Join(err, lookupErr)
		}
	}
	return r.db.Delete(&record).Error
}

func matchesSeries(event proton.CalendarEvent, desired desiredSeries, access calendarAccess) bool {
	if !bool(event.FullDay) || event.StartTime == 0 || event.EndTime-event.StartTime != 86400 ||
		!desired.matchesDate(time.Unix(event.StartTime, 0).UTC()) {
		return false
	}
	rule, ok := event.RRule.(string)
	if !ok || strings.TrimPrefix(rule, "RRULE:") != "FREQ=YEARLY" {
		return false
	}
	packet, err := base64.StdEncoding.DecodeString(event.SharedKeyPacket)
	if err != nil {
		return false
	}
	for _, part := range event.SharedEvents {
		if part.Type&proton.CalendarEventTypeEncrypted == 0 || part.Decode(access.keys, access.address, packet) != nil {
			continue
		}
		titleLine := "SUMMARY:" + escapeICSText(desired.title)
		// Unfold iCalendar before comparing its escaped text value.
		ics := strings.NewReplacer("\r\n ", "", "\r\n\t", "", "\r\n", "\n").Replace(part.Data)
		for line := range strings.SplitSeq(ics, "\n") {
			if line == titleLine {
				return true
			}
		}
	}
	return false
}

// Preserve skipped occurrences when an update only changes a series' title.
func recurrenceExdates(event *proton.CalendarEvent, start time.Time) string {
	if event == nil || !time.Unix(event.StartTime, 0).UTC().Equal(start) {
		return ""
	}
	var dates []string
	for _, value := range event.Exdates {
		var timestamp int64
		switch v := value.(type) {
		case float64:
			timestamp = int64(v)
		case string:
			timestamp, _ = strconv.ParseInt(v, 10, 64)
		}
		if timestamp > 0 {
			dates = append(dates, time.Unix(timestamp, 0).UTC().Format("20060102"))
		}
	}
	if len(dates) == 0 {
		return ""
	}
	return fmt.Sprintf("EXDATE;VALUE=DATE:%s", strings.Join(dates, ","))
}
