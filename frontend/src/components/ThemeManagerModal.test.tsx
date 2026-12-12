import { describe, it, expect, vi, afterEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeManagerModal, formatThemeSchedule } from './ThemeManagerModal';
import type { Theme, ThemeColors } from './ThemeManagerModal';

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

const sampleColors = (bg: string): ThemeColors => ({
  bg_primary: bg,
  bg_secondary: '#ffffff',
  text_primary: '#0f172a',
  text_secondary: '#334155',
  text_muted: '#64748b',
  border_color: '#e2e8f0',
  accent_primary: '#3b4fa8',
  accent_secondary: '#5c548a',
  accent_hover: '#2c3c86',
  accent_bg: '#eef1fa',
});

const mockThemes: Theme[] = [
  {
    name: 'default',
    default_mode: 'light',
    light: sampleColors('#f7f8fa'),
    dark: sampleColors('#0d111a'),
    custom: false,
  },
  {
    name: 'easter',
    default_mode: 'light',
    light: sampleColors('#faf8f5'),
    dark: sampleColors('#16141a'),
    custom: false,
    schedule: { dynamic: 'easter' },
  },
  {
    name: 'christmas',
    default_mode: 'light',
    light: sampleColors('#faf6f1'),
    dark: sampleColors('#111815'),
    custom: false,
    schedule: { start_month: 12, start_day: 20, end_month: 12, end_day: 26 },
  },
  {
    name: 'my-custom',
    default_mode: 'dark',
    light: sampleColors('#f8fafc'),
    dark: sampleColors('#020617'),
    custom: true,
    schedule: { start_month: 5, start_day: 1, end_month: 5, end_day: 7 },
  },
];

describe('formatThemeSchedule', () => {
  it('formats dynamic easter schedule as "Easter (movable)"', () => {
    expect(formatThemeSchedule({ dynamic: 'easter' })).toBe('Easter (movable)');
  });

  it('formats other dynamic schedules with a clean title-cased label', () => {
    expect(formatThemeSchedule({ dynamic: 'lunar-new-year' })).toBe('Lunar New Year');
  });

  it('formats fixed month/day schedules cleanly', () => {
    expect(
      formatThemeSchedule({ start_month: 12, start_day: 20, end_month: 12, end_day: 26 }),
    ).toBe('Dec 20 - Dec 26');
  });

  it('returns an empty string when schedule has neither dynamic nor complete dates', () => {
    expect(formatThemeSchedule({})).toBe('');
    expect(formatThemeSchedule({ start_month: 1, start_day: 1 })).toBe('');
  });
});

describe('ThemeManagerModal', () => {
  it('renders nothing when closed', () => {
    const { container } = render(
      <ThemeManagerModal
        isOpen={false}
        onClose={vi.fn()}
        themes={mockThemes}
        activeThemeName="default"
        onSelectTheme={vi.fn()}
        onSaveTheme={vi.fn().mockResolvedValue(undefined)}
        onDeleteTheme={vi.fn().mockResolvedValue(undefined)}
      />,
    );
    expect(container.firstChild).toBeNull();
  });

  it('renders "Easter (movable)" for dynamic easter schedule and formats fixed schedules without emojis', () => {
    render(
      <ThemeManagerModal
        isOpen={true}
        onClose={vi.fn()}
        themes={mockThemes}
        activeThemeName="default"
        onSelectTheme={vi.fn()}
        onSaveTheme={vi.fn().mockResolvedValue(undefined)}
        onDeleteTheme={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    expect(screen.getByText('Easter (movable)')).toBeInTheDocument();
    expect(screen.getByText('Dec 20 - Dec 26')).toBeInTheDocument();
    expect(screen.getByText('May 1 - May 7')).toBeInTheDocument();

    // Ensure the old inconsistent holiday emojis are gone from schedule badges.
    const modalText = document.body.textContent || '';
    expect(modalText).not.toContain('🎄');
    expect(modalText).not.toContain('🎃');
    expect(modalText).not.toContain('🎆');
    expect(modalText).not.toContain('✨');
    expect(modalText).not.toContain('📅');
  });

  it('selects a theme when clicked in the list', async () => {
    const onSelectTheme = vi.fn();
    render(
      <ThemeManagerModal
        isOpen={true}
        onClose={vi.fn()}
        themes={mockThemes}
        activeThemeName="default"
        onSelectTheme={onSelectTheme}
        onSaveTheme={vi.fn().mockResolvedValue(undefined)}
        onDeleteTheme={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    await userEvent.click(screen.getByText('Easter'));
    expect(onSelectTheme).toHaveBeenCalledWith('easter');
  });

  it('allows creating and saving a custom scheduled theme', async () => {
    const onSaveTheme = vi.fn().mockResolvedValue(undefined);
    const onSelectTheme = vi.fn();
    render(
      <ThemeManagerModal
        isOpen={true}
        onClose={vi.fn()}
        themes={mockThemes}
        activeThemeName="default"
        onSelectTheme={onSelectTheme}
        onSaveTheme={onSaveTheme}
        onDeleteTheme={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    await userEvent.click(screen.getByRole('button', { name: /create custom theme/i }));
    await userEvent.type(screen.getByPlaceholderText(/emerald forest/i), 'Autumn Study');
    await userEvent.click(screen.getByRole('checkbox'));
    await userEvent.click(screen.getByRole('button', { name: /save custom theme/i }));

    await waitFor(() => {
      expect(onSaveTheme).toHaveBeenCalledWith(
        expect.objectContaining({
          name: 'Autumn Study',
          custom: true,
          schedule: {
            start_month: 1,
            start_day: 1,
            end_month: 12,
            end_day: 31,
          },
        }),
      );
    });
    expect(onSelectTheme).toHaveBeenCalledWith('Autumn Study');
  });

  it('validates empty and reserved custom theme names', async () => {
    const onSaveTheme = vi.fn().mockResolvedValue(undefined);
    render(
      <ThemeManagerModal
        isOpen={true}
        onClose={vi.fn()}
        themes={mockThemes}
        activeThemeName="default"
        onSelectTheme={vi.fn()}
        onSaveTheme={onSaveTheme}
        onDeleteTheme={vi.fn().mockResolvedValue(undefined)}
      />,
    );

    await userEvent.click(screen.getByRole('button', { name: /create custom theme/i }));
    await userEvent.click(screen.getByRole('button', { name: /save custom theme/i }));
    expect(screen.getByText('Theme name is required.')).toBeInTheDocument();

    await userEvent.type(screen.getByPlaceholderText(/emerald forest/i), 'default');
    await userEvent.click(screen.getByRole('button', { name: /save custom theme/i }));
    expect(screen.getByText('Cannot use reserved name "default".')).toBeInTheDocument();
    expect(onSaveTheme).not.toHaveBeenCalled();
  });

  it('deletes a custom theme after confirmation', async () => {
    const onDeleteTheme = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal('confirm', vi.fn().mockReturnValue(true));

    render(
      <ThemeManagerModal
        isOpen={true}
        onClose={vi.fn()}
        themes={mockThemes}
        activeThemeName="default"
        onSelectTheme={vi.fn()}
        onSaveTheme={vi.fn().mockResolvedValue(undefined)}
        onDeleteTheme={onDeleteTheme}
      />,
    );

    await userEvent.click(screen.getByTitle('Delete Custom Theme'));
    await waitFor(() => {
      expect(onDeleteTheme).toHaveBeenCalledWith('my-custom');
    });
  });
});
