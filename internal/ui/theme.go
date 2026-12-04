package ui

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
)

// Theme colors for lazycaddy. AdaptiveColor pairs resolve to the Light
// value on light backgrounds and the Dark value on dark backgrounds.
// lipgloss auto-degrades each pair to the detected terminal profile
// (TrueColor → ANSI-256 → ANSI-16 → Ascii/NoColor), so the fallback is
// free. At Ascii/NoColor only Bold, Reverse and Underline survive; every
// color-coded affordance also uses Bold or Reverse so state never depends
// on color alone.
var (
	// accentColor is the single primary accent used consistently for
	// focused panes, selected rows, active section titles, the brand
	// label and key hints.
	accentColor = compat.AdaptiveColor{Light: lipgloss.Color("#0969da"), Dark: lipgloss.Color("#58a6ff")}

	// Semantic colors are intentionally distinct from the accent.
	successColor = compat.AdaptiveColor{Light: lipgloss.Color("#22863a"), Dark: lipgloss.Color("#85e89d")}
	warningColor = compat.AdaptiveColor{Light: lipgloss.Color("#b08800"), Dark: lipgloss.Color("#ffea7f")}
	errorColor   = compat.AdaptiveColor{Light: lipgloss.Color("#cb2431"), Dark: lipgloss.Color("#f97583")}

	// infoColor and mutedColor are neutral greys used for status text,
	// dim labels and secondary metadata.
	infoColor  = compat.AdaptiveColor{Light: lipgloss.Color("#57606a"), Dark: lipgloss.Color("#8b949e")}
	mutedColor = compat.AdaptiveColor{Light: lipgloss.Color("#6e7781"), Dark: lipgloss.Color("#7d8590")}

	// Palette surfaces stay close to the application's dark navy canvas.
	paletteBackground = compat.AdaptiveColor{Light: lipgloss.Color("#ffffff"), Dark: lipgloss.Color("#161b22")}

	// Chrome and status surfaces separate the persistent navigation bands from
	// the main panes. Header and footer intentionally share one deep surface,
	// while the transient status strip uses a lighter neutral slate.
	chromeBackground = paletteBackground
	statusBackground = compat.AdaptiveColor{Light: lipgloss.Color("#eaeef2"), Dark: lipgloss.Color("#171b22")}

	// Badge foregrounds adapt to the same light/dark terminal context as
	// their semantic backgrounds. This avoids low-contrast light-grey text
	// on green or amber badges in ANSI terminals.
	badgeSuccessForeground = compat.AdaptiveColor{Light: lipgloss.Color("#ffffff"), Dark: lipgloss.Color("#0d1117")}
	badgeWarningForeground = compat.AdaptiveColor{Light: lipgloss.Color("#ffffff"), Dark: lipgloss.Color("#0d1117")}
	badgeErrorForeground   = compat.AdaptiveColor{Light: lipgloss.Color("#ffffff"), Dark: lipgloss.Color("#0d1117")}
	badgeMutedForeground   = compat.AdaptiveColor{Light: lipgloss.Color("#ffffff"), Dark: lipgloss.Color("#ffffff")}
	badgeReloadForeground  = compat.AdaptiveColor{Light: lipgloss.Color("#ffffff"), Dark: lipgloss.Color("#0d1117")}
)
