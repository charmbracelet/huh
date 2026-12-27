package huh

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestThemeCharmNormalFg(t *testing.T) {
	// On a light background, the normal foreground color should be dark (235)
	// for readable contrast. On a dark background, it should be light (252).
	// See: https://github.com/charmbracelet/huh/issues/882

	light := ThemeCharm(false)
	dark := ThemeCharm(true)

	expectedLight := lipgloss.Color("235")
	expectedDark := lipgloss.Color("252")

	// Check Focused.Option foreground
	if got := light.Focused.Option.GetForeground(); got != expectedLight {
		t.Errorf("ThemeCharm(false).Focused.Option foreground = %v, want %v (light bg should use dark fg)", got, expectedLight)
	}
	if got := dark.Focused.Option.GetForeground(); got != expectedDark {
		t.Errorf("ThemeCharm(true).Focused.Option foreground = %v, want %v (dark bg should use light fg)", got, expectedDark)
	}

	// Check Focused.UnselectedOption foreground
	if got := light.Focused.UnselectedOption.GetForeground(); got != expectedLight {
		t.Errorf("ThemeCharm(false).Focused.UnselectedOption foreground = %v, want %v (light bg should use dark fg)", got, expectedLight)
	}
	if got := dark.Focused.UnselectedOption.GetForeground(); got != expectedDark {
		t.Errorf("ThemeCharm(true).Focused.UnselectedOption foreground = %v, want %v (dark bg should use light fg)", got, expectedDark)
	}

	// Check Blurred variants (Blurred inherits from Focused)
	if got := light.Blurred.Option.GetForeground(); got != expectedLight {
		t.Errorf("ThemeCharm(false).Blurred.Option foreground = %v, want %v", got, expectedLight)
	}
	if got := dark.Blurred.Option.GetForeground(); got != expectedDark {
		t.Errorf("ThemeCharm(true).Blurred.Option foreground = %v, want %v", got, expectedDark)
	}
	if got := light.Blurred.UnselectedOption.GetForeground(); got != expectedLight {
		t.Errorf("ThemeCharm(false).Blurred.UnselectedOption foreground = %v, want %v", got, expectedLight)
	}
	if got := dark.Blurred.UnselectedOption.GetForeground(); got != expectedDark {
		t.Errorf("ThemeCharm(true).Blurred.UnselectedOption foreground = %v, want %v", got, expectedDark)
	}
}
