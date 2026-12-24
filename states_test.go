package css

import (
	"strings"
	"testing"
)

// A brand colour set with Theme must reach a widget's hover, focus and press: a site with its own colour showed the
// catalog's #654FF0 when its hero button was pressed (PUBLIC_PRESENCE P9). Both halves were baked from the catalog —
// the static fallback and the color-mix() a modern browser reads.
func TestThemeBrandReachesInteractionStates(t *testing.T) {
	const brand = "#0a7d4f"
	sheet := Theme(Set(ColorPrimary, brand)).String()
	for _, c := range []struct {
		state string
		ref   string
		mix   float64
	}{
		{"-hovered", Hover(ColorPrimary), 0.15},
		{"-focused", Focus(ColorPrimary), 0.30},
		{"-pressed", Press(ColorPrimary), 0.45},
	} {
		if strings.Contains(c.ref, ColorPrimary.Dark) {
			t.Errorf("%s bakes the catalog colour %s, a Theme cannot reach it: %s", c.state, ColorPrimary.Dark, c.ref)
		}
		static := staticMix(brand, "#000000", c.mix)
		if !strings.Contains(sheet, ColorPrimary.Name+c.state+": "+static) {
			t.Errorf("Theme(Set(ColorPrimary, %s)) must recompute the fallback %s%s = %s", brand, ColorPrimary.Name, c.state, static)
		}
	}
}

// The recomputed fallback is for a browser that keeps static values only: a modern one must never read it, or a
// fixed colour would beat the adaptive state that lightens on a dark theme.
func TestThemeStateFallbackIsForOldBrowsersOnly(t *testing.T) {
	sheet := Theme(SetTheme(ColorSurface, "#e0f2fe", "#0c4a6e"), Set(MixPress, "60%")).String()
	guard := strings.LastIndex(sheet, "@supports not ("+ModernColorSupport+")")
	if guard < 0 {
		t.Fatalf("Theme must gate the recomputed state fallback behind @supports not:\n%s", sheet)
	}
	block := sheet[guard:]
	for _, want := range []string{
		ColorSurface.Name + "-hovered: " + staticMix("#e0f2fe", "#000000", 0.15),
		ColorSurface.Name + "-pressed: " + staticMix("#e0f2fe", "#000000", 0.60),
		ColorPrimary.Name + "-pressed: " + staticMix(ColorPrimary.Dark, "#000000", 0.60),
	} {
		if !strings.Contains(block, want) {
			t.Errorf("fallback block lacks %q\n%s", want, block)
		}
	}
	if strings.Contains(block, ColorPrimary.Name+"-hovered:") {
		t.Error("a state whose base and intensity the Theme leaves alone must keep the catalog fallback")
	}
}

// A base that is not a #hex cannot be mixed in Go: no fallback is invented for it.
func TestThemeStateFallbackSkipsNonHexBase(t *testing.T) {
	sheet := Theme(Set(ColorPrimary, "var(--brand)")).String()
	if strings.Contains(sheet, "@supports not") {
		t.Errorf("no fallback can be computed from var(--brand):\n%s", sheet)
	}
}
