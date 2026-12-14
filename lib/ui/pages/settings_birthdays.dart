part of 'settings.dart';

class _BirthdaySyncSection extends ConsumerStatefulWidget {
  const _BirthdaySyncSection({required this.enabled});

  final bool enabled;

  @override
  ConsumerState<_BirthdaySyncSection> createState() =>
      _BirthdaySyncSectionState();
}

class _BirthdaySyncSectionState extends ConsumerState<_BirthdaySyncSection> {
  var _busy = false;

  @override
  Widget build(BuildContext context) {
    final status = ref.watch(birthdaySyncStatusProvider);
    return KinCryptSection(
      title: 'Birthday sync',
      children: status.when(
        data: _buildControls,
        loading: () => const [_SettingsLoading(label: 'Loading birthday sync')],
        error: (_, _) => [
          _SettingsLoadError(
            message: 'Could not load birthday sync',
            onRetry: () => ref.invalidate(birthdaySyncStatusProvider),
          ),
        ],
      ),
    );
  }

  List<Widget> _buildControls(BirthdaySyncStatus status) {
    final available = widget.enabled && !_busy;
    final canConfigure = available && !status.resetting;
    return [
      KinCryptListRow(
        title: 'Sync birthdays and anniversaries',
        subtitle: 'Add yearly events to an existing Proton calendar.',
        enabled: canConfigure,
        trailing: Semantics(
          label: 'Sync birthdays and anniversaries',
          child: Switch(
            value: status.enabled,
            onChanged: canConfigure
                ? (enabled) => enabled
                      ? _selectCalendar(status)
                      : _change(
                          (api) => api.configureBirthdaySync(enabled: false),
                        )
                : null,
          ),
        ),
      ),
      if (status.calendarId.isNotEmpty)
        KinCryptListRow(
          title: 'Proton calendar',
          subtitle: status.calendarName,
          enabled: canConfigure && status.enabled,
          showDisclosure: status.enabled,
          onTap: status.enabled ? () => _selectCalendar(status) : null,
        ),
      if (status.running)
        _SettingsLoading(label: _progressLabel(status))
      else if (status.resetting)
        KinCryptListRow(
          title: 'Reset incomplete',
          subtitle: status.lastError.isEmpty
              ? 'Calendar cleanup is pending.'
              : status.lastError,
        )
      else if (status.lastError.isNotEmpty)
        _SettingsLoadError(
          message: status.lastError,
          onRetry: () => unawaited(ref.read(startContactSyncProvider)()),
        ),
      if (!status.resetting && status.pendingCleanup > 0)
        KinCryptListRow(
          title: 'Previous calendar cleanup pending',
          subtitle: '${status.pendingCleanup} remaining',
        ),
      if (status.calendarId.isNotEmpty)
        KinCryptButton(
          label: status.resetting ? 'Retry reset' : 'Reset birthday sync',
          style: KinCryptButtonStyle.dangerSoft,
          enabled: available && !(status.resetting && status.running),
          onPressed: status.resetting
              ? () => _change((api) => api.resetBirthdaySync())
              : _confirmReset,
        ),
    ];
  }

  String _progressLabel(BirthdaySyncStatus status) {
    final action = status.resetting
        ? 'Deleting synced events'
        : 'Syncing dates';
    return status.total == 0
        ? action
        : '$action (${status.processed}/${status.total})';
  }

  Future<void> _selectCalendar(BirthdaySyncStatus status) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final api = await ref.read(protonApiProvider.future);
      if (!mounted) return;
      Future<List<BirthdayCalendar>>? calendars;
      final selected = await showModalBottomSheet<BirthdayCalendar>(
        context: context,
        isScrollControlled: true,
        backgroundColor: context.theme.surface,
        clipBehavior: Clip.antiAlias,
        builder: (context) => SafeArea(
          top: false,
          child: FractionallySizedBox(
            heightFactor: 0.65,
            child: FutureBuilder<List<BirthdayCalendar>>(
              future: calendars ??= api.listBirthdayCalendars(),
              builder: (context, snapshot) => ListView(
                children: [
                  KinCryptSection(
                    title: 'Select a Proton calendar',
                    children: [
                      if (snapshot.hasError)
                        const KinCryptListRow(
                          title: 'Could not load Proton calendars',
                          subtitle: 'Close the picker and try again.',
                        )
                      else if (!snapshot.hasData)
                        const _SettingsLoading(label: 'Loading calendars')
                      else ...[
                        if (!snapshot.data!.any(
                          (calendar) => calendar.selectable,
                        ))
                          const KinCryptListRow(
                            title: 'No available calendars',
                            subtitle: 'Create a calendar in Proton Calendar, then reopen this picker.',
                          ),
                        for (final calendar in snapshot.data!)
                          KinCryptListRow(
                            title: calendar.name.isEmpty
                                ? 'Calendar'
                                : calendar.name,
                            subtitle: calendar.selectable
                                ? null
                                : 'Read-only or unavailable',
                            enabled: calendar.selectable,
                            selected: calendar.id == status.calendarId,
                            onTap: () => Navigator.of(context).pop(calendar),
                          ),
                      ],
                    ],
                  ),
                ],
              ),
            ),
          ),
        ),
      );

      if (!mounted || selected == null) return;
      if (status.calendarId.isNotEmpty && status.calendarId != selected.id) {
        final confirmed = await showModalBottomSheet<bool>(
          context: context,
          builder: (_) => const KinCryptConfirmationBottomSheet(
            title: 'Change birthday calendar?',
            message: 'KinCrypt will add the synced series to the new calendar, then remove its old copies.',
            confirmLabel: 'Change calendar',
            confirmStyle: KinCryptButtonStyle.primary,
          ),
        );
        if (!mounted || confirmed != true) return;
      }
      await api.configureBirthdaySync(enabled: true, calendarId: selected.id);
      if (mounted) ref.invalidate(birthdaySyncStatusProvider);
    } catch (_) {
      _showError(
        'Could not enable birthday sync. Check the connection and use a writable Proton calendar with available keys.',
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _confirmReset() async {
    if (_busy) return;
    final confirmed = await showModalBottomSheet<bool>(
      context: context,
      builder: (_) => const KinCryptConfirmationBottomSheet(
        title: 'Reset birthday sync?',
        message: 'KinCrypt will delete the birthday and anniversary series it synced, then turn sync off.',
        confirmLabel: 'Delete synced events',
      ),
    );
    if (confirmed == true && mounted) {
      await _change((api) => api.resetBirthdaySync());
    }
  }

  Future<void> _change(Future<void> Function(ProtonApi) action) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final api = await ref.read(protonApiProvider.future);
      if (!mounted) return;
      await action(api);
      if (mounted) ref.invalidate(birthdaySyncStatusProvider);
    } catch (_) {
      _showError('Could not change birthday sync. Try again.');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  void _showError(String message) {
    if (mounted) {
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(message)));
    }
  }
}
