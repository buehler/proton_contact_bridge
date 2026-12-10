import 'dart:io';

import 'package:flutter/material.dart';
import 'package:proton_contact_bridge/ui/display_profile.dart';
import 'package:proton_contact_bridge/ui/foundation/extensions.dart';

class KinCryptSafeArea extends StatelessWidget {
  const new({super.key, required this.child, this.padTopOnWideLayout = false});

  final Widget child;
  final bool padTopOnWideLayout;

  @override
  Widget build(BuildContext context) {
    final isDesktop =
        Platform.isMacOS || Platform.isWindows || Platform.isLinux;
    final padTop =
        isDesktop ||
        (padTopOnWideLayout &&
            DisplayProfile.of(context) != DisplayProfile.compact);

    return SafeArea(
      child: Padding(
        padding: EdgeInsets.only(top: padTop ? context.theme.spaceLg : 0.0),
        child: child,
      ),
    );
  }
}
