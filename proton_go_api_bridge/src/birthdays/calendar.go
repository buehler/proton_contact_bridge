package birthdays

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ProtonMail/go-proton-api"
	"github.com/ProtonMail/gopenpgp/v2/crypto"

	"proton_go_api_bridge/native/auth"
)

var (
	errCalendarAccess  = errors.New("no usable writable calendar membership")
	errDuplicateSeries = errors.New("multiple events match the birthday series UID")
)

type Calendar struct {
	ID         string
	Name       string
	Selectable bool
}

func calendarLabel(calendar proton.Calendar, memberName string) string {
	if memberName != "" {
		return memberName
	}
	if calendar.DisplayName != "" {
		return calendar.DisplayName
	}
	return calendar.Name
}

func canSelect(calendar proton.Calendar) bool {
	const disabled = 1<<5 | 1<<6
	badFlags := proton.CalendarFlagResetNeeded | proton.CalendarFlagIncompleteSetup | proton.CalendarFlagLostAccess | disabled
	return calendar.Type == proton.CalendarTypeNormal && calendar.Flags&badFlags == 0
}

func Calendars(ctx context.Context) ([]Calendar, error) {
	var calendars []Calendar
	err := auth.Instance.WithClient(func(client *proton.Client) error {
		result, err := auth.GetCalendarsWithMembers(ctx, client)
		if err != nil {
			return err
		}
		for _, entry := range result {
			var memberName string
			if len(entry.Members) != 0 {
				memberName = entry.Members[0].Name
			}
			calendars = append(calendars, Calendar{
				ID: entry.ID, Name: calendarLabel(entry.Calendar, memberName), Selectable: canSelect(entry.Calendar),
			})
		}
		return nil
	})
	return calendars, err
}

type calendarAccess struct {
	memberID   string
	memberName string
	address    *crypto.KeyRing
	keys       *crypto.KeyRing
	primary    *crypto.KeyRing
}

func (c calendarAccess) clear() {
	if c.keys != nil {
		c.keys.ClearPrivateParams()
	}
}

func writableMember(member proton.CalendarMember) bool {
	// The membership mask follows Proton Calendar's wire values. The fork's
	// CalendarPermission constants currently use a different bit order.
	const canWrite = 1<<0 | 1<<1 | 1<<4 // Superowner, owner, write.
	return member.Permissions&canWrite != 0
}

func getCalendarAccess(ctx context.Context, client *proton.Client, addresses map[string]*crypto.KeyRing, calendarID string, unlock bool) (calendarAccess, error) {
	if !unlock {
		members, err := client.GetCalendarMembers(ctx, calendarID)
		if err != nil {
			return calendarAccess{}, err
		}
		for _, member := range members {
			if writableMember(member) && addresses[member.AddressID] != nil {
				return calendarAccess{memberID: member.ID}, nil
			}
		}
		return calendarAccess{}, errCalendarAccess
	}

	data, err := client.GetCalendarBootstrap(ctx, calendarID)
	if err != nil {
		return calendarAccess{}, err
	}
	for _, member := range data.Members {
		addr := addresses[member.AddressID]
		if !writableMember(member) || addr == nil {
			continue
		}
		passphrase, err := data.Passphrase.Decrypt(member.ID, addr)
		if err != nil {
			continue
		}
		access := unlockCalendar(data, passphrase)
		clear(passphrase)
		if access.primary != nil {
			access.memberID, access.memberName, access.address = member.ID, member.Name, addr
			return access, nil
		}
		access.clear()
	}
	return calendarAccess{}, errCalendarAccess
}

func unlockCalendar(data proton.CalendarBootstrap, passphrase []byte) calendarAccess {
	keys, _ := crypto.NewKeyRing(nil)
	access := calendarAccess{keys: keys}
	for _, key := range data.Keys {
		if key.PassphraseID != data.Passphrase.ID {
			continue
		}
		unlocked, err := key.Unlock(passphrase)
		if err != nil {
			continue
		}
		if err := keys.AddKey(unlocked); err != nil {
			unlocked.ClearPrivateParams()
			continue
		}
		const activePrimary = proton.CalendarKeyFlagActive | proton.CalendarKeyFlagPrimary
		if key.Flags&activePrimary == activePrimary {
			access.primary, _ = crypto.NewKeyRing(unlocked)
		}
	}
	if access.primary != nil && !access.primary.CanEncrypt() {
		access.primary = nil
	}
	return access
}

func findSeries(ctx context.Context, client *proton.Client, calendarID, uid string) (*proton.CalendarEvent, error) {
	const pageSize = 50
	var master *proton.CalendarEvent
	for page := 0; ; page++ {
		events, err := client.GetCalendarEventsPage(ctx, calendarID, page, pageSize, url.Values{"UID": {uid}})
		if err != nil {
			return nil, err
		}
		for _, event := range events.Events {
			if event.UID != uid || event.RecurrenceID != nil || event.ID == "" ||
				(event.CalendarID != "" && event.CalendarID != calendarID) {
				continue
			}
			if master != nil && master.ID != event.ID {
				return nil, errDuplicateSeries
			}
			master = &event
		}
		if events.More != nil {
			if *events.More == 0 {
				return master, nil
			}
		} else if len(events.Events) < pageSize {
			return master, nil
		}
		if len(events.Events) == 0 {
			return nil, errors.New("Proton returned an empty calendar page with more events")
		}
	}
}

func notFound(err error) bool {
	var apiError *proton.APIError
	return errors.As(err, &apiError) && apiError.Status == http.StatusNotFound
}

func (c calendarAccess) prepare(uid, title string, start time.Time, existing *proton.CalendarEvent) (proton.PreparedCalendarEvent, error) {
	stamp := time.Now().UTC().Format("20060102T150405Z")
	created := stamp
	if existing != nil && existing.CreateTime > 0 {
		created = time.Unix(existing.CreateTime, 0).UTC().Format("20060102T150405Z")
	}
	sharedFields := []string{
		"DTSTART;VALUE=DATE:" + start.Format("20060102"),
		"DTEND;VALUE=DATE:" + start.AddDate(0, 0, 1).Format("20060102"),
		"RRULE:FREQ=YEARLY", "SEQUENCE:0", "CREATED:" + created, "LAST-MODIFIED:" + stamp,
	}
	if exclusions := recurrenceExdates(existing, start); exclusions != "" {
		sharedFields = append(sharedFields, exclusions)
	}
	shared := icsPart(uid, stamp, sharedFields...)
	private := icsPart(uid, stamp, "SUMMARY:"+escapeICSText(title))
	calendar := icsPart(uid, stamp, "STATUS:CONFIRMED", "TRANSP:TRANSPARENT")

	sharedCard, err := c.sign(shared)
	if err != nil {
		return proton.PreparedCalendarEvent{}, err
	}
	calendarCard, err := c.sign(calendar)
	if err != nil {
		return proton.PreparedCalendarEvent{}, err
	}
	privateCard, err := c.sign(private)
	if err != nil {
		return proton.PreparedCalendarEvent{}, err
	}

	var packet []byte
	var session *crypto.SessionKey
	if existing == nil {
		session, err = crypto.GenerateSessionKey()
	} else {
		packet, err = base64.StdEncoding.DecodeString(existing.SharedKeyPacket)
		if err == nil {
			session, err = c.keys.DecryptSessionKey(packet)
		}
	}
	if err != nil {
		return proton.PreparedCalendarEvent{}, fmt.Errorf("open calendar event session key: %w", err)
	}
	defer clear(session.Key)
	data, err := session.Encrypt(crypto.NewPlainMessageFromString(private))
	if err != nil {
		return proton.PreparedCalendarEvent{}, err
	}
	result := proton.PreparedCalendarEvent{
		CalendarEventContent: []proton.CalendarEventContent{calendarCard},
	}
	if existing == nil {
		packet, err = c.primary.EncryptSessionKey(session)
		if err != nil {
			return proton.PreparedCalendarEvent{}, err
		}
		result.SharedKeyPacket = base64.StdEncoding.EncodeToString(packet)
		result.Notifications = []proton.CalendarNotification{}
	} else {
		result.Notifications = existing.Notifications
	}
	privateCard.Type |= proton.CalendarEventTypeEncrypted
	privateCard.Data = base64.StdEncoding.EncodeToString(data)
	result.SharedEventContent = []proton.CalendarEventContent{sharedCard, privateCard}
	return result, nil
}

func (c calendarAccess) sign(data string) (proton.CalendarEventContent, error) {
	signature, err := c.address.SignDetached(crypto.NewPlainMessageFromString(data))
	if err != nil {
		return proton.CalendarEventContent{}, err
	}
	armor, err := signature.GetArmored()
	return proton.CalendarEventContent{Type: proton.CalendarEventTypeSigned, Data: data, Signature: armor}, err
}

func icsPart(uid, stamp string, fields ...string) string {
	lines := []string{"BEGIN:VCALENDAR", "PRODID:-//cbue.dev//KinCrypt//EN", "VERSION:2.0", "BEGIN:VEVENT"}
	lines = append(lines, fields...)
	lines = append(lines, "UID:"+uid, "DTSTAMP:"+stamp, "END:VEVENT", "END:VCALENDAR")
	var result strings.Builder
	for _, line := range lines {
		width := 0
		for _, char := range line {
			size := utf8.RuneLen(char)
			if width+size > 75 {
				result.WriteString("\r\n ")
				width = 1
			}
			result.WriteRune(char)
			width += size
		}
		result.WriteString("\r\n")
	}
	return result.String()
}

var icsTextEscaper = strings.NewReplacer("\\", "\\\\", "\r\n", "\\n", "\r", "\\n", "\n", "\\n", ";", "\\;", ",", "\\,")

func escapeICSText(value string) string {
	return icsTextEscaper.Replace(value)
}
