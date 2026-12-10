package birthdays

import (
	"context"
	"fmt"

	"proton_go_api_bridge/native/birthdays"
	"proton_go_api_bridge/native/contacts"
	"proton_go_api_bridge/native/protobuf/bridge"
	"proton_go_api_bridge/native/protobuf/commands"
	"proton_go_api_bridge/native/protobuf/results"
)

func Route(ctx context.Context, command *commands.BirthdaySync) (*bridge.Result, error) {
	result := &results.BirthdaySync{}
	switch command.Action.(type) {
	case *commands.BirthdaySync_ListCalendars_:
		calendars, err := birthdays.Calendars(ctx)
		if err != nil {
			return nil, err
		}
		for _, calendar := range calendars {
			result.Calendars = append(result.Calendars, &results.BirthdaySync_Calendar{
				Id: calendar.ID, Name: calendar.Name, Selectable: calendar.Selectable,
			})
		}
	case *commands.BirthdaySync_GetStatus_:
		status, err := birthdays.Instance.Status(ctx)
		if err != nil {
			return nil, err
		}
		result.Enabled = status.Enabled
		result.CalendarId, result.CalendarName = status.CalendarID, status.CalendarName
		result.Resetting, result.Running = status.Resetting, status.Running
		result.PendingCleanup = uint32(status.PendingCleanup)
		result.Processed, result.Total = uint32(status.Processed), uint32(status.Total)
		result.LastError = status.LastError
	case *commands.BirthdaySync_Configure_:
		config := command.GetConfigure()
		if err := birthdays.Instance.Configure(ctx, config.Enabled, config.CalendarId); err != nil {
			return nil, err
		}
		if config.Enabled {
			contacts.Instance.StartForegroundSync()
		}
	case *commands.BirthdaySync_Reset_:
		if err := birthdays.Instance.Reset(ctx); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("birthday sync action %T is unsupported", command.Action)
	}
	return &bridge.Result{Response: &bridge.Result_BirthdaySync{BirthdaySync: result}}, nil
}
