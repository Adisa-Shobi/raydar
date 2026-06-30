import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

class PasswordTextField extends StatefulWidget {
  const PasswordTextField({
    required this.label,
    required this.hint,
    required this.obscureText,
    required this.onToggleVisibility,
    this.initialValue,
    this.onChanged,
    super.key,
  });

  final String label;
  final String hint;
  final String? initialValue;
  final bool obscureText;
  final VoidCallback onToggleVisibility;
  final ValueChanged<String>? onChanged;

  @override
  State<PasswordTextField> createState() => _PasswordTextFieldState();
}

class _PasswordTextFieldState extends State<PasswordTextField> {
  late final TextEditingController _controller;

  @override
  void initState() {
    super.initState();
    _controller = TextEditingController(text: widget.initialValue);
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AppTextField(
      controller: _controller,
      label: widget.label,
      hint: widget.hint,
      obscureText: widget.obscureText,
      onChanged: widget.onChanged,
      suffixIcon: IconButton(
        icon: Icon(
          widget.obscureText ? Icons.visibility_off : Icons.visibility,
          color: context.colorScheme.primary.withValues(alpha: 0.4),
          size: 20.r,
        ),
        onPressed: widget.onToggleVisibility,
      ),
    );
  }
}
