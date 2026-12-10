import 'package:proton_contact_bridge/providers/proton.dart';
import 'package:proton_contact_bridge/providers/wakelock.dart';
import 'package:proton_go_api_bridge/models/contacts/contact.dart';
import 'package:proton_go_api_bridge/models/groups/group.dart';
import 'package:proton_go_api_bridge/models/groups/group_mutation.dart';
import 'package:proton_go_api_bridge/proton_go_api_bridge.dart';
import 'package:riverpod_annotation/riverpod_annotation.dart';

part 'groups.g.dart';

@riverpod
Future<List<Group>> allGroups(Ref ref) async {
  final api = await ref.watch(protonApiProvider.future);

  return api.getAllGroups();
}

@riverpod
Future<List<Contact>> groupContacts(
  Ref ref, {
  String? groupName,
  Group? group,
}) async {
  assert(
    groupName != null || group != null,
    'Either groupName or group must be provi ded',
  );

  final api = await ref.watch(protonApiProvider.future);

  return api.getGroupContacts(groupName ?? group?.name ?? '');
}

/// Replaceable group commands, shared by list and detail page compositions.
abstract interface class GroupMutations {
  Future<GroupMutationResult> renameGroup(
    String sourceName,
    String targetName, {
    GroupMutationProgress? onProgress,
  });
  Future<GroupMutationResult> deleteGroup(
    String name, {
    GroupMutationProgress? onProgress,
  });
  Future<GroupMutationResult> applyContactGroupChanges(
    List<ContactGroupPatch> patches, {
    GroupMutationProgress? onProgress,
  });
}

@Riverpod(keepAlive: true)
GroupMutations groupMutations(Ref ref) => _ApiGroupMutations(ref);

class _ApiGroupMutations implements GroupMutations {
  _ApiGroupMutations(this._ref);
  final Ref _ref;

  @override
  Future<GroupMutationResult> renameGroup(
    String sourceName,
    String targetName, {
    GroupMutationProgress? onProgress,
  }) => _run(
    (api) => api.renameGroup(sourceName, targetName, onProgress: onProgress),
  );

  @override
  Future<GroupMutationResult> deleteGroup(
    String name, {
    GroupMutationProgress? onProgress,
  }) => _run((api) => api.deleteGroup(name, onProgress: onProgress));

  @override
  Future<GroupMutationResult> applyContactGroupChanges(
    List<ContactGroupPatch> patches, {
    GroupMutationProgress? onProgress,
  }) => _run(
    (api) => api.applyContactGroupChanges(patches, onProgress: onProgress),
  );

  Future<GroupMutationResult> _run(
    Future<GroupMutationResult> Function(ProtonApi api) execute,
  ) => _ref.read(wakelockProvider.notifier).runWithGroupMutation(() async {
    final api = await _ref.read(protonApiProvider.future);
    return execute(api);
  });
}
