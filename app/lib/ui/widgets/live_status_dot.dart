import 'package:material_ui/material_ui.dart';

import '../../theme/lustrous_theme.dart';

/// Scale-pulsing live recording status indicator that preserves full opacity
/// (`alpha: 1.0`) at every frame for WCAG 2.2 SC 1.4.11 non-text contrast and
/// pauses its animation when [MediaQuery.disableAnimationsOf] is true.
class LiveStatusDot extends StatefulWidget {
  final bool isDisconnected;
  final double size;

  const LiveStatusDot({
    super.key,
    required this.isDisconnected,
    this.size = 10.0,
  });

  @override
  State<LiveStatusDot> createState() => _LiveStatusDotState();
}

class _LiveStatusDotState extends State<LiveStatusDot>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;
  late final Animation<double> _scaleAnimation;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1200),
    );
    _scaleAnimation = Tween<double>(begin: 0.85, end: 1.15).animate(
      CurvedAnimation(parent: _controller, curve: Curves.easeInOut),
    );
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final disableAnimations = MediaQuery.disableAnimationsOf(context);
    if (disableAnimations) {
      if (_controller.isAnimating) {
        _controller.stop();
      }
      _controller.value = 0.5;
    } else if (!_controller.isAnimating) {
      _controller.repeat(reverse: true);
    }
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final lustrous = LustrousColors.of(context);
    final disableAnimations = MediaQuery.disableAnimationsOf(context);
    final dotColor = widget.isDisconnected ? lustrous.warning : lustrous.danger;

    final dot = Container(
      width: widget.size,
      height: widget.size,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: dotColor,
      ),
    );

    if (disableAnimations) {
      return Transform.scale(
        scale: 1.0,
        child: dot,
      );
    }

    return AnimatedBuilder(
      animation: _scaleAnimation,
      child: dot,
      builder: (context, child) {
        return Transform.scale(
          scale: _scaleAnimation.value,
          child: child,
        );
      },
    );
  }
}
