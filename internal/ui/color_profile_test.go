package ui

import (
	"bytes"
	"fmt"

	"github.com/charmbracelet/colorprofile"
)

// This file is the single place where the test suite controls color
// downsampling for assertions on rendered output.
//
// Lip Gloss v1 downsampled inside Style.Render, so a test pinned a global
// profile with lipgloss.SetColorProfile and asserted on the rendered string.
// Lip Gloss v2 always renders full fidelity and downsamples when writing
// through a colorprofile.Writer, so the equivalent is to push the rendered
// string through a writer pinned to the profile the assertions describe.
//
// Tests that only strip ANSI sequences and check text do not need this at
// all: the text is identical at every profile.

// ansi256 downsamples a rendered string to the ANSI-256 profile, which is the
// profile the color assertions in this package describe.
func ansi256(s string) string {
	return downsample(colorprofile.ANSI256, s)
}

// downsample renders s through a writer pinned to profile.
func downsample(profile colorprofile.Profile, s string) string {
	var buf bytes.Buffer
	w := &colorprofile.Writer{Forward: &buf, Profile: profile}
	fmt.Fprint(w, s)
	return buf.String()
}

// noColorProfile downsamples a rendered string as a monochrome terminal
// would receive it.
func noColorProfile(s string) string {
	return downsample(colorprofile.Ascii, s)
}
