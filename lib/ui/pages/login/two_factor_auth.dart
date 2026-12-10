import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:proton_contact_bridge/providers/proton.dart';
import 'package:proton_contact_bridge/ui/components/button.dart';
import 'package:proton_contact_bridge/ui/components/one_time_code_field.dart';
import 'package:proton_contact_bridge/ui/components/status_indicator.dart';
import 'package:proton_contact_bridge/ui/components/text.dart';
import 'package:proton_contact_bridge/ui/foundation/extensions.dart';
import 'package:proton_contact_bridge/ui/pages/login/login_stage.dart';
import 'package:proton_go_api_bridge/models/auth/auth_state.dart';

class TwoFactorAuthPage extends ConsumerStatefulWidget {
  const TwoFactorAuthPage({super.key});

  @override
  ConsumerState<TwoFactorAuthPage> createState() => _TwoFactorAuthPageState();
}

class _TwoFactorAuthPageState extends ConsumerState<TwoFactorAuthPage> {
  static const _totpLength = 6;
  static const _totpError =
      'That code was not accepted. Enter the current code and try again.';

  final _totpController = TextEditingController();
  final _totpFocusNode = FocusNode();
  bool _complete = false;
  bool _submitting = false;
  String? _errorMessage;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && _totpFocusNode.context != null) {
        _totpFocusNode.requestFocus();
      }
    });
  }

  @override
  void dispose() {
    _totpController.dispose();
    _totpFocusNode.dispose();
    super.dispose();
  }

  Future<void> _submit(String code) async {
    if (_submitting || code.length != _totpLength) return;

    setState(() {
      _submitting = true;
      _errorMessage = null;
    });
    _totpFocusNode.unfocus();

    try {
      await ref.read(protonAuthProvider.notifier).submitTotp(code);
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _submitting = false;
        _errorMessage = _totpError;
      });
      return;
    }

    if (!mounted) return;
    final authState = ref.read(protonAuthProvider).value;
    setState(() {
      _submitting = false;
      if (authState is Error) {
        _errorMessage = _totpError;
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final authState = ref.watch(protonAuthProvider).value;
    final totpEnabled = switch (authState) {
      RequireTwoFactor(:final totp) => totp,
      _ => true,
    };

    final panel = LoginStagePanel(
      stage: LoginStage.totp,
      child: totpEnabled
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const KinCryptText(
                  'Enter the six-digit code from your authenticator app.',
                ),
                SizedBox(height: context.theme.spaceXl),
                KinCryptOneTimeCodeField(
                  controller: _totpController,
                  focusNode: _totpFocusNode,
                  length: _totpLength,
                  enabled: !_submitting,
                  errorText: _errorMessage,
                  onChanged: (value) {
                    final complete = value.length == _totpLength;
                    if (complete != _complete || _errorMessage != null) {
                      setState(() {
                        _complete = complete;
                        _errorMessage = null;
                      });
                    }
                  },
                  onCompleted: _submit,
                ),
                SizedBox(height: context.theme.spaceXl),
                KinCryptButton(
                  label: 'Verify and connect',
                  stretch: true,
                  loading: _submitting,
                  enabled: _complete && !_submitting,
                  onPressed: () => _submit(_totpController.text),
                ),
              ],
            )
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const KinCryptStatusIndicator(
                  label:
                      'This Proton account requires a two-factor method that '
                      'KinCrypt does not support.',
                  tone: KinCryptStatusTone.danger,
                  icon: Icons.error_outlined,
                  announce: true,
                ),
                SizedBox(height: context.theme.spaceMd),
                const KinCryptText(
                  'TOTP from an authenticator app is the only supported '
                  'two-factor method.',
                ),
              ],
            ),
    );

    return Padding(
      padding: EdgeInsets.only(bottom: MediaQuery.viewInsetsOf(context).bottom),
      child: SingleChildScrollView(child: panel),
    );
  }
}
