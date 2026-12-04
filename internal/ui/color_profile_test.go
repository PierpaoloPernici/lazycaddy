package ui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// This file is the single place where the test suite pins the Lip Gloss color
// profile. Rendering assertions compare styled output, so the profile cannot
// depend on the terminal that runs the tests: the suite pins 256 colors for
// the tests that assert on ANSI output and leaves the rest on the ASCII
// profile, which is what a non-color terminal produces.
//
// Keeping the pinning in one file means a change to how the profile is set
// (Lip Gloss v2 replaced the global setter with a writer profile) touches one
// place instead of every test that asserts on rendered output.

// withANSIColorProfile pins the color profile to 256 colors for the duration
// of t and restores the ASCII profile afterwards. Use it in tests that assert
// on ANSI output.
func withANSIColorProfile(t *testing.T) {
	withColorProfile(t, termenv.ANSI256, termenv.Ascii)
}

// withColorProfile pins profile for the duration of t and restores
// restoreProfile afterwards. Prefer withANSIColorProfile unless the test needs
// a specific profile, for example the no-color fallback.
func withColorProfile(t *testing.T, profile, restoreProfile termenv.Profile) {
	t.Helper()
	lipgloss.SetColorProfile(profile)
	t.Cleanup(func() { lipgloss.SetColorProfile(restoreProfile) })
}

// ansiColorProfile is withANSIColorProfile for rendering helpers that do not
// have a *testing.T in scope. Use it as:
//
//	defer ansiColorProfile()()
func ansiColorProfile() func() {
	lipgloss.SetColorProfile(termenv.ANSI256)
	return func() { lipgloss.SetColorProfile(termenv.Ascii) }
}
