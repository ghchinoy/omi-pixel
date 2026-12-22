import 'package:material_ui/material_ui.dart';

/// Typography scale presets aligned with `LustrousTheme` (`Theme.of(context).textTheme`).
enum SemanticHeadingStyle {
  headlineSmall,
  titleLarge,
  titleMedium,
  titleSmall,
}

/// A section, step, or bottom-sheet heading that exposes `Semantics(header: true)`
/// for Android TalkBack and Switch Access heading navigation while standardizing
/// typography under `LustrousTheme`.
///
/// Satisfies WCAG 2.2 SC 1.3.1 (Info and Relationships, Technique G115) and
/// SC 2.4.6 (Headings and Labels, Technique G130).
class SemanticSectionHeading extends StatelessWidget {
  final String text;
  final SemanticHeadingStyle style;
  final Color? color;
  final TextAlign? textAlign;
  final TextOverflow? overflow;
  final int? maxLines;
  final FontWeight fontWeight;

  const SemanticSectionHeading(
    this.text, {
    super.key,
    this.style = SemanticHeadingStyle.titleMedium,
    this.color,
    this.textAlign,
    this.overflow,
    this.maxLines,
    this.fontWeight = FontWeight.bold,
  });

  const SemanticSectionHeading.headlineSmall(
    this.text, {
    super.key,
    this.color,
    this.textAlign,
    this.overflow,
    this.maxLines,
    this.fontWeight = FontWeight.bold,
  }) : style = SemanticHeadingStyle.headlineSmall;

  const SemanticSectionHeading.titleLarge(
    this.text, {
    super.key,
    this.color,
    this.textAlign,
    this.overflow,
    this.maxLines,
    this.fontWeight = FontWeight.bold,
  }) : style = SemanticHeadingStyle.titleLarge;

  const SemanticSectionHeading.titleMedium(
    this.text, {
    super.key,
    this.color,
    this.textAlign,
    this.overflow,
    this.maxLines,
    this.fontWeight = FontWeight.bold,
  }) : style = SemanticHeadingStyle.titleMedium;

  const SemanticSectionHeading.titleSmall(
    this.text, {
    super.key,
    this.color,
    this.textAlign,
    this.overflow,
    this.maxLines,
    this.fontWeight = FontWeight.bold,
  }) : style = SemanticHeadingStyle.titleSmall;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    final baseStyle = switch (style) {
      SemanticHeadingStyle.headlineSmall => textTheme.headlineSmall,
      SemanticHeadingStyle.titleLarge => textTheme.titleLarge,
      SemanticHeadingStyle.titleMedium => textTheme.titleMedium,
      SemanticHeadingStyle.titleSmall => textTheme.titleSmall,
    };

    return Semantics(
      container: true,
      header: true,
      child: Text(
        text,
        style: (baseStyle ?? const TextStyle()).copyWith(
          fontWeight: fontWeight,
          color: color,
        ),
        textAlign: textAlign,
        overflow: overflow,
        maxLines: maxLines,
      ),
    );
  }
}
