import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_screenutil/flutter_screenutil.dart';
import 'package:raydar_mobile/core/extensions/extensions.dart';
import 'package:raydar_mobile/features/lock/lock_constants.dart';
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

  void _onDigit(String digit) {
    HapticFeedback.selectionClick();
    onDigit(digit);
  }

  @override
  Widget build(BuildContext context) {
    final bioDisabled = biometricDisabled ?? disabled;
    return GridView.count(
      crossAxisCount: 3,
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      mainAxisSpacing: 14.h,
      crossAxisSpacing: 28.w,
      padding: EdgeInsets.zero,
      children: [
        for (final digit in const ['1', '2', '3', '4', '5', '6', '7', '8', '9'])
          _Key(label: digit, onTap: disabled ? null : () => _onDigit(digit)),
        if (onBiometric == null)
          const SizedBox.shrink()
        else
          _Key(
            onTap: bioDisabled
                ? null
                : () {
                    HapticFeedback.selectionClick();
                    onBiometric!();
                  },
            semanticLabel: bioKind == BioGlyphKind.face
                ? 'Face ID'
                : 'Fingerprint',
            child: BioGlyph(kind: bioKind, size: 28.r),
          ),
        _Key(label: '0', onTap: disabled ? null : () => _onDigit('0')),
        _Key(
          onTap: disabled
              ? null
              : () {
                  HapticFeedback.lightImpact();
                  onDelete();
                },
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
  const _Key({this.label, this.child, this.onTap, this.semanticLabel});

  final String? label;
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
    // Press in fast (snappy), release slightly slower (physical key return).
    final duration = _pressed ? LockConstants.pressIn : LockConstants.pressOut;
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
          child: ConstrainedBox(
            // Keep every key tappable at the platform 48dp minimum.
            constraints: BoxConstraints(minWidth: 48.w, minHeight: 48.h),
            child: AnimatedScale(
              scale: _pressed ? 0.94 : 1.0,
              duration: duration,
              curve: Curves.easeOut,
              child: AnimatedContainer(
                duration: duration,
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
              ),
            ),
          ),
        ),
      ),
    );
  }
}
