package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ThemeColors defines the color palette mapping for a single mode (light or dark).
// themeColorFieldCount is how many colours make up a theme variant. It is asserted rather than
// derived because the same ten names are restated in four places that must agree: this struct,
// the frontend's ThemeColors interface, the `:root` defaults in index.css, and the Tailwind theme
// that exposes each one as a utility colour. Changing the set means changing all four.
const themeColorFieldCount = 10

type ThemeColors struct {
	BgPrimary       string `json:"bg_primary"`
	BgSecondary     string `json:"bg_secondary"`
	TextPrimary     string `json:"text_primary"`
	TextSecondary   string `json:"text_secondary"`
	TextMuted       string `json:"text_muted"`
	BorderColor     string `json:"border_color"`
	AccentPrimary   string `json:"accent_primary"`
	AccentSecondary string `json:"accent_secondary"`
	AccentHover     string `json:"accent_hover"`
	AccentBg        string `json:"accent_bg"`
}

// ThemeSchedule defines an annual recurrence window (month/day, inclusive) or a named dynamic
// holiday rule such as "easter".
type ThemeSchedule struct {
	StartMonth int    `json:"start_month,omitempty"`
	StartDay   int    `json:"start_day,omitempty"`
	EndMonth   int    `json:"end_month,omitempty"`
	EndDay     int    `json:"end_day,omitempty"`
	Dynamic    string `json:"dynamic,omitempty"`
}

// Theme represents a custom or predefined theme, containing light and dark variants.
type Theme struct {
	Name        string         `json:"name"`
	DefaultMode string         `json:"default_mode"` // "light" or "dark"
	Light       ThemeColors    `json:"light"`
	Dark        ThemeColors    `json:"dark"`
	Custom      bool           `json:"custom"`             // true if user-created
	Schedule    *ThemeSchedule `json:"schedule,omitempty"` // nil = no schedule
}

// DefaultThemes defines the predefined themes available in NexWiki.
var DefaultThemes = []Theme{
	{
		Name:        "default",
		DefaultMode: "light",
		Custom:      false,
		Light: ThemeColors{
			BgPrimary:       "#f7f8fa",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#0f172a",
			TextSecondary:   "#334155",
			TextMuted:       "#5b677a",
			BorderColor:     "#dde3ec",
			AccentPrimary:   "#3b4fa8",
			AccentSecondary: "#5c548a",
			AccentHover:     "#2c3c86",
			AccentBg:        "#eef1fa",
		},
		Dark: ThemeColors{
			BgPrimary:       "#0d111a",
			BgSecondary:     "#141b29",
			TextPrimary:     "#eef2f7",
			TextSecondary:   "#c3cddb",
			TextMuted:       "#8493a8",
			BorderColor:     "#263246",
			AccentPrimary:   "#8aa0f0",
			AccentSecondary: "#6eb8a4",
			AccentHover:     "#a5b7f5",
			AccentBg:        "rgba(138, 160, 240, 0.16)",
		},
	},
	{
		Name:        "mlk-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 1, StartDay: 14, EndMonth: 1, EndDay: 22},
		Light: ThemeColors{
			BgPrimary:       "#f7f8fa",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#132238",
			TextSecondary:   "#2f4059",
			TextMuted:       "#5c6b80",
			BorderColor:     "#d8e0eb",
			AccentPrimary:   "#1e4b8f",
			AccentSecondary: "#9a7228",
			AccentHover:     "#16386e",
			AccentBg:        "#ebf1fa",
		},
		Dark: ThemeColors{
			BgPrimary:       "#0d1320",
			BgSecondary:     "#151e30",
			TextPrimary:     "#edf2f9",
			TextSecondary:   "#c2cde0",
			TextMuted:       "#8394ad",
			BorderColor:     "#263550",
			AccentPrimary:   "#7aa8e8",
			AccentSecondary: "#d4b06a",
			AccentHover:     "#9ac0f2",
			AccentBg:        "rgba(122, 168, 232, 0.16)",
		},
	},
	{
		Name:        "black-history-month",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 2, StartDay: 1, EndMonth: 2, EndDay: 28},
		Light: ThemeColors{
			BgPrimary:       "#faf6f0",
			BgSecondary:     "#fffdf9",
			TextPrimary:     "#241710",
			TextSecondary:   "#4a3529",
			TextMuted:       "#6e5a4e",
			BorderColor:     "#e6dacb",
			AccentPrimary:   "#992626",
			AccentSecondary: "#9a6d1f",
			AccentHover:     "#7a1c1c",
			AccentBg:        "#f6eae7",
		},
		Dark: ThemeColors{
			BgPrimary:       "#14100d",
			BgSecondary:     "#1e1814",
			TextPrimary:     "#f5efe6",
			TextSecondary:   "#cfc3b4",
			TextMuted:       "#988878",
			BorderColor:     "#352b24",
			AccentPrimary:   "#dfb05c",
			AccentSecondary: "#d9756c",
			AccentHover:     "#ebd08b",
			AccentBg:        "rgba(223, 176, 92, 0.16)",
		},
	},
	{
		Name:        "valentine-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 2, StartDay: 10, EndMonth: 2, EndDay: 18},
		Light: ThemeColors{
			BgPrimary:       "#fbf6f6",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#2b141a",
			TextSecondary:   "#52313a",
			TextMuted:       "#755760",
			BorderColor:     "#ead8dc",
			AccentPrimary:   "#9b2643",
			AccentSecondary: "#7a3b52",
			AccentHover:     "#7a1b33",
			AccentBg:        "#f7e8ec",
		},
		Dark: ThemeColors{
			BgPrimary:       "#160f12",
			BgSecondary:     "#21161b",
			TextPrimary:     "#f7eef0",
			TextSecondary:   "#d3bfc5",
			TextMuted:       "#9b838b",
			BorderColor:     "#3a2730",
			AccentPrimary:   "#e08a9d",
			AccentSecondary: "#c47a8e",
			AccentHover:     "#eba6b5",
			AccentBg:        "rgba(224, 138, 157, 0.16)",
		},
	},
	{
		Name:        "presidents-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 2, StartDay: 15, EndMonth: 2, EndDay: 22},
		Light: ThemeColors{
			BgPrimary:       "#f8f6f1",
			BgSecondary:     "#fffefb",
			TextPrimary:     "#162033",
			TextSecondary:   "#364154",
			TextMuted:       "#5f697a",
			BorderColor:     "#ded8cc",
			AccentPrimary:   "#1d3c73",
			AccentSecondary: "#96702a",
			AccentHover:     "#142c57",
			AccentBg:        "#ebeef5",
		},
		Dark: ThemeColors{
			BgPrimary:       "#0e131d",
			BgSecondary:     "#161e2d",
			TextPrimary:     "#f2f0ea",
			TextSecondary:   "#c6cbd6",
			TextMuted:       "#8791a4",
			BorderColor:     "#2a3548",
			AccentPrimary:   "#84a6db",
			AccentSecondary: "#d4b16a",
			AccentHover:     "#a1bce6",
			AccentBg:        "rgba(132, 166, 219, 0.16)",
		},
	},
	{
		Name:        "st-patricks-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 3, StartDay: 10, EndMonth: 4, EndDay: 2},
		Light: ThemeColors{
			BgPrimary:       "#f5f8f5",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#12261c",
			TextSecondary:   "#2f4a3c",
			TextMuted:       "#587063",
			BorderColor:     "#d5e2d8",
			AccentPrimary:   "#1f6b47",
			AccentSecondary: "#987224",
			AccentHover:     "#165236",
			AccentBg:        "#e7f2eb",
		},
		Dark: ThemeColors{
			BgPrimary:       "#0e1512",
			BgSecondary:     "#15201b",
			TextPrimary:     "#edf5f0",
			TextSecondary:   "#bfd1c6",
			TextMuted:       "#82998b",
			BorderColor:     "#273a31",
			AccentPrimary:   "#6ebd95",
			AccentSecondary: "#d6b265",
			AccentHover:     "#8dd0ad",
			AccentBg:        "rgba(110, 189, 149, 0.16)",
		},
	},
	{
		Name:        "easter",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{Dynamic: "easter"},
		Light: ThemeColors{
			BgPrimary:       "#faf8f5",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#241f2e",
			TextSecondary:   "#474157",
			TextMuted:       "#6a647a",
			BorderColor:     "#e3deea",
			AccentPrimary:   "#6a4f96",
			AccentSecondary: "#5a7a5c",
			AccentHover:     "#533c78",
			AccentBg:        "#f1edf8",
		},
		Dark: ThemeColors{
			BgPrimary:       "#12121a",
			BgSecondary:     "#1b1a26",
			TextPrimary:     "#f4f1f8",
			TextSecondary:   "#c8c3d6",
			TextMuted:       "#8e88a1",
			BorderColor:     "#2f2d40",
			AccentPrimary:   "#b39cd9",
			AccentSecondary: "#94b896",
			AccentHover:     "#c8b6e6",
			AccentBg:        "rgba(179, 156, 217, 0.16)",
		},
	},
	{
		Name:        "earth-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 4, StartDay: 19, EndMonth: 4, EndDay: 25},
		Light: ThemeColors{
			BgPrimary:       "#f7f6f2",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#1b261e",
			TextSecondary:   "#3b493f",
			TextMuted:       "#616e64",
			BorderColor:     "#dcdbd2",
			AccentPrimary:   "#2f6b48",
			AccentSecondary: "#2f6582",
			AccentHover:     "#235237",
			AccentBg:        "#eaf2ec",
		},
		Dark: ThemeColors{
			BgPrimary:       "#101513",
			BgSecondary:     "#18201d",
			TextPrimary:     "#f0f3ef",
			TextSecondary:   "#c3ccc5",
			TextMuted:       "#87968c",
			BorderColor:     "#2b3832",
			AccentPrimary:   "#74b58e",
			AccentSecondary: "#79acc7",
			AccentHover:     "#92c9a8",
			AccentBg:        "rgba(116, 181, 142, 0.16)",
		},
	},
	{
		Name:        "mothers-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 5, StartDay: 8, EndMonth: 5, EndDay: 14},
		Light: ThemeColors{
			BgPrimary:       "#fbf8f5",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#2c1d22",
			TextSecondary:   "#523e45",
			TextMuted:       "#756168",
			BorderColor:     "#e8dce0",
			AccentPrimary:   "#9c415c",
			AccentSecondary: "#4c7056",
			AccentHover:     "#7d3148",
			AccentBg:        "#f6eaee",
		},
		Dark: ThemeColors{
			BgPrimary:       "#161214",
			BgSecondary:     "#211b1e",
			TextPrimary:     "#f6f0f2",
			TextSecondary:   "#d0c2c7",
			TextMuted:       "#98868d",
			BorderColor:     "#382d32",
			AccentPrimary:   "#dc91a6",
			AccentSecondary: "#8eb599",
			AccentHover:     "#e8aebf",
			AccentBg:        "rgba(220, 145, 166, 0.16)",
		},
	},
	{
		Name:        "memorial-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 5, StartDay: 20, EndMonth: 6, EndDay: 10},
		Light: ThemeColors{
			BgPrimary:       "#f6f7f9",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#132035",
			TextSecondary:   "#334157",
			TextMuted:       "#5d6b80",
			BorderColor:     "#d8dfe8",
			AccentPrimary:   "#9e2a2f",
			AccentSecondary: "#224073",
			AccentHover:     "#7e1f23",
			AccentBg:        "#f6ebec",
		},
		Dark: ThemeColors{
			BgPrimary:       "#0e131c",
			BgSecondary:     "#161e2c",
			TextPrimary:     "#eff2f7",
			TextSecondary:   "#c3cbd9",
			TextMuted:       "#8592a6",
			BorderColor:     "#293548",
			AccentPrimary:   "#df7d80",
			AccentSecondary: "#84a6d9",
			AccentHover:     "#eb9a9d",
			AccentBg:        "rgba(223, 125, 128, 0.16)",
		},
	},
	{
		Name:        "d-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 6, StartDay: 5, EndMonth: 6, EndDay: 10},
		Light: ThemeColors{
			BgPrimary:       "#f4f5f6",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#18212b",
			TextSecondary:   "#3a4654",
			TextMuted:       "#606c7a",
			BorderColor:     "#d7dce2",
			AccentPrimary:   "#2f5378",
			AccentSecondary: "#806544",
			AccentHover:     "#223e5c",
			AccentBg:        "#eaeff5",
		},
		Dark: ThemeColors{
			BgPrimary:       "#101318",
			BgSecondary:     "#181d24",
			TextPrimary:     "#edf0f4",
			TextSecondary:   "#c1c8d1",
			TextMuted:       "#858f9c",
			BorderColor:     "#2b333e",
			AccentPrimary:   "#82a9cf",
			AccentSecondary: "#bfa17a",
			AccentHover:     "#9ec0e0",
			AccentBg:        "rgba(130, 169, 207, 0.16)",
		},
	},
	{
		Name:        "flag-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 6, StartDay: 12, EndMonth: 6, EndDay: 16},
		Light: ThemeColors{
			BgPrimary:       "#faf7f2",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#162038",
			TextSecondary:   "#374259",
			TextMuted:       "#616b80",
			BorderColor:     "#e2dcd1",
			AccentPrimary:   "#243e78",
			AccentSecondary: "#9e2e2b",
			AccentHover:     "#192d59",
			AccentBg:        "#eceff7",
		},
		Dark: ThemeColors{
			BgPrimary:       "#0f131c",
			BgSecondary:     "#171d2b",
			TextPrimary:     "#f5f2ec",
			TextSecondary:   "#c8ccd6",
			TextMuted:       "#8992a6",
			BorderColor:     "#2b3447",
			AccentPrimary:   "#85a3de",
			AccentSecondary: "#db7f7a",
			AccentHover:     "#a2bbe8",
			AccentBg:        "rgba(133, 163, 222, 0.16)",
		},
	},
	{
		Name:        "fathers-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 6, StartDay: 15, EndMonth: 6, EndDay: 21},
		Light: ThemeColors{
			BgPrimary:       "#f6f6f4",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#1a222e",
			TextSecondary:   "#3d4652",
			TextMuted:       "#626b75",
			BorderColor:     "#dcdbd6",
			AccentPrimary:   "#24486e",
			AccentSecondary: "#876838",
			AccentHover:     "#193554",
			AccentBg:        "#ebf0f5",
		},
		Dark: ThemeColors{
			BgPrimary:       "#111419",
			BgSecondary:     "#191e26",
			TextPrimary:     "#f1f2ef",
			TextSecondary:   "#c5c9ce",
			TextMuted:       "#88909c",
			BorderColor:     "#2c3440",
			AccentPrimary:   "#7fa6cf",
			AccentSecondary: "#c9a86e",
			AccentHover:     "#9dbde0",
			AccentBg:        "rgba(127, 166, 207, 0.16)",
		},
	},
	{
		Name:        "juneteenth",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 6, StartDay: 17, EndMonth: 6, EndDay: 21},
		Light: ThemeColors{
			BgPrimary:       "#faf7f2",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#1c1a17",
			TextSecondary:   "#423d36",
			TextMuted:       "#696258",
			BorderColor:     "#e3dcd0",
			AccentPrimary:   "#9c2626",
			AccentSecondary: "#226142",
			AccentHover:     "#7b1c1c",
			AccentBg:        "#f6eae8",
		},
		Dark: ThemeColors{
			BgPrimary:       "#111110",
			BgSecondary:     "#1b1a18",
			TextPrimary:     "#f5f2eb",
			TextSecondary:   "#ccc7bc",
			TextMuted:       "#918b80",
			BorderColor:     "#312e29",
			AccentPrimary:   "#e07b74",
			AccentSecondary: "#d4af5e",
			AccentHover:     "#eb9994",
			AccentBg:        "rgba(224, 123, 116, 0.16)",
		},
	},
	{
		Name:        "independence-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 6, StartDay: 28, EndMonth: 7, EndDay: 6},
		Light: ThemeColors{
			BgPrimary:       "#f9f8f5",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#141e33",
			TextSecondary:   "#333f54",
			TextMuted:       "#5e697d",
			BorderColor:     "#dce0e6",
			AccentPrimary:   "#a3262a",
			AccentSecondary: "#1f427a",
			AccentHover:     "#801c20",
			AccentBg:        "#f7eaeb",
		},
		Dark: ThemeColors{
			BgPrimary:       "#0c111c",
			BgSecondary:     "#141c2c",
			TextPrimary:     "#f2f4f8",
			TextSecondary:   "#c4ccda",
			TextMuted:       "#8592a8",
			BorderColor:     "#26334a",
			AccentPrimary:   "#e0787b",
			AccentSecondary: "#7ca6dc",
			AccentHover:     "#ec9699",
			AccentBg:        "rgba(224, 120, 123, 0.16)",
		},
	},
	{
		Name:        "labor-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 9, StartDay: 1, EndMonth: 9, EndDay: 7},
		Light: ThemeColors{
			BgPrimary:       "#f8f6f2",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#241d18",
			TextSecondary:   "#4a4038",
			TextMuted:       "#6e635a",
			BorderColor:     "#e1dad0",
			AccentPrimary:   "#9e5619",
			AccentSecondary: "#325478",
			AccentHover:     "#7d4211",
			AccentBg:        "#f6eee5",
		},
		Dark: ThemeColors{
			BgPrimary:       "#141210",
			BgSecondary:     "#1f1b18",
			TextPrimary:     "#f4f1ec",
			TextSecondary:   "#ccc5bc",
			TextMuted:       "#948b81",
			BorderColor:     "#36302a",
			AccentPrimary:   "#dfa158",
			AccentSecondary: "#82a9cc",
			AccentHover:     "#ebb778",
			AccentBg:        "rgba(223, 161, 88, 0.16)",
		},
	},
	{
		Name:        "patriots-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 9, StartDay: 8, EndMonth: 9, EndDay: 12},
		Light: ThemeColors{
			BgPrimary:       "#f5f6f7",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#171e26",
			TextSecondary:   "#3c4652",
			TextMuted:       "#616c78",
			BorderColor:     "#d9dee4",
			AccentPrimary:   "#354b63",
			AccentSecondary: "#5e6c7a",
			AccentHover:     "#26374a",
			AccentBg:        "#eceff3",
		},
		Dark: ThemeColors{
			BgPrimary:       "#101317",
			BgSecondary:     "#181d24",
			TextPrimary:     "#eef1f4",
			TextSecondary:   "#c2c9d1",
			TextMuted:       "#858f9b",
			BorderColor:     "#2b323d",
			AccentPrimary:   "#91a8c2",
			AccentSecondary: "#8c98a6",
			AccentHover:     "#abc0d6",
			AccentBg:        "rgba(145, 168, 194, 0.16)",
		},
	},
	{
		Name:        "constitution-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 9, StartDay: 15, EndMonth: 9, EndDay: 19},
		Light: ThemeColors{
			BgPrimary:       "#f9f5ec",
			BgSecondary:     "#fffdf8",
			TextPrimary:     "#241d15",
			TextSecondary:   "#4a3f32",
			TextMuted:       "#6e6253",
			BorderColor:     "#e2d7c5",
			AccentPrimary:   "#875d24",
			AccentSecondary: "#364b68",
			AccentHover:     "#694618",
			AccentBg:        "#f4ecdd",
		},
		Dark: ThemeColors{
			BgPrimary:       "#15120e",
			BgSecondary:     "#201b15",
			TextPrimary:     "#f5f0e6",
			TextSecondary:   "#cec5b6",
			TextMuted:       "#968c7d",
			BorderColor:     "#383026",
			AccentPrimary:   "#d4ad6a",
			AccentSecondary: "#89a3c4",
			AccentHover:     "#e3c388",
			AccentBg:        "rgba(212, 173, 106, 0.16)",
		},
	},
	{
		Name:        "indigenous-peoples-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 10, StartDay: 8, EndMonth: 10, EndDay: 14},
		Light: ThemeColors{
			BgPrimary:       "#faf6f0",
			BgSecondary:     "#fffdf9",
			TextPrimary:     "#261b15",
			TextSecondary:   "#4d3c32",
			TextMuted:       "#705e53",
			BorderColor:     "#e4d8c9",
			AccentPrimary:   "#a3492c",
			AccentSecondary: "#2d6e73",
			AccentHover:     "#82371f",
			AccentBg:        "#f6ece6",
		},
		Dark: ThemeColors{
			BgPrimary:       "#15110f",
			BgSecondary:     "#201a16",
			TextPrimary:     "#f6f0e8",
			TextSecondary:   "#d0c4b8",
			TextMuted:       "#988a7d",
			BorderColor:     "#382f28",
			AccentPrimary:   "#df8a6a",
			AccentSecondary: "#72b5b8",
			AccentHover:     "#eba488",
			AccentBg:        "rgba(223, 138, 106, 0.16)",
		},
	},
	{
		Name:        "halloween",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 10, StartDay: 15, EndMonth: 11, EndDay: 1},
		Light: ThemeColors{
			BgPrimary:       "#faf6ef",
			BgSecondary:     "#fffdf9",
			TextPrimary:     "#211916",
			TextSecondary:   "#473c36",
			TextMuted:       "#6d6058",
			BorderColor:     "#e5d8c8",
			AccentPrimary:   "#ad4d18",
			AccentSecondary: "#67467a",
			AccentHover:     "#8a3b10",
			AccentBg:        "#f7ece2",
		},
		Dark: ThemeColors{
			BgPrimary:       "#121011",
			BgSecondary:     "#1d191b",
			TextPrimary:     "#f5f0ea",
			TextSecondary:   "#cec5be",
			TextMuted:       "#968a83",
			BorderColor:     "#342d30",
			AccentPrimary:   "#e09456",
			AccentSecondary: "#b394c9",
			AccentHover:     "#ebae78",
			AccentBg:        "rgba(224, 148, 86, 0.16)",
		},
	},
	{
		Name:        "veterans-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 11, StartDay: 8, EndMonth: 11, EndDay: 12},
		Light: ThemeColors{
			BgPrimary:       "#f7f6f3",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#162033",
			TextSecondary:   "#364152",
			TextMuted:       "#5f6978",
			BorderColor:     "#dddad3",
			AccentPrimary:   "#99292c",
			AccentSecondary: "#8f6e2e",
			AccentHover:     "#781d20",
			AccentBg:        "#f5eaeb",
		},
		Dark: ThemeColors{
			BgPrimary:       "#0f131b",
			BgSecondary:     "#171d29",
			TextPrimary:     "#f3f2ee",
			TextSecondary:   "#c6cbd4",
			TextMuted:       "#8891a1",
			BorderColor:     "#2b3445",
			AccentPrimary:   "#dc7d7f",
			AccentSecondary: "#cfb06e",
			AccentHover:     "#e89b9d",
			AccentBg:        "rgba(220, 125, 127, 0.16)",
		},
	},
	{
		Name:        "thanksgiving",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 11, StartDay: 20, EndMonth: 12, EndDay: 5},
		Light: ThemeColors{
			BgPrimary:       "#faf6ee",
			BgSecondary:     "#fffdf8",
			TextPrimary:     "#261810",
			TextSecondary:   "#4d382a",
			TextMuted:       "#705c4d",
			BorderColor:     "#e5d8c6",
			AccentPrimary:   "#9e471c",
			AccentSecondary: "#94691e",
			AccentHover:     "#7c3513",
			AccentBg:        "#f6ece1",
		},
		Dark: ThemeColors{
			BgPrimary:       "#15110d",
			BgSecondary:     "#201a14",
			TextPrimary:     "#f6f0e6",
			TextSecondary:   "#d1c4b4",
			TextMuted:       "#988a79",
			BorderColor:     "#382e24",
			AccentPrimary:   "#e0a458",
			AccentSecondary: "#d4825c",
			AccentHover:     "#ecba7a",
			AccentBg:        "rgba(224, 164, 88, 0.16)",
		},
	},
	{
		Name:        "christmas",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 12, StartDay: 1, EndMonth: 12, EndDay: 25},
		Light: ThemeColors{
			BgPrimary:       "#f6f8f5",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#14231c",
			TextSecondary:   "#32453b",
			TextMuted:       "#5a6c62",
			BorderColor:     "#d8e1da",
			AccentPrimary:   "#9b242c",
			AccentSecondary: "#245e40",
			AccentHover:     "#7a1a21",
			AccentBg:        "#f6eaeb",
		},
		Dark: ThemeColors{
			BgPrimary:       "#0f1513",
			BgSecondary:     "#17201d",
			TextPrimary:     "#f2f5f2",
			TextSecondary:   "#c4d0c8",
			TextMuted:       "#86988e",
			BorderColor:     "#2a3832",
			AccentPrimary:   "#df797e",
			AccentSecondary: "#d6b467",
			AccentHover:     "#eb989c",
			AccentBg:        "rgba(223, 121, 126, 0.16)",
		},
	},
	{
		Name:        "pearl-harbor-remembrance-day",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 12, StartDay: 7, EndMonth: 12, EndDay: 10},
		Light: ThemeColors{
			BgPrimary:       "#f4f6f8",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#14202c",
			TextSecondary:   "#364554",
			TextMuted:       "#5d6c7a",
			BorderColor:     "#d5dde5",
			AccentPrimary:   "#294b6b",
			AccentSecondary: "#7c674c",
			AccentHover:     "#1d3852",
			AccentBg:        "#e9eff5",
		},
		Dark: ThemeColors{
			BgPrimary:       "#0e1319",
			BgSecondary:     "#161e27",
			TextPrimary:     "#edf2f6",
			TextSecondary:   "#c1cbd5",
			TextMuted:       "#8391a0",
			BorderColor:     "#283543",
			AccentPrimary:   "#7ea6cc",
			AccentSecondary: "#bda688",
			AccentHover:     "#9bc0e0",
			AccentBg:        "rgba(126, 166, 204, 0.16)",
		},
	},
	{
		Name:        "new-years",
		DefaultMode: "light",
		Custom:      false,
		Schedule:    &ThemeSchedule{StartMonth: 12, StartDay: 26, EndMonth: 1, EndDay: 7},
		Light: ThemeColors{
			BgPrimary:       "#f9f8f4",
			BgSecondary:     "#ffffff",
			TextPrimary:     "#1c1b18",
			TextSecondary:   "#44413c",
			TextMuted:       "#6a665f",
			BorderColor:     "#e2dfd7",
			AccentPrimary:   "#8c681c",
			AccentSecondary: "#525a66",
			AccentHover:     "#6e5013",
			AccentBg:        "#f5efe0",
		},
		Dark: ThemeColors{
			BgPrimary:       "#111113",
			BgSecondary:     "#1a1a1e",
			TextPrimary:     "#f5f4f0",
			TextSecondary:   "#cccac4",
			TextMuted:       "#908e88",
			BorderColor:     "#303036",
			AccentPrimary:   "#d8b96e",
			AccentSecondary: "#b5b9c2",
			AccentHover:     "#e6cc8a",
			AccentBg:        "rgba(216, 185, 110, 0.16)",
		},
	},
}

// ThemeStore handles persistent custom theme files in the wiki's data directory.
type ThemeStore struct {
	filePath string
	// mu guards custom_themes.json. Writers must hold it across the whole load-modify-save, which
	// is what UpdateCustomThemes is for: two requests that each load, change and save under
	// separate holds can both start from the same list, and the later save discards the other's
	// change.
	mu sync.RWMutex
}

// errLoadCustomThemes marks an UpdateCustomThemes error as a failure to read the existing file,
// so callers can report it apart from a failed save.
var errLoadCustomThemes = errors.New("loading custom themes")

// NewThemeStore builds a new ThemeStore.
func NewThemeStore(dataDir string) *ThemeStore {
	return &ThemeStore{
		filePath: filepath.Join(dataDir, "custom_themes.json"),
	}
}

// LoadCustomThemes reads user-created themes from custom_themes.json.
func (ts *ThemeStore) LoadCustomThemes() ([]Theme, error) {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	return ts.loadCustomThemesLocked()
}

// SaveCustomThemes persists user-created themes to custom_themes.json, replacing whatever is there.
// To change the existing list, use UpdateCustomThemes.
func (ts *ThemeStore) SaveCustomThemes(themes []Theme) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return ts.saveCustomThemesLocked(themes)
}

// UpdateCustomThemes loads the custom themes, passes them to modify, and saves what it returns, all
// under one hold of the store's lock, so concurrent updates cannot lose one another's changes. If
// modify returns an error, nothing is saved and that error is returned unchanged; a failure to load
// the existing file wraps errLoadCustomThemes. modify runs with the lock held, so it must be quick
// and must not call back into the ThemeStore, which would deadlock.
func (ts *ThemeStore) UpdateCustomThemes(modify func([]Theme) ([]Theme, error)) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	themes, err := ts.loadCustomThemesLocked()
	if err != nil {
		return fmt.Errorf("%w: %w", errLoadCustomThemes, err)
	}
	themes, err = modify(themes)
	if err != nil {
		return err
	}
	return ts.saveCustomThemesLocked(themes)
}

// loadCustomThemesLocked is LoadCustomThemes's body. The caller must hold mu, for reading at least.
func (ts *ThemeStore) loadCustomThemesLocked() ([]Theme, error) {
	if _, err := os.Stat(ts.filePath); os.IsNotExist(err) {
		return []Theme{}, nil
	}

	data, err := os.ReadFile(ts.filePath)
	if err != nil {
		return nil, err
	}

	var themes []Theme
	if err := json.Unmarshal(data, &themes); err != nil {
		return nil, err
	}

	return themes, nil
}

// saveCustomThemesLocked is SaveCustomThemes's body. The caller must hold mu for writing.
func (ts *ThemeStore) saveCustomThemesLocked(themes []Theme) error {
	data, err := json.MarshalIndent(themes, "", "  ")
	if err != nil {
		return err
	}

	// Ensure target directory exists
	dir := filepath.Dir(ts.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Atomically, so a crash mid-write leaves the old file rather than a truncated one that fails
	// every later load. Storage.writeMu is not needed: the data directory root, where this file
	// lives, is swept for leftovers only at startup, never alongside live writes.
	return writeFileAtomic(ts.filePath, data, 0644)
}

// gregorianEaster returns Easter Sunday (UTC midnight) for the given Gregorian year
// using the Anonymous Gregorian (Meeus/Jones/Butcher) algorithm.
func gregorianEaster(year int) time.Time {
	a := year % 19
	b := year / 100
	c := year % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := ((h + l - 7*m + 114) % 31) + 1
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

// themeActiveToday checks if the given time falls inside the theme's annual date range or
// dynamic holiday schedule.
func themeActiveToday(schedule *ThemeSchedule, now time.Time) bool {
	if schedule == nil {
		return false
	}

	if schedule.Dynamic != "" {
		if schedule.Dynamic == "easter" {
			easter := gregorianEaster(now.Year())
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
			start := easter.AddDate(0, 0, -5)
			end := easter.AddDate(0, 0, 2)
			return !today.Before(start) && !today.After(end)
		}
		return false
	}

	if schedule.StartMonth == 0 || schedule.StartDay == 0 || schedule.EndMonth == 0 || schedule.EndDay == 0 {
		return false
	}

	month := int(now.Month())
	day := now.Day()

	current := month*100 + day
	start := schedule.StartMonth*100 + schedule.StartDay
	end := schedule.EndMonth*100 + schedule.EndDay

	if start <= end {
		return current >= start && current <= end
	}

	// Wrapping range (wraps over Dec 31 / Jan 1)
	return current >= start || current <= end
}

// ResolveScheduledTheme deterministically selects the active theme from the candidates.
func ResolveScheduledTheme(themes []Theme, now time.Time) string {
	var candidates []Theme
	for _, theme := range themes {
		if theme.Schedule != nil && themeActiveToday(theme.Schedule, now) {
			candidates = append(candidates, theme)
		}
	}

	if len(candidates) == 0 {
		return ""
	}
	if len(candidates) == 1 {
		return candidates[0].Name
	}

	// Overlap: deterministic date-based seed
	dateStr := now.Format("20060102")
	var hash int64
	for _, c := range dateStr {
		hash = 31*hash + int64(c)
	}

	index := hash % int64(len(candidates))
	if index < 0 {
		index = -index
	}
	return candidates[index].Name
}
