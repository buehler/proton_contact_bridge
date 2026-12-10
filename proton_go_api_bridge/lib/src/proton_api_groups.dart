import 'package:proton_go_api_bridge/models/contacts/contact.dart';
import 'package:proton_go_api_bridge/models/groups/group.dart';
import 'package:proton_go_api_bridge/models/groups/group_mutation.dart';
import 'package:proton_go_api_bridge/proton_go_api_bridge.dart';
import 'package:proton_go_api_bridge/src/executor.dart';
import 'package:proton_go_api_bridge/src/protobuf/bridge/bridge.pb.dart';
import 'package:proton_go_api_bridge/src/protobuf/commands/commands.pb.dart'
    as c;

extension GroupsApi on ProtonApi {
  Future<List<Group>> getAllGroups() async {
    final result = await executeCommand(
      Command(groups: c.Groups(getAll: c.Groups_GetAll())),
    );

    return result.groups.getAll.groups
        .map(Group.fromProto)
        .toList(growable: false);
  }

  Future<List<Contact>> getGroupContacts(String groupName) async {
    final result = await executeCommand(
      Command(
        groups: c.Groups(
          getGroupContacts: c.Groups_GetGroupContacts(groupName: groupName),
        ),
      ),
    );

    return result.groups.groupContacts.contacts
        .map(Contact.fromProto)
        .toList(growable: false);
  }

  Future<GroupMutationResult> renameGroup(
    String sourceName,
    String targetName, {
    GroupMutationProgress? onProgress,
  }) => _executeGroupMutation(
    c.Groups(
      renameGroup: c.Groups_RenameGroup(
        sourceName: sourceName,
        targetName: targetName,
      ),
    ),
    onProgress,
  );

  Future<GroupMutationResult> deleteGroup(
    String name, {
    GroupMutationProgress? onProgress,
  }) => _executeGroupMutation(
    c.Groups(deleteGroup: c.Groups_DeleteGroup(name: name)),
    onProgress,
  );

  Future<GroupMutationResult> applyContactGroupChanges(
    List<ContactGroupPatch> patches, {
    GroupMutationProgress? onProgress,
  }) => _executeGroupMutation(
    c.Groups(
      applyContactGroupChanges: c.Groups_ApplyContactGroupChanges(
        patches: patches.map((patch) => patch.toProto()),
      ),
    ),
    onProgress,
  );
}

Future<GroupMutationResult> _executeGroupMutation(
  c.Groups groups,
  GroupMutationProgress? onProgress,
) async {
  final result = await executeCommand(
    Command(groups: groups),
    onProgress: onProgress,
  );
  if (!result.hasGroups() || !result.groups.hasMutation()) {
    throw ApiException('Unexpected group mutation response');
  }

  return GroupMutationResult.fromProto(result.groups.mutation);
}
