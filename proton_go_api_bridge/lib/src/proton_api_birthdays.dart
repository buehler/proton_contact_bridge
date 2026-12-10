import 'package:proton_go_api_bridge/src/executor.dart';
import 'package:proton_go_api_bridge/src/proton_api.dart';
import 'package:proton_go_api_bridge/src/protobuf/bridge/bridge.pb.dart';
import 'package:proton_go_api_bridge/src/protobuf/commands/commands.pb.dart'
    as commands;
import 'package:proton_go_api_bridge/src/protobuf/results/results.pb.dart'
    as results;

typedef BirthdayCalendar = ({String id, String name, bool selectable});

typedef BirthdaySyncStatus = ({
  bool enabled,
  String calendarId,
  String calendarName,
  bool resetting,
  bool running,
  String lastError,
  int pendingCleanup,
  int processed,
  int total,
});

extension BirthdaySyncApi on ProtonApi {
  Future<results.BirthdaySync> _birthdayCommand(
    commands.BirthdaySync action,
  ) async {
    final result = await executeCommand(Command(birthdaySync: action));
    return result.birthdaySync;
  }

  Future<List<BirthdayCalendar>> listBirthdayCalendars() async {
    final result = await _birthdayCommand(
      commands.BirthdaySync(
        listCalendars: commands.BirthdaySync_ListCalendars(),
      ),
    );
    return [
      for (final calendar in result.calendars)
        (id: calendar.id, name: calendar.name, selectable: calendar.selectable),
    ];
  }

  Future<BirthdaySyncStatus> birthdaySyncStatus() async {
    final result = await _birthdayCommand(
      commands.BirthdaySync(getStatus: commands.BirthdaySync_GetStatus()),
    );
    return (
      enabled: result.enabled,
      calendarId: result.calendarId,
      calendarName: result.calendarName,
      resetting: result.resetting,
      running: result.running,
      lastError: result.lastError,
      pendingCleanup: result.pendingCleanup,
      processed: result.processed,
      total: result.total,
    );
  }

  Future<void> configureBirthdaySync({
    required bool enabled,
    String? calendarId,
  }) async {
    await _birthdayCommand(
      commands.BirthdaySync(
        configure: commands.BirthdaySync_Configure(
          enabled: enabled,
          calendarId: calendarId,
        ),
      ),
    );
  }

  Future<void> resetBirthdaySync() async {
    await _birthdayCommand(
      commands.BirthdaySync(reset: commands.BirthdaySync_Reset()),
    );
  }
}
