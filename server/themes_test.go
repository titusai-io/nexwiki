package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestThemeActiveToday(t *testing.T) {
	tests := []struct {
		name     string
		schedule *ThemeSchedule
		date     time.Time
		expected bool
	}{
		{"nil schedule", nil, time.Now(), false},
		{"zero schedule", &ThemeSchedule{}, date(6, 15), false},
		{"unknown dynamic schedule", &ThemeSchedule{Dynamic: "solstice"}, date(6, 21), false},
		{"normal range: inside", &ThemeSchedule{StartMonth: 10, StartDay: 15, EndMonth: 11, EndDay: 1}, date(10, 20), true},
		{"normal range: on start", &ThemeSchedule{StartMonth: 10, StartDay: 15, EndMonth: 11, EndDay: 1}, date(10, 15), true},
		{"normal range: on end", &ThemeSchedule{StartMonth: 10, StartDay: 15, EndMonth: 11, EndDay: 1}, date(11, 1), true},
		{"normal range: before", &ThemeSchedule{StartMonth: 10, StartDay: 15, EndMonth: 11, EndDay: 1}, date(9, 1), false},
		{"normal range: after", &ThemeSchedule{StartMonth: 10, StartDay: 15, EndMonth: 11, EndDay: 1}, date(11, 2), false},
		{"wrapping range: in December", &ThemeSchedule{StartMonth: 12, StartDay: 26, EndMonth: 1, EndDay: 7}, date(12, 31), true},
		{"wrapping range: in January", &ThemeSchedule{StartMonth: 12, StartDay: 26, EndMonth: 1, EndDay: 7}, date(1, 3), true},
		{"wrapping range: on start", &ThemeSchedule{StartMonth: 12, StartDay: 26, EndMonth: 1, EndDay: 7}, date(12, 26), true},
		{"wrapping range: on end", &ThemeSchedule{StartMonth: 12, StartDay: 26, EndMonth: 1, EndDay: 7}, date(1, 7), true},
		{"wrapping range: outside", &ThemeSchedule{StartMonth: 12, StartDay: 26, EndMonth: 1, EndDay: 7}, date(6, 15), false},
		{"christmas: Dec 15 inside", &ThemeSchedule{StartMonth: 12, StartDay: 1, EndMonth: 12, EndDay: 25}, date(12, 15), true},
		{"christmas: Dec 26 outside", &ThemeSchedule{StartMonth: 12, StartDay: 1, EndMonth: 12, EndDay: 25}, date(12, 26), false},
		// Dynamic Easter 2024: Easter Sunday is Mar 31, window is Mar 26 .. Apr 2 inclusive.
		{"easter 2024: day before window", &ThemeSchedule{Dynamic: "easter"}, dateYMD(2024, 3, 25), false},
		{"easter 2024: window start", &ThemeSchedule{Dynamic: "easter"}, dateYMD(2024, 3, 26), true},
		{"easter 2024: Easter Sunday", &ThemeSchedule{Dynamic: "easter"}, dateYMD(2024, 3, 31), true},
		{"easter 2024: cross-month window end", &ThemeSchedule{Dynamic: "easter"}, dateYMD(2024, 4, 2), true},
		{"easter 2024: day after window", &ThemeSchedule{Dynamic: "easter"}, dateYMD(2024, 4, 3), false},
		// Dynamic Easter 2026: Easter Sunday is Apr 5, window is Mar 31 .. Apr 7 inclusive.
		{"easter 2026: day before window", &ThemeSchedule{Dynamic: "easter"}, dateYMD(2026, 3, 30), false},
		{"easter 2026: cross-month window start", &ThemeSchedule{Dynamic: "easter"}, dateYMD(2026, 3, 31), true},
		{"easter 2026: Easter Sunday", &ThemeSchedule{Dynamic: "easter"}, dateYMD(2026, 4, 5), true},
		{"easter 2026: window end", &ThemeSchedule{Dynamic: "easter"}, dateYMD(2026, 4, 7), true},
		{"easter 2026: day after window", &ThemeSchedule{Dynamic: "easter"}, dateYMD(2026, 4, 8), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := themeActiveToday(tc.schedule, tc.date)
			if got != tc.expected {
				t.Errorf("expected %v, got %v", tc.expected, got)
			}
		})
	}
}

func TestGregorianEaster(t *testing.T) {
	tests := []struct {
		year  int
		month time.Month
		day   int
	}{
		{2024, time.March, 31},
		{2025, time.April, 20},
		{2026, time.April, 5},
		{2027, time.March, 28},
		{2028, time.April, 16},
		{2030, time.April, 21},
	}

	for _, tc := range tests {
		got := gregorianEaster(tc.year)
		want := time.Date(tc.year, tc.month, tc.day, 0, 0, 0, 0, time.UTC)
		if !got.Equal(want) {
			t.Errorf("gregorianEaster(%d) = %s, want %s", tc.year, got.Format(time.DateOnly), want.Format(time.DateOnly))
		}
	}
}

func TestResolveScheduledTheme(t *testing.T) {
	// No themes with schedules
	noScheduled := []Theme{
		{Name: "default", Schedule: nil},
	}
	if got := ResolveScheduledTheme(noScheduled, date(12, 15)); got != "" {
		t.Errorf("no scheduled themes: expected '', got '%s'", got)
	}

	// One active theme
	oneActive := []Theme{
		{Name: "christmas", Schedule: &ThemeSchedule{StartMonth: 12, StartDay: 1, EndMonth: 12, EndDay: 25}},
		{Name: "halloween", Schedule: &ThemeSchedule{StartMonth: 10, StartDay: 15, EndMonth: 11, EndDay: 1}},
	}
	if got := ResolveScheduledTheme(oneActive, date(12, 15)); got != "christmas" {
		t.Errorf("one active: expected 'christmas', got '%s'", got)
	}
	if got := ResolveScheduledTheme(oneActive, date(10, 20)); got != "halloween" {
		t.Errorf("one active: expected 'halloween', got '%s'", got)
	}

	// No active themes
	if got := ResolveScheduledTheme(oneActive, date(6, 15)); got != "" {
		t.Errorf("none active: expected '', got '%s'", got)
	}

	// Multiple overlapping candidates: deterministic selection
	bothActive := []Theme{
		{Name: "alpha", Schedule: &ThemeSchedule{StartMonth: 6, StartDay: 1, EndMonth: 8, EndDay: 31}},
		{Name: "beta", Schedule: &ThemeSchedule{StartMonth: 6, StartDay: 1, EndMonth: 8, EndDay: 31}},
	}
	result1 := ResolveScheduledTheme(bothActive, date(7, 15))
	result2 := ResolveScheduledTheme(bothActive, date(7, 15))
	if result1 == "" {
		t.Error("multiple candidates: expected a theme name, got empty string")
	}
	if result1 != result2 {
		t.Errorf("multiple candidates: expected deterministic result, got %q and %q", result1, result2)
	}

	// DefaultThemes: Christmas schedule starts Dec 1
	christmasDate := date(12, 15)
	result := ResolveScheduledTheme(DefaultThemes, christmasDate)
	if result != "christmas" {
		t.Errorf("default themes Dec 15: expected 'christmas', got '%s'", result)
	}
}

func TestThemeStoreSaveLoad(t *testing.T) {
	dir := t.TempDir()
	ts := NewThemeStore(dir)

	// Load from non-existent file returns empty slice
	themes, err := ts.LoadCustomThemes()
	if err != nil {
		t.Fatalf("LoadCustomThemes on missing file failed: %v", err)
	}
	if len(themes) != 0 {
		t.Errorf("expected empty slice, got %d themes", len(themes))
	}

	// Save custom themes
	customThemes := []Theme{
		{
			Name:        "test-theme",
			DefaultMode: "light",
			Custom:      true,
			Light:       ThemeColors{BgPrimary: "#ffffff"},
			Dark:        ThemeColors{BgPrimary: "#000000"},
		},
	}
	if err := ts.SaveCustomThemes(customThemes); err != nil {
		t.Fatalf("SaveCustomThemes failed: %v", err)
	}

	// File should exist
	if _, err := os.Stat(filepath.Join(dir, "custom_themes.json")); os.IsNotExist(err) {
		t.Error("custom_themes.json not created")
	}

	// Load returns the saved themes
	loaded, err := ts.LoadCustomThemes()
	if err != nil {
		t.Fatalf("LoadCustomThemes after save failed: %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("expected 1 theme, got %d", len(loaded))
	}
	if loaded[0].Name != "test-theme" {
		t.Errorf("expected name 'test-theme', got '%s'", loaded[0].Name)
	}
	if loaded[0].Light.BgPrimary != "#ffffff" {
		t.Errorf("expected BgPrimary '#ffffff', got '%s'", loaded[0].Light.BgPrimary)
	}

	// Save empty slice clears the file
	if err := ts.SaveCustomThemes([]Theme{}); err != nil {
		t.Fatalf("SaveCustomThemes empty failed: %v", err)
	}
	loaded2, _ := ts.LoadCustomThemes()
	if len(loaded2) != 0 {
		t.Errorf("expected 0 themes after clearing, got %d", len(loaded2))
	}
}

func TestThemeStoreSaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	ts := NewThemeStore(dir)

	// Save multiple themes and verify JSON round-trip fidelity
	themes := []Theme{
		{Name: "theme-a", DefaultMode: "light", Custom: true, Schedule: &ThemeSchedule{StartMonth: 6, StartDay: 28, EndMonth: 7, EndDay: 6}},
		{Name: "theme-b", DefaultMode: "dark", Custom: true},
	}
	if err := ts.SaveCustomThemes(themes); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	// Verify file is valid JSON
	data, _ := os.ReadFile(filepath.Join(dir, "custom_themes.json"))
	var raw []map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("saved file is not valid JSON: %v", err)
	}

	loaded, _ := ts.LoadCustomThemes()
	if len(loaded) != 2 {
		t.Fatalf("expected 2 themes, got %d", len(loaded))
	}
	if loaded[0].Name != "theme-a" || loaded[1].Name != "theme-b" {
		t.Errorf("theme names mismatch: %v", loaded)
	}
	if loaded[0].Schedule == nil {
		t.Error("expected schedule for theme-a to be preserved")
	}
}

// readCustomThemesFile checks that custom_themes.json in dataDir is complete JSON with no temp file
// from writeFileAtomic left beside it, and returns the names of the themes it holds.
func readCustomThemesFile(t *testing.T, dataDir string) []string {
	t.Helper()
	leftovers, err := filepath.Glob(filepath.Join(dataDir, atomicTempPrefix+"*"+atomicTempSuffix))
	if err != nil {
		t.Fatalf("Glob failed: %v", err)
	}
	if len(leftovers) > 0 {
		t.Errorf("temp files left beside custom_themes.json: %v", leftovers)
	}

	data, err := os.ReadFile(filepath.Join(dataDir, "custom_themes.json"))
	if err != nil {
		t.Fatalf("reading custom_themes.json failed: %v", err)
	}
	var themes []Theme
	if err := json.Unmarshal(data, &themes); err != nil {
		t.Fatalf("custom_themes.json is not valid JSON: %v\n%s", err, data)
	}
	names := make([]string, 0, len(themes))
	for _, theme := range themes {
		names = append(names, theme.Name)
	}
	return names
}

// statFileIdentity returns path's FileInfo for os.SameFile, taken through a handle that is closed
// again before it returns. On Windows, os.Stat records only the path and os.SameFile looks the file
// ID up by that path when it compares, so a FileInfo from before a replacement would compare as the
// new file; a handle's Stat loads the ID at once. The handle is not kept because on Windows an open
// handle blocks the rename that replaces the file.
func statFileIdentity(t *testing.T, path string) os.FileInfo {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	return info
}

// A crash during a save must leave the old file, not a truncated one that fails every later load,
// so the save has to replace the file rather than rewrite it in place.
func TestSaveCustomThemesReplacesFileAtomically(t *testing.T) {
	dir := t.TempDir()
	ts := NewThemeStore(dir)
	path := filepath.Join(dir, "custom_themes.json")

	if err := ts.SaveCustomThemes([]Theme{{Name: "first", Custom: true}}); err != nil {
		t.Fatalf("SaveCustomThemes failed: %v", err)
	}
	before := statFileIdentity(t, path)

	// Compared across a single save: the replacement is created while the old file still exists, so
	// it cannot reuse the old file's ID (the inode number, or the volume and file index on Windows),
	// as a later file could once the old one is freed.
	if err := ts.SaveCustomThemes([]Theme{{Name: "first", Custom: true}, {Name: "second", Custom: true}}); err != nil {
		t.Fatalf("SaveCustomThemes failed: %v", err)
	}
	after := statFileIdentity(t, path)
	if os.SameFile(before, after) {
		t.Error("custom_themes.json was rewritten in place instead of replaced by a rename")
	}

	if err := ts.UpdateCustomThemes(func(themes []Theme) ([]Theme, error) {
		return append(themes, Theme{Name: "third", Custom: true}), nil
	}); err != nil {
		t.Fatalf("UpdateCustomThemes failed: %v", err)
	}

	if got, want := readCustomThemesFile(t, dir), []string{"first", "second", "third"}; !slices.Equal(got, want) {
		t.Errorf("saved themes = %v, want %v", got, want)
	}
}

func TestUpdateCustomThemes(t *testing.T) {
	dir := t.TempDir()
	ts := NewThemeStore(dir)

	// A missing file loads as an empty list, as LoadCustomThemes does.
	err := ts.UpdateCustomThemes(func(themes []Theme) ([]Theme, error) {
		if len(themes) != 0 {
			t.Errorf("missing file: modify got %d themes, want 0", len(themes))
		}
		return append(themes, Theme{Name: "ocean", Custom: true, Light: ThemeColors{BgPrimary: "#001"}}), nil
	})
	if err != nil {
		t.Fatalf("UpdateCustomThemes on a missing file failed: %v", err)
	}

	// modify sees what the previous update saved.
	err = ts.UpdateCustomThemes(func(themes []Theme) ([]Theme, error) {
		if len(themes) != 1 || themes[0].Light.BgPrimary != "#001" {
			t.Errorf("modify got %+v, want the saved ocean theme", themes)
		}
		themes[0].Light.BgPrimary = "#002"
		return themes, nil
	})
	if err != nil {
		t.Fatalf("UpdateCustomThemes failed: %v", err)
	}
	loaded, err := ts.LoadCustomThemes()
	if err != nil {
		t.Fatalf("LoadCustomThemes failed: %v", err)
	}
	if len(loaded) != 1 || loaded[0].Light.BgPrimary != "#002" {
		t.Errorf("after update loaded %+v, want ocean with BgPrimary #002", loaded)
	}

	// An error from modify is returned as is, and nothing is saved.
	path := filepath.Join(dir, "custom_themes.json")
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	errRejected := errors.New("rejected")
	err = ts.UpdateCustomThemes(func([]Theme) ([]Theme, error) { return nil, errRejected })
	if err != errRejected {
		t.Errorf("modify error: got %v, want %v itself, not wrapped in errLoadCustomThemes", err, errRejected)
	}
	if now, _ := os.ReadFile(path); !bytes.Equal(now, saved) {
		t.Errorf("a rejected update changed the file:\n%s", now)
	}

	// A file that will not load is reported as a load failure, without calling modify or touching
	// the file.
	if err := os.WriteFile(path, []byte(`[{"name": "trunc`), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	err = ts.UpdateCustomThemes(func(themes []Theme) ([]Theme, error) {
		t.Error("modify called although the file did not load")
		return themes, nil
	})
	if !errors.Is(err, errLoadCustomThemes) {
		t.Errorf("unloadable file: got %v, want errLoadCustomThemes", err)
	}
	if now, _ := os.ReadFile(path); string(now) != `[{"name": "trunc` {
		t.Errorf("a failed load changed the file:\n%s", now)
	}
}

// ---------------------------------------------------------------------------
// DefaultThemes catalogue tests (validates the seasonal expansion plan)
// ---------------------------------------------------------------------------

func TestDefaultThemeCount(t *testing.T) {
	if len(DefaultThemes) != 25 {
		t.Errorf("expected 25 default themes, got %d", len(DefaultThemes))
	}
}

func TestDefaultThemeNames(t *testing.T) {
	want := map[string]bool{
		"default":                      true,
		"mlk-day":                      true,
		"black-history-month":          true,
		"valentine-day":                true,
		"presidents-day":               true,
		"st-patricks-day":              true,
		"easter":                       true,
		"earth-day":                    true,
		"mothers-day":                  true,
		"memorial-day":                 true,
		"d-day":                        true,
		"flag-day":                     true,
		"fathers-day":                  true,
		"juneteenth":                   true,
		"independence-day":             true,
		"labor-day":                    true,
		"patriots-day":                 true,
		"constitution-day":             true,
		"indigenous-peoples-day":       true,
		"halloween":                    true,
		"veterans-day":                 true,
		"thanksgiving":                 true,
		"christmas":                    true,
		"pearl-harbor-remembrance-day": true,
		"new-years":                    true,
	}

	for _, theme := range DefaultThemes {
		if !want[theme.Name] {
			t.Errorf("unexpected theme name %q in DefaultThemes", theme.Name)
		}
		delete(want, theme.Name)
	}
	for missing := range want {
		t.Errorf("theme %q is missing from DefaultThemes", missing)
	}
}

// Only the "default" theme should have no schedule; every holiday theme must have one.
func TestDefaultThemesOnlyDefaultHasNilSchedule(t *testing.T) {
	for _, theme := range DefaultThemes {
		if theme.Name == "default" {
			if theme.Schedule != nil {
				t.Errorf("default theme should have nil schedule, got %+v", theme.Schedule)
			}
		} else {
			if theme.Schedule == nil {
				t.Errorf("theme %q must have a non-nil schedule", theme.Name)
			}
		}
	}
}

// Every theme must have the critical color fields populated in both variants.
func TestDefaultThemesColorFieldsPopulated(t *testing.T) {
	for _, theme := range DefaultThemes {
		if theme.Light.BgPrimary == "" {
			t.Errorf("theme %q: Light.BgPrimary is empty", theme.Name)
		}
		if theme.Dark.BgPrimary == "" {
			t.Errorf("theme %q: Dark.BgPrimary is empty", theme.Name)
		}
		if theme.Light.AccentPrimary == "" {
			t.Errorf("theme %q: Light.AccentPrimary is empty", theme.Name)
		}
		if theme.Dark.AccentPrimary == "" {
			t.Errorf("theme %q: Dark.AccentPrimary is empty", theme.Name)
		}
	}
}

// Each holiday theme with a solo window must activate on its canonical date.
// Dates are chosen so that only one theme is active (no schedule overlap).
func TestAllNewHolidayThemesActivateOnKeyDate(t *testing.T) {
	tests := []struct {
		theme string
		when  time.Time
	}{
		{"mlk-day", dateYMD(2024, 1, 17)},
		{"black-history-month", dateYMD(2024, 2, 5)}, // before valentine-day (Feb 10) and presidents-day (Feb 15)
		{"st-patricks-day", dateYMD(2024, 3, 17)},
		{"easter", dateYMD(2026, 4, 5)},     // Easter Sunday 2026 — after st-patricks-day (Apr 2) and before earth-day (Apr 19)
		{"earth-day", dateYMD(2024, 4, 22)}, // solo in 2024 (Easter was Mar 31)
		{"mothers-day", dateYMD(2024, 5, 12)},
		{"memorial-day", dateYMD(2024, 5, 25)}, // before d-day starts Jun 5
		{"flag-day", dateYMD(2024, 6, 14)},     // before fathers-day starts Jun 15
		{"independence-day", dateYMD(2024, 7, 4)},
		{"labor-day", dateYMD(2024, 9, 3)}, // before patriots-day starts Sep 8
		{"patriots-day", dateYMD(2024, 9, 11)},
		{"constitution-day", dateYMD(2024, 9, 17)},
		{"indigenous-peoples-day", dateYMD(2024, 10, 12)},
		{"halloween", dateYMD(2024, 10, 31)},
		{"veterans-day", dateYMD(2024, 11, 11)},
		{"thanksgiving", dateYMD(2024, 11, 25)}, // before Christmas starts Dec 1
		{"christmas", dateYMD(2024, 12, 15)},    // outside Thanksgiving and pearl-harbor windows
		{"new-years", dateYMD(2024, 1, 3)},      // before mlk-day starts Jan 14
	}

	for _, tc := range tests {
		t.Run(tc.theme, func(t *testing.T) {
			got := ResolveScheduledTheme(DefaultThemes, tc.when)
			if got != tc.theme {
				t.Errorf("date %s: expected %q, got %q", tc.when.Format(time.DateOnly), tc.theme, got)
			}
		})
	}
}

// Verify that every new fixed/dynamic theme's own schedule activates on its canonical holiday date,
// including themes whose windows overlap with neighboring observances.
func TestNewHolidayThemeSchedulesActivate(t *testing.T) {
	byName := make(map[string]Theme, len(DefaultThemes))
	for _, theme := range DefaultThemes {
		byName[theme.Name] = theme
	}

	tests := []struct {
		theme string
		when  time.Time
	}{
		{"presidents-day", dateYMD(2024, 2, 19)},
		{"easter", dateYMD(2024, 3, 31)},
		{"easter", dateYMD(2025, 4, 20)},
		{"easter", dateYMD(2026, 4, 5)},
		{"earth-day", dateYMD(2024, 4, 22)},
		{"mothers-day", dateYMD(2024, 5, 12)},
		{"flag-day", dateYMD(2024, 6, 14)},
		{"fathers-day", dateYMD(2024, 6, 16)},
		{"juneteenth", dateYMD(2024, 6, 19)},
		{"constitution-day", dateYMD(2024, 9, 17)},
		{"indigenous-peoples-day", dateYMD(2024, 10, 14)},
	}

	for _, tc := range tests {
		t.Run(tc.theme+"_"+tc.when.Format(time.DateOnly), func(t *testing.T) {
			theme, ok := byName[tc.theme]
			if !ok {
				t.Fatalf("theme %q not found in DefaultThemes", tc.theme)
			}
			if !themeActiveToday(theme.Schedule, tc.when) {
				t.Errorf("expected %q to be active on %s", tc.theme, tc.when.Format(time.DateOnly))
			}
		})
	}
}

// Dates where two or more theme windows overlap must still produce a stable,
// non-empty result thanks to the deterministic hash resolver.
func TestOverlappingHolidayDatesAreDeterministic(t *testing.T) {
	overlaps := []struct {
		name       string
		month, day int
	}{
		{"valentine-day + black-history-month", 2, 14},
		{"valentine-day + presidents-day + black-history-month", 2, 17},
		{"memorial-day + d-day", 6, 6},
		{"flag-day + fathers-day", 6, 16},
		{"fathers-day + juneteenth", 6, 19},
		{"christmas + thanksgiving", 12, 2},
		{"christmas + pearl-harbor-remembrance-day", 12, 8},
	}

	for _, tc := range overlaps {
		t.Run(tc.name, func(t *testing.T) {
			d := date(tc.month, tc.day)
			r1 := ResolveScheduledTheme(DefaultThemes, d)
			r2 := ResolveScheduledTheme(DefaultThemes, d)
			if r1 == "" {
				t.Errorf("date %02d/%02d: expected a non-empty theme, got empty string", tc.month, tc.day)
			}
			if r1 != r2 {
				t.Errorf("date %02d/%02d: non-deterministic: got %q then %q", tc.month, tc.day, r1, r2)
			}
		})
	}
}

// ---------------------------------------------------------------------------

// date builds a time.Time for a given month and day in the year 2024.
func date(month, day int) time.Time {
	return dateYMD(2024, month, day)
}

// dateYMD builds a UTC midday time.Time for a given calendar date.
func dateYMD(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 12, 0, 0, 0, time.UTC)
}

// TestEveryBuiltInThemeDefinesEveryColor is one half of the guard around the Tailwind v4
// migration. NexWiki ships 25 built-in themes, each with a light and a dark variant, and every
// colour reaches the browser as a CSS custom property projected from these fields. A variant that
// leaves one blank renders that property as the empty string, which silently falls back to
// whatever :root last set — a broken theme no unit test would otherwise notice, in a theme nobody
// loads for months.
//
// The migration moves the colour mappings out of tailwind.config.js and into CSS `@theme`, so the
// value of pinning this now is that it is a *pre-migration* baseline: it fails if the port drops a
// field, rather than only if someone edits a theme by hand.
func TestEveryBuiltInThemeDefinesEveryColor(t *testing.T) {
	// Field-by-field rather than reflection, so adding a colour to ThemeColors fails here until
	// it is deliberately covered — the same reason TestRegistryCoversEveryTool hardcodes a count.
	fields := func(c ThemeColors) map[string]string {
		return map[string]string{
			"bg_primary":       c.BgPrimary,
			"bg_secondary":     c.BgSecondary,
			"text_primary":     c.TextPrimary,
			"text_secondary":   c.TextSecondary,
			"text_muted":       c.TextMuted,
			"border_color":     c.BorderColor,
			"accent_primary":   c.AccentPrimary,
			"accent_secondary": c.AccentSecondary,
			"accent_hover":     c.AccentHover,
			"accent_bg":        c.AccentBg,
		}
	}

	if got := len(fields(ThemeColors{})); got != themeColorFieldCount {
		t.Fatalf("ThemeColors has %d colours mapped here but the contract says %d — update both this "+
			"test and the frontend's ThemeColors interface, index.css :root, and the Tailwind theme",
			got, themeColorFieldCount)
	}

	if len(DefaultThemes) == 0 {
		t.Fatal("no built-in themes are defined")
	}

	for _, theme := range DefaultThemes {
		for _, variant := range []struct {
			mode   string
			colors ThemeColors
		}{{"light", theme.Light}, {"dark", theme.Dark}} {
			for name, value := range fields(variant.colors) {
				if strings.TrimSpace(value) == "" {
					t.Errorf("theme %q (%s): colour %q is empty — it would render as an unset CSS "+
						"custom property", theme.Name, variant.mode, name)
				}
			}
		}
	}
}

// TestThemeColorsSerializeToTheExpectedCSSVariableNames pins the naming contract the whole theme
// system rests on: useTheme derives each CSS custom property from the JSON field name by replacing
// underscores with hyphens (`bg_primary` -> `--bg-primary`). Renaming a JSON tag here would
// silently retarget a CSS variable that index.css and the Tailwind theme still reference by the
// old name, so the utility keeps resolving — to nothing.
func TestThemeColorsSerializeToTheExpectedCSSVariableNames(t *testing.T) {
	raw, err := json.Marshal(ThemeColors{})
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var decoded map[string]string
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	want := []string{
		"bg_primary", "bg_secondary", "text_primary", "text_secondary", "text_muted",
		"border_color", "accent_primary", "accent_secondary", "accent_hover", "accent_bg",
	}
	if len(decoded) != len(want) {
		t.Errorf("ThemeColors serializes %d fields, expected %d: %v", len(decoded), len(want), decoded)
	}
	for _, key := range want {
		if _, ok := decoded[key]; !ok {
			t.Errorf("ThemeColors is missing the JSON field %q, which the frontend turns into --%s",
				key, strings.ReplaceAll(key, "_", "-"))
		}
	}
}

var (
	hexColorRe  = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	rgbaColorRe = regexp.MustCompile(`^rgba\(\s*(?:25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(?:25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(?:25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(?:0(?:\.\d+)?|1(?:\.0+)?|\.\d+)\s*\)$`)
)

func parseHexRGB(hex string) (r, g, b uint8, ok bool) {
	if !hexColorRe.MatchString(hex) {
		return 0, 0, 0, false
	}
	rv, err1 := strconv.ParseUint(hex[1:3], 16, 8)
	gv, err2 := strconv.ParseUint(hex[3:5], 16, 8)
	bv, err3 := strconv.ParseUint(hex[5:7], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, false
	}
	return uint8(rv), uint8(gv), uint8(bv), true
}

func relativeLuminance(r, g, b uint8) float64 {
	linearize := func(v uint8) float64 {
		c := float64(v) / 255.0
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*linearize(r) + 0.7152*linearize(g) + 0.0722*linearize(b)
}

func contrastRatio(hex1, hex2 string) (float64, bool) {
	r1, g1, b1, ok1 := parseHexRGB(hex1)
	r2, g2, b2, ok2 := parseHexRGB(hex2)
	if !ok1 || !ok2 {
		return 0, false
	}
	l1 := relativeLuminance(r1, g1, b1)
	l2 := relativeLuminance(r2, g2, b2)
	lighter, darker := l1, l2
	if darker > lighter {
		lighter, darker = darker, lighter
	}
	return (lighter + 0.05) / (darker + 0.05), true
}

// TestEveryBuiltInThemeMeetsContrastStandards verifies that every built-in theme uses valid
// color formats and meets WCAG 2.1 contrast thresholds in both light and dark modes.
func TestEveryBuiltInThemeMeetsContrastStandards(t *testing.T) {
	for _, theme := range DefaultThemes {
		for _, variant := range []struct {
			mode   string
			colors ThemeColors
		}{{"light", theme.Light}, {"dark", theme.Dark}} {
			c := variant.colors
			hexFields := map[string]string{
				"bg_primary":       c.BgPrimary,
				"bg_secondary":     c.BgSecondary,
				"text_primary":     c.TextPrimary,
				"text_secondary":   c.TextSecondary,
				"text_muted":       c.TextMuted,
				"border_color":     c.BorderColor,
				"accent_primary":   c.AccentPrimary,
				"accent_secondary": c.AccentSecondary,
				"accent_hover":     c.AccentHover,
			}
			for field, val := range hexFields {
				if !hexColorRe.MatchString(val) {
					t.Errorf("theme %q (%s): %s = %q is not a valid #RRGGBB hex color",
						theme.Name, variant.mode, field, val)
				}
			}
			if !hexColorRe.MatchString(c.AccentBg) && !rgbaColorRe.MatchString(c.AccentBg) {
				t.Errorf("theme %q (%s): accent_bg = %q is not a valid #RRGGBB hex or rgba(...) color",
					theme.Name, variant.mode, c.AccentBg)
			}

			checks := []struct {
				fgName, fg string
				bgName, bg string
				minRatio   float64
			}{
				{"text_primary", c.TextPrimary, "bg_primary", c.BgPrimary, 4.5},
				{"text_primary", c.TextPrimary, "bg_secondary", c.BgSecondary, 4.5},
				{"text_secondary", c.TextSecondary, "bg_primary", c.BgPrimary, 4.5},
				{"text_secondary", c.TextSecondary, "bg_secondary", c.BgSecondary, 4.5},
				{"text_muted", c.TextMuted, "bg_primary", c.BgPrimary, 3.0},
				{"text_muted", c.TextMuted, "bg_secondary", c.BgSecondary, 3.0},
				{"accent_primary", c.AccentPrimary, "bg_secondary", c.BgSecondary, 3.0},
			}

			for _, chk := range checks {
				ratio, ok := contrastRatio(chk.fg, chk.bg)
				if !ok {
					t.Errorf("theme %q (%s): unable to compute contrast for %s (%q) on %s (%q)",
						theme.Name, variant.mode, chk.fgName, chk.fg, chk.bgName, chk.bg)
					continue
				}
				if ratio < chk.minRatio {
					t.Errorf("theme %q (%s): %s (%s) on %s (%s) contrast = %.2f, want >= %.1f",
						theme.Name, variant.mode, chk.fgName, chk.fg, chk.bgName, chk.bg, ratio, chk.minRatio)
				}
			}
		}
	}
}
