import 'package:flutter/material.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/features/lock/widgets/bio_glyph.dart';

class PinKeypad extends StatelessWidget {
  const PinKeypad({
    required this.onDigit,
    required this.onDelete,
    this.onBiometric,
    this.bioKind = BioGlyphKind.face,
    this.disabled = false,
    this.biometricDisabled,
    super.key,
  });

  final ValueChanged<String> onDigit;
  final VoidCallback onDelete;
  final VoidCallback? onBiometric;
  final BioGlyphKind bioKind;
  final bool disabled;

  /// Override for the biometric key. `null` → follows `disabled`.
  final bool? biometricDisabled;

  static const Map<String, String> _subLabels = {
    '2': 'ABC',
    '3': 'DEF',
    '4': 'GHI',
    '5': 'JKL',
    '6': 'MNO',
    '7': 'PQRS',
    '8': 'TUV',
    '9': 'WXYZ',
  };

  @override
  Widget build(BuildContext context) {
    return GridView.count(
      crossAxisCount: 3,
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      mainAxisSpacing: 14.h,
      crossAxisSpacing: 28.w,
      padding: EdgeInsets.zero,
      children: [
        for (final digit in const ['1', '2', '3', '4', '5', '6', '7', '8', '9'])
          _Key(
            label: digit,
            sub: _subLabels[digit],
            onTap: disabled ? null : () => onDigit(digit),
          ),
        if (onBiometric == null)
          const SizedBox.shrink()
        else
          _Key(
            onTap: (biometricDisabled ?? disabled) ? null : onBiometric,
            semanticLabel: bioKind == BioGlyphKind.face
                ? 'Face ID'
                : 'Fingerprint',
            child: BioGlyph(kind: bioKind, size: 28.r),
          ),
        _Key(label: '0', onTap: disabled ? null : () => onDigit('0')),
        _Key(
          onTap: disabled ? null : onDelete,
          semanticLabel: 'Delete',
          child: Icon(
            Icons.backspace_outlined,
            size: 24.r,
            color: context.colorScheme.primary,
          ),
        ),
      ],
    );
  }
}

class _Key extends StatefulWidget {
  const _Key({
    this.label,
    this.sub,
    this.child,
    this.onTap,
    this.semanticLabel,
  });

  final String? label;
  final String? sub;
  final Widget? child;
  final VoidCallback? onTap;
  final String? semanticLabel;

  @override
  State<_Key> createState() => _KeyState();
}

class _KeyState extends State<_Key> {
  bool _pressed = false;

  @override
  Widget build(BuildContext context) {
    final disabled = widget.onTap == null;
    final color = context.colorScheme.primary;
    return Semantics(
      button: true,
      label: widget.semanticLabel ?? widget.label,
      enabled: !disabled,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTapDown: disabled ? null : (_) => setState(() => _pressed = true),
        onTapUp: disabled ? null : (_) => setState(() => _pressed = false),
        onTapCancel: disabled ? null : () => setState(() => _pressed = false),
        onTap: widget.onTap,
        child: AnimatedOpacity(
          duration: const Duration(milliseconds: 120),
          opacity: disabled ? 0.5 : 1,
          child: AnimatedContainer(
            duration: const Duration(milliseconds: 120),
            curve: Curves.easeOut,
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              color: _pressed
                  ? context.colorScheme.surfaceContainerLow
                  : Colors.transparent,
            ),
            alignment: Alignment.center,
            child:
                widget.child ??
                Column(
                  mainAxisSize: MainAxisSize.min,
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Text(
                      widget.label ?? '',
                      style: context.textTheme.headlineSmall?.copyWith(
                        fontSize: 30.sp,
                        fontWeight: FontWeight.w400,
                        letterSpacing: -0.3,
                        height: 1.0,
                        color: color,
                      ),
                    ),
                    if (widget.sub != null) ...[
                      SizedBox(height: 4.h),
                      Text(
                        widget.sub!,
                        style: context.textTheme.labelSmall?.copyWith(
                          fontSize: 9.sp,
                          fontWeight: FontWeight.w500,
                          letterSpacing: 1.8,
                          color: color.withValues(alpha: 0.4),
                        ),
                      ),
                    ],
                  ],
                ),
          ),
        ),
      ),
    );
  }
}
