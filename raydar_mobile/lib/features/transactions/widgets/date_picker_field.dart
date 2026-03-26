import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/core/widgets/widgets.dart';

/// A read-only text field that opens a date picker on tap.
class DatePickerField extends StatelessWidget {
  const DatePickerField({
    required this.label,
    required this.hint,
    required this.controller,
    required this.onTap,
    super.key,
  });

  final String label;
  final String hint;
  final TextEditingController controller;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: onTap,
      child: AbsorbPointer(
        child: AppTextField(
          label: label,
          hint: hint,
          controller: controller,
          suffixIcon: Icon(
            Icons.calendar_today_outlined,
            size: 18.r,
            color: context.colorScheme.onSurfaceVariant,
          ),
        ),
      ),
    );
  }
}
