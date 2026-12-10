import 'dart:async';

import 'package:logging/logging.dart';
import 'package:proton_contact_bridge/providers/sync.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

part 'wakelock.g.dart';

@Riverpod(keepAlive: true)
class Wakelock extends _$Wakelock {
  final _logger = Logger('wakelock');
  Future<void> _transition = Future.value();
  var _syncRunning = false;
  var _groupMutations = 0;

  @override
  bool build() {
    _syncRunning =
        ref.read(contactSyncStateProvider).value == ContactSyncState.running;
    ref.listen(contactSyncStateProvider, (_, next) {
      _syncRunning = next.value == ContactSyncState.running;
      unawaited(_update());
    });

    if (_syncRunning) unawaited(_update());
    return false;
  }

  Future<T> runWithGroupMutation<T>(Future<T> Function() mutate) async {
    _groupMutations++;
    try {
      await _update();
      return await mutate();
    } finally {
      _groupMutations--;
      await _update();
    }
  }

  Future<void> _update() {
    return _transition = _transition.then((_) async {
      if (!ref.mounted) return;
      final enabled = _syncRunning || _groupMutations > 0;
      if (enabled == state) return;

      _logger.info(enabled ? 'Enabling wakelock' : 'Disabling wakelock');
      try {
        await WakelockPlus.toggle(enable: enabled);
        if (ref.mounted) state = enabled;
      } catch (error, stackTrace) {
        _logger.warning('Could not update wakelock', error, stackTrace);
      }
    });
  }
}
