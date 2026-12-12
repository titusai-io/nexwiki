# NexWiki Customizable Themes Engine Guide 🎨

Welcome to the customizable dual-mode theme engine documentation. NexWiki includes a styling system where every theme defines **both a Light Mode and a Dark Mode variant**, designed for balanced traditional aesthetics and **WCAG AA contrast readability** across backgrounds, headings, body copy, muted metadata, borders, and accents. The mode button in the sidebar header cycles through three states:

* **☀️ Light** — always use the active theme's light variant.
* **🌙 Dark** — always use the active theme's dark variant.
* **🌗 Auto** (the default) — follow your operating system / browser color scheme (`prefers-color-scheme`), switching live when the OS switches between light and dark. Supported in Chrome, Safari, Firefox, and Microsoft Edge.

Choosing Light or Dark saves an explicit preference in your browser; choosing Auto clears it and resumes following the system.

This guide covers:
1. **Configuring Default Themes & Seasonal Scheduling** via command-line flags and environment variables.
2. **Built-in System Themes** — all 25 dual-mode themes (`default` + 24 US holiday and remembrance observances).
3. **Automatic Seasonal Scheduling** — fixed annual date windows and dynamic Gregorian Easter scheduling.
4. **Subtle Traditional Seasonal View Motifs** — quiet Light/Dark-aware vector tailpieces in reading views.
5. **Designing Custom Themes** directly inside the interactive UI using integrated color pickers and optional schedules.
6. **Theme Persistence and Portability** on disk (`custom_themes.json`).

---

## 🚀 1. Configuration on Server Startup

You can set the initial default theme and opt-in seasonal scheduling for your NexWiki deployment using command-line startup flags or environment variables. The configured default theme serves as the initial theme for new browser sessions before users choose a theme in the UI.

### Option A: Command-Line Flags
Use the `-theme` and `-theme-scheduling` flags when running the compiled Go binary:

```bash
# Boot NexWiki with a specific default theme and opt-in seasonal auto-switching
./nexwiki -theme default -theme-scheduling -name "My Personal Brain" -data ./wiki-data
```

### Option B: Environment Variables
Alternatively, set `NEXWIKI_THEME` and `NEXWIKI_THEME_SCHEDULING`. Environment variables override command-line flags when present:

```bash
# Set default theme and enable seasonal scheduling via environment variables
export NEXWIKI_THEME="default"
export NEXWIKI_THEME_SCHEDULING="true"
./nexwiki -data ./wiki-data
```

If no theme configuration is specified, NexWiki defaults to `"default"` with seasonal scheduling disabled.

---

## 🎨 2. Built-in System Themes

NexWiki ships with **25 built-in dual-mode themes** (`default` plus **24 holiday and remembrance themes**). Every built-in theme sets `light` as its `default_mode` while providing carefully tuned Light and Dark palettes engineered for traditional visual harmony and WCAG AA text and accent readability.

Active theme tokens style all core application surfaces—including the Home dashboard, Article Reader, Search Results, Backlinks panel, 404 view, and dropdown menus—so switching themes or toggling Light/Dark mode keeps every view cohesive.

### Complete Built-in Theme Catalog

| # | Theme | Slug (`-theme`) | Seasonal Schedule | Palette Character (Light / Dark) |
|---|---|---|---|---|
| 1 | **Default** | `default` | None | Slate-white (`#f7f8fa`) & indigo (`#3b4fa8`) / Deep slate (`#0d111a`), soft indigo (`#8aa0f0`) & sage-teal (`#6eb8a4`) |
| 2 | **MLK Day** | `mlk-day` | Jan 14 – Jan 22 | Crisp slate (`#f7f8fa`), civic blue (`#1e4b8f`) & warm gold (`#9a7228`) / Deep civic navy (`#0d1320`), sky blue (`#7aa8e8`) & gold (`#d4b06a`) |
| 3 | **Black History Month** | `black-history-month` | Feb 1 – Feb 28 | Warm parchment (`#faf6f0`), heritage crimson (`#992626`) & ochre gold (`#9a6d1f`) / Deep espresso (`#14100d`), ochre gold (`#dfb05c`) & warm crimson (`#d9756c`) |
| 4 | **Valentine's Day** | `valentine-day` | Feb 10 – Feb 18 | Soft porcelain blush (`#fbf6f6`), classic rose (`#9b2643`) & berry (`#7a3b52`) / Deep burgundy-ebony (`#160f12`), soft rose (`#e08a9d`) & muted berry (`#c47a8e`) |
| 5 | **Presidents' Day** | `presidents-day` | Feb 15 – Feb 22 | Parchment ivory (`#f8f6f1`), heritage navy (`#1d3c73`) & antique brass (`#96702a`) / Slate navy (`#0e131d`), soft heritage blue (`#84a6db`) & brass (`#d4b16a`) |
| 6 | **St. Patrick's Day** | `st-patricks-day` | Mar 10 – Apr 2 | Pale sage-white (`#f5f8f5`), clover green (`#1f6b47`) & antique gold (`#987224`) / Deep pine (`#0e1512`), soft emerald (`#6ebd95`) & warm gold (`#d6b265`) |
| 7 | **Easter** | `easter` | `Easter (movable)` (`dynamic: "easter"`) | Warm spring alabaster (`#faf8f5`), muted lavender (`#6a4f96`) & sage (`#5a7a5c`) / Twilight plum-slate (`#12121a`), soft lavender (`#b39cd9`) & sage (`#94b896`) |
| 8 | **Earth Day** | `earth-day` | Apr 19 – Apr 25 | Natural linen (`#f7f6f2`), botanical forest (`#2f6b48`) & ocean slate (`#2f6582`) / Deep woodland slate (`#101513`), leaf green (`#74b58e`) & ocean blue (`#79acc7`) |
| 9 | **Mother's Day** | `mothers-day` | May 8 – May 14 | Warm cream (`#fbf8f5`), carnation rose (`#9c415c`) & foliage green (`#4c7056`) / Warm charcoal-rose (`#161214`), soft carnation (`#dc91a6`) & sage (`#8eb599`) |
| 10 | **Memorial Day** | `memorial-day` | May 20 – Jun 10 | Dignified slate-white (`#f6f7f9`), Flanders poppy red (`#9e2a2f`) & memorial navy (`#224073`) / Evening navy (`#0e131c`), soft poppy (`#df7d80`) & slate blue (`#84a6d9`) |
| 11 | **D-Day** | `d-day` | Jun 5 – Jun 10 | Maritime slate-white (`#f4f5f6`), naval blue (`#2f5378`) & weathered brass (`#806544`) / Deep maritime slate (`#101318`), naval blue (`#82a9cf`) & weathered brass (`#bfa17a`) |
| 12 | **Flag Day** | `flag-day` | Jun 12 – Jun 16 | Antique parchment (`#faf7f2`), Old Glory navy (`#243e78`) & heritage crimson (`#9e2e2b`) / Midnight navy (`#0f131c`), soft navy (`#85a3de`) & muted crimson (`#db7f7a`) |
| 13 | **Father's Day** | `fathers-day` | Jun 15 – Jun 21 | Tailored stone-white (`#f6f6f4`), classic navy (`#24486e`) & saddle brass (`#876838`) / Charcoal navy (`#111419`), slate blue (`#7fa6cf`) & warm brass (`#c9a86e`) |
| 14 | **Juneteenth** | `juneteenth` | Jun 17 – Jun 21 | Warm ivory (`#faf7f2`), liberation crimson (`#9c2626`) & heritage emerald (`#226142`) / Deep obsidian (`#111110`), warm crimson (`#e07b74`) & starburst gold (`#d4af5e`) |
| 15 | **Independence Day** | `independence-day` | Jun 28 – Jul 6 | Warm linen-white (`#f9f8f5`), patriotic crimson (`#a3262a`) & colonial navy (`#1f427a`) / Starry midnight navy (`#0c111c`), soft crimson (`#e0787b`) & colonial blue (`#7ca6dc`) |
| 16 | **Labor Day** | `labor-day` | Sep 1 – Sep 7 | Warm craft paper (`#f8f6f2`), harvest amber (`#9e5619`) & workwear indigo (`#325478`) / Dark walnut (`#141210`), warm amber (`#dfa158`) & steel blue (`#82a9cc`) |
| 17 | **Patriot Day (Sep 11 Remembrance)** | `patriots-day` | Sep 8 – Sep 12 | Quiet alabaster (`#f5f6f7`), solemn slate blue (`#354b63`) & pewter (`#5e6c7a`) / Quiet charcoal-navy (`#101317`), soft slate (`#91a8c2`) & pewter (`#8c98a6`) |
| 18 | **Constitution Day** | `constitution-day` | Sep 15 – Sep 19 | Aged parchment (`#f9f5ec`), sepia ink-bronze (`#875d24`) & colonial slate (`#364b68`) / Antique leather-ebony (`#15120e`), parchment gold (`#d4ad6a`) & colonial slate (`#89a3c4`) |
| 19 | **Indigenous Peoples' Day** | `indigenous-peoples-day` | Oct 8 – Oct 14 | Warm adobe-linen (`#faf6f0`), terracotta ochre (`#a3492c`) & deep turquoise (`#2d6e73`) / Deep earth umber (`#15110f`), soft terracotta (`#df8a6a`) & turquoise (`#72b5b8`) |
| 20 | **Halloween** | `halloween` | Oct 15 – Nov 1 | Harvest cream (`#faf6ef`), burnt pumpkin (`#ad4d18`) & muted plum (`#67467a`) / Autumn charcoal (`#121011`), warm amber-pumpkin (`#e09456`) & soft plum (`#b394c9`) |
| 21 | **Veterans Day** | `veterans-day` | Nov 8 – Nov 12 | Stone-ivory (`#f7f6f3`), service crimson (`#99292c`) & honor brass (`#8f6e2e`) / Evening slate-navy (`#0f131b`), muted crimson (`#dc7d7f`) & honor gold (`#cfb06e`) |
| 22 | **Thanksgiving** | `thanksgiving` | Nov 20 – Dec 5 | Warm harvest cream (`#faf6ee`), russet spice (`#9e471c`) & harvest gold (`#94691e`) / Rich walnut-umber (`#15110d`), golden harvest (`#e0a458`) & warm russet (`#d4825c`) |
| 23 | **Christmas** | `christmas` | Dec 1 – Dec 25 | Winter snow-sage (`#f6f8f5`), holly crimson (`#9b242c`) & evergreen pine (`#245e40`) / Deep evergreen (`#0f1513`), soft holly red (`#df797e`) & candlelight gold (`#d6b467`) |
| 24 | **Pearl Harbor Remembrance Day** | `pearl-harbor-remembrance-day` | Dec 7 – Dec 10 | Sea-mist white (`#f4f6f8`), Pacific naval blue (`#294b6b`) & weathered bronze (`#7c674c`) / Deep Pacific night (`#0e1319`), soft naval blue (`#7ea6cc`) & muted bronze (`#bda688`) |
| 25 | **New Year's** | `new-years` | Dec 26 – Jan 7 | Champagne ivory (`#f9f8f4`), burnished gold (`#8c681c`) & evening pewter (`#525a66`) / Midnight obsidian (`#111113`), champagne gold (`#d8b96e`) & silver (`#b5b9c2`) |

---

## 📅 3. Automatic Seasonal Scheduling

When `-theme-scheduling` (or `NEXWIKI_THEME_SCHEDULING=true`) is enabled, NexWiki automatically selects any built-in or custom theme whose schedule covers the current date (falling back to the configured default theme when no scheduled theme is active).

NexWiki supports two schedule definitions:

### Fixed Annual Windows
Fixed schedules use inclusive `start_month`, `start_day`, `end_month`, and `end_day` fields:
* Standard ranges fall within the same calendar year (for example, `christmas`: Dec 1 – Dec 25).
* Year-wrapping ranges seamlessly span December into January (for example, `new-years`: Dec 26 – Jan 7).
* In the **Wiki Theme Manager**, fixed schedules appear on a badge such as `Dec 1 - Dec 25`.

### Dynamic Easter Scheduling
Because Easter is a movable feast, the built-in `easter` theme uses a named dynamic rule (`"dynamic": "easter"`) instead of fixed month/day boundaries:
* Each year, NexWiki computes Gregorian Easter Sunday using the Anonymous Gregorian (Meeus/Jones/Butcher) algorithm.
* The theme is active from **5 days before through 2 days after Easter Sunday** (inclusive, `[Easter - 5 days, Easter + 2 days]`).
* In the **Wiki Theme Manager**, its schedule badge displays **`Easter (movable)`**.

### Overlap Resolution
When two or more scheduled themes overlap on the same calendar date (such as `memorial-day` and `d-day`, `fathers-day` and `juneteenth`, `thanksgiving` and `christmas`, or an early `easter` overlapping `st-patricks-day`), NexWiki resolves the tie deterministically for that day using a date-seeded hash (`YYYYMMDD`) so all requests on the same date see a consistent theme.

---

## 🌿 4. Subtle Traditional Seasonal View Motifs

Every one of the **24 built-in holiday and remembrance themes** includes a bespoke, softly colored traditional vector tailpiece (such as a dove with olive sprig for `mlk-day`, a trumpet spring lily for `easter`, a meridian globe with oak leaves for `earth-day`, a Flanders poppy for `memorial-day`, a parchment scroll and quill for `constitution-day`, a woven sun medallion for `indigenous-peoples-day`, an heirloom botanical pumpkin for `halloween`, a maritime anchor for `pearl-harbor-remembrance-day`, or an evergreen holly wreath for `christmas`).

Motifs are designed to feel like quiet bookplate endpieces rather than distracting banners:
* **Placement**: Centered at the bottom of the **Home**, **Article**, and **Search** views, framed by subtle fading hairline rules.
* **Light & Dark Adaptation**: Each motif carries dedicated Light Mode and Dark Mode soft palettes so it blends naturally with the active surface.
* **Non-intrusive & Accessible**: Rendered as purely decorative elements (`aria-hidden="true"`, non-selectable, non-interactive).
* **Intentionally Omitted Elsewhere**:
  * The **`default` theme** and all **custom themes** render no ornament, keeping standard workspaces clean.
  * Motifs are omitted from the **Markdown Editor**, the **404 Not Found** view, and **print / PDF exports** (`no-print`).

---

## 🛠️ 5. Designing Custom Themes in the UI

You can craft and refine custom dual-variant themes directly inside the browser.

### Accessing the Theme Manager
1. In the sidebar's branding header, click the **Theme Palette Button 🎨** next to the Light/Dark/Auto mode toggle.
2. This opens the **Wiki Theme Manager Modal**.

### Creating a Theme
1. In the Theme Manager, click **+ Create Custom Theme** at the bottom of the left column.
2. In the designer panel:
   * Enter a **Theme Name** (e.g., `Emerald Forest` or `Solar Breeze`). The reserved name `default` cannot be used.
   * Select the **Default Active Mode** (Light or Dark).
   * *(Optional)* Toggle **Enable Theme Schedule** to configure an inclusive annual start and end window (`Start Window` to `End Window (Inclusive)`).
3. Select the **☀️ Light Variant Colors** tab and customize the 10 color tokens (`bg_primary`, `bg_secondary`, `text_primary`, `text_secondary`, `text_muted`, `border_color`, `accent_primary`, `accent_secondary`, `accent_hover`, `accent_bg`) using either the visual color picker or hex/RGBA inputs.
4. Select the **🌙 Dark Variant Colors** tab and specify the dark-mode color tokens.
5. Click **Save Custom Theme**.

### Activating and Deleting Themes
* **Activate**: Click any theme in the left list to select and preview its Light and Dark palette swatches, or click **Activate Theme** at the bottom of the details card to apply it and close the modal.
* **Delete**: Click the **Trash Icon 🗑️** next to any custom theme in the sidebar list to permanently delete it. *(Built-in system themes cannot be deleted.)*

---

## 💾 6. Theme Persistence and Portability

Custom themes are managed by NexWiki's Go storage subsystem so they remain portable alongside your wiki data:

* **File Storage**: Custom themes are saved atomically to `custom_themes.json` inside your designated wiki data directory (e.g., `./data/custom_themes.json`).
* **Session Persistence**: When you select a theme in the browser, your choice is saved in local storage so reloading the page or opening bookmarked articles preserves your preferred theme.
* **Cross-Device Portability**: Because custom themes live directly inside the data directory, backing up or moving your wiki folder to another machine or Docker container preserves all custom themes and schedules.

### Example: Inside `custom_themes.json`
```json
[
  {
    "name": "Solar Breeze",
    "default_mode": "light",
    "schedule": {
      "start_month": 6,
      "start_day": 20,
      "end_month": 8,
      "end_day": 31
    },
    "light": {
      "bg_primary": "#fffbeb",
      "bg_secondary": "#ffffff",
      "text_primary": "#78350f",
      "text_secondary": "#92400e",
      "text_muted": "#b45309",
      "border_color": "#fef3c7",
      "accent_primary": "#d97706",
      "accent_secondary": "#b45309",
      "accent_hover": "#92400e",
      "accent_bg": "#fef3c7"
    },
    "dark": {
      "bg_primary": "#1c1917",
      "bg_secondary": "#292524",
      "text_primary": "#fafaf9",
      "text_secondary": "#d6d3d1",
      "text_muted": "#a8a29e",
      "border_color": "#44403c",
      "accent_primary": "#f59e0b",
      "accent_secondary": "#d97706",
      "accent_hover": "#fbbf24",
      "accent_bg": "rgba(217, 119, 6, 0.2)"
    },
    "custom": true
  }
]
```

*(For a movable Easter schedule in JSON, a `schedule` object uses `"dynamic": "easter"` instead of `start_month`/`start_day`/`end_month`/`end_day`.)*
