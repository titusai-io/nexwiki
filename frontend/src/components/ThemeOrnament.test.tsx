import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/react';
import { ThemeOrnament } from './ThemeOrnament';
import { SUPPORTED_THEME_MOTIFS, hasThemeMotif, renderThemeMotif } from './themeMotifs';

const EXPECTED_MOTIF_THEMES = [
  'mlk-day',
  'valentine-day',
  'black-history-month',
  'presidents-day',
  'st-patricks-day',
  'easter',
  'earth-day',
  'mothers-day',
  'memorial-day',
  'd-day',
  'flag-day',
  'fathers-day',
  'juneteenth',
  'independence-day',
  'labor-day',
  'patriots-day',
  'constitution-day',
  'indigenous-peoples-day',
  'halloween',
  'veterans-day',
  'thanksgiving',
  'pearl-harbor-remembrance-day',
  'christmas',
  'new-years',
] as const;

function collectSvgColors(svg: SVGElement): Set<string> {
  const colors = new Set<string>();
  const elements = svg.querySelectorAll('path, circle, ellipse, rect, polygon, line');
  for (const el of elements) {
    const fill = el.getAttribute('fill');
    const stroke = el.getAttribute('stroke');
    if (fill && fill !== 'none') {
      colors.add(`fill:${fill}`);
    }
    if (stroke && stroke !== 'none') {
      colors.add(`stroke:${stroke}`);
    }
  }
  return colors;
}

describe('themeMotifs registry', () => {
  it('contains the exact 24 built-in holiday theme IDs and excludes default', () => {
    expect(SUPPORTED_THEME_MOTIFS).toHaveLength(24);
    expect([...SUPPORTED_THEME_MOTIFS].sort()).toEqual([...EXPECTED_MOTIF_THEMES].sort());
    expect(SUPPORTED_THEME_MOTIFS).not.toContain('default');
    expect(hasThemeMotif('default')).toBe(false);
  });

  it('rejects empty, unknown, and Object.prototype property names', () => {
    for (const invalid of ['', 'default', 'custom-theme', 'unknown', 'toString', 'constructor']) {
      expect(hasThemeMotif(invalid)).toBe(false);
      expect(renderThemeMotif(invalid, false)).toBeNull();
      expect(renderThemeMotif(invalid, true)).toBeNull();
    }
  });
});

describe('ThemeOrnament', () => {
  it.each(EXPECTED_MOTIF_THEMES)(
    'renders an accessible, non-printing ornament with SVG shapes for %s',
    (themeName) => {
      render(<ThemeOrnament themeName={themeName} darkMode={false} />);

      const wrapper = screen.getByTestId('theme-ornament');
      expect(wrapper).toHaveClass('no-print');
      expect(wrapper).toHaveClass('select-none');
      expect(wrapper).toHaveClass('pointer-events-none');
      expect(wrapper).toHaveAttribute('aria-hidden', 'true');
      expect(wrapper).toHaveAttribute('data-theme-motif', themeName);

      const svg = wrapper.querySelector(`svg[data-motif="${themeName}"]`);
      expect(svg).not.toBeNull();
      expect(svg).toHaveAttribute('aria-hidden', 'true');
      expect(svg).toHaveAttribute('focusable', 'false');

      const shapes = svg!.querySelectorAll('path, circle, ellipse, rect, polygon, line');
      expect(shapes.length).toBeGreaterThan(0);
    },
  );

  it.each(['default', '', 'custom-theme', 'unknown'])(
    'renders nothing for unsupported theme "%s"',
    (themeName) => {
      const { container } = render(<ThemeOrnament themeName={themeName} darkMode={false} />);
      expect(container.firstChild).toBeNull();
    },
  );

  it.each(['christmas', 'valentine-day', 'thanksgiving', 'easter'] as const)(
    'adapts SVG colors cleanly between light and dark modes for %s',
    (themeName) => {
      const { container: lightContainer } = render(
        <ThemeOrnament themeName={themeName} darkMode={false} />,
      );
      const { container: darkContainer } = render(
        <ThemeOrnament themeName={themeName} darkMode={true} />,
      );

      const lightSvg = lightContainer.querySelector(`svg[data-motif="${themeName}"]`);
      const darkSvg = darkContainer.querySelector(`svg[data-motif="${themeName}"]`);
      expect(lightSvg).not.toBeNull();
      expect(darkSvg).not.toBeNull();

      const lightColors = collectSvgColors(lightSvg as SVGElement);
      const darkColors = collectSvgColors(darkSvg as SVGElement);

      expect(lightColors.size).toBeGreaterThan(0);
      expect(darkColors.size).toBeGreaterThan(0);
      expect([...lightColors].sort()).not.toEqual([...darkColors].sort());
    },
  );

  it('renders every supported motif cleanly in dark mode with distinct dark-mode colors', () => {
    for (const themeName of EXPECTED_MOTIF_THEMES) {
      const { container: lightContainer, unmount: unmountLight } = render(
        <ThemeOrnament themeName={themeName} darkMode={false} />,
      );
      const { container: darkContainer, unmount: unmountDark } = render(
        <ThemeOrnament themeName={themeName} darkMode={true} />,
      );

      const lightSvg = lightContainer.querySelector(`svg[data-motif="${themeName}"]`) as SVGElement;
      const darkSvg = darkContainer.querySelector(`svg[data-motif="${themeName}"]`) as SVGElement;

      expect(lightSvg).not.toBeNull();
      expect(darkSvg).not.toBeNull();
      expect([...collectSvgColors(lightSvg)].sort()).not.toEqual(
        [...collectSvgColors(darkSvg)].sort(),
      );

      unmountLight();
      unmountDark();
    }
  });

  it('merges a custom className onto the wrapper while preserving no-print', () => {
    render(<ThemeOrnament themeName="christmas" darkMode={false} className="mt-10 mb-2 custom-gap" />);

    const wrapper = screen.getByTestId('theme-ornament');
    expect(wrapper).toHaveClass('no-print');
    expect(wrapper).toHaveClass('mt-10');
    expect(wrapper).toHaveClass('mb-2');
    expect(wrapper).toHaveClass('custom-gap');
  });
});
