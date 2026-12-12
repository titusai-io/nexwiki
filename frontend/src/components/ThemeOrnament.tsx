import { hasThemeMotif, renderThemeMotif } from './themeMotifs';

export interface ThemeOrnamentProps {
  themeName: string;
  darkMode: boolean;
  className?: string;
}

export function ThemeOrnament({ themeName, darkMode, className }: ThemeOrnamentProps) {
  if (!hasThemeMotif(themeName)) {
    return null;
  }

  const motif = renderThemeMotif(themeName, darkMode, 'h-10 sm:h-11 w-auto opacity-85 shrink-0 block');

  const wrapperClassName = [
    'no-print select-none pointer-events-none flex items-center justify-center gap-4',
    className,
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <div
      className={wrapperClassName}
      aria-hidden="true"
      data-testid="theme-ornament"
      data-theme-motif={themeName}
    >
      <span
        className="h-px flex-1 max-w-[96px]"
        style={{
          background: 'linear-gradient(to right, transparent, var(--border-color))',
        }}
      />
      {motif}
      <span
        className="h-px flex-1 max-w-[96px]"
        style={{
          background: 'linear-gradient(to left, transparent, var(--border-color))',
        }}
      />
    </div>
  );
}
