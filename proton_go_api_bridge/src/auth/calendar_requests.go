package auth

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/ProtonMail/go-proton-api"
	"github.com/go-resty/resty/v2"
)

type calendarRequestKey struct{}
type calendarListResultKey struct{}

type CalendarWithMembers struct {
	proton.Calendar
	Members []proton.CalendarMember
}

type calendarListResult struct {
	Calendars []CalendarWithMembers
}

// GetCalendarsWithMembers preserves the member metadata omitted by the
// pinned client's calendar type without making a separate request per calendar.
func GetCalendarsWithMembers(ctx context.Context, client *proton.Client) ([]CalendarWithMembers, error) {
	var result calendarListResult
	_, err := client.GetCalendars(context.WithValue(ctx, calendarListResultKey{}, &result))
	return result.Calendars, err
}

type calendarRequest struct {
	create   bool
	memberID string
}

func CalendarCreateContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, calendarRequestKey{}, calendarRequest{create: true})
}

func CalendarDeleteContext(ctx context.Context, memberID string) context.Context {
	return context.WithValue(ctx, calendarRequestKey{}, calendarRequest{memberID: memberID})
}

func prepareCalendarRequest(_ *resty.Client, request *resty.Request) error {
	if request.Method == resty.MethodGet && request.URL == "/calendar/v1" {
		if result, ok := request.Context().Value(calendarListResultKey{}).(*calendarListResult); ok {
			request.SetResult(result)
		}
	}
	options, ok := request.Context().Value(calendarRequestKey{}).(calendarRequest)
	if !ok || request.Method != "PUT" {
		return nil
	}
	// A lost create response must be recovered by UID before replaying the write.
	if options.create && request.Attempt > 1 {
		return errors.New("calendar create requires UID lookup before retry")
	}
	if options.memberID == "" {
		return nil
	}

	// The fork's delete wrapper leaves MemberID empty. Use the selected
	// writable member, as Proton's calendar sync request requires.
	data, err := json.Marshal(request.Body)
	if err != nil {
		return err
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	member, err := json.Marshal(options.memberID)
	if err != nil {
		return err
	}
	body["MemberID"] = member
	request.SetBody(body)
	return nil
}
