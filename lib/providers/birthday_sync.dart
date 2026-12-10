import 'package:proton_contact_bridge/providers/proton.dart';
import 'package:proton_go_api_bridge/proton_go_api_bridge.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';

part 'birthday_sync.g.dart';

@riverpod
Stream<BirthdaySyncStatus> birthdaySyncStatus(Ref ref) async* {
  var disposed = false;
  final apiFuture = ref.watch(protonApiProvider.future);
  ref.onDispose(() => disposed = true);
  final api = await apiFuture;
  while (!disposed) {
    try {
      yield await api.birthdaySyncStatus();
    } catch (error, stackTrace) {
      yield* Stream<BirthdaySyncStatus>.error(error, stackTrace);
    }
    await Future<void>.delayed(const Duration(seconds: 2));
  }
}
