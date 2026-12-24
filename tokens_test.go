package css

import (
	"os/exec"
	"strings"
	"testing"
)

var composedTokens = []Token{ColorSurfaceSunken, ColorSelection, ColorOnSelection}

// A composed token's fallback is read as an ARGUMENT inside another
// color-mix()/light-dark() call (see catalog.go's own construction, and
// another composed token) or, via declare(), as a declaration's own top-level
// :root value — either way it must contain NO var() anywhere.
//
// This inverts what this test checked before EnhancedVar/NestedEnhanced
// existed (composed tokens used to read other tokens live, via
// "var(--color-surface)"). The reason is a CSS Custom Properties rule that
// is easy to miss: ANY var() anywhere in a declaration's value — even one
// that would itself always resolve to something valid — defers validity
// checking for the WHOLE declaration to computed-value time. A browser that
// can't parse the outer color-mix()/light-dark() then falls to the
// property's initial value instead of an earlier sibling declaration,
// exactly the bug the double-declaration Safari-legacy fallback exists to
// avoid (see the git history around the iPhone-7-all-blue
// investigation). Confirmed empirically, not just by spec reading: a
// minimal repro with the unsupported function's arguments as var()
// references reproduces the failure; the same repro with plain literals
// does not.
//
// The real cost: an app's Theme(Set(...))/SetTheme() does not reach these
// three tokens' Dark — only republishing this package's catalog defaults
// does. Accepted, since dark/light switching for THESE composed derivations
// only matters on browsers new enough to have color-mix() in the first
// place.
func TestComposedTokensContainNoVar(t *testing.T) {
	for _, tok := range composedTokens {
		if strings.Contains(tok.GetFallback(), "var(") {
			t.Errorf("%s must contain no var() anywhere — it is read as an argument inside an outer color-mix()/light-dark() call, and any var() there defers the WHOLE declaration to computed-value time, breaking the legacy-Safari fallback: %s", tok.Name, tok.GetFallback())
		}
	}
}

// Composed tokens reference variables that must exist in the same :root.
func TestComposedTokensAreDeclared(t *testing.T) {
	emitted := RootCSS().String()
	for _, tok := range composedTokens {
		if !strings.Contains(emitted, tok.Name+":") {
			t.Errorf("%s is not declared in RootCSS(); its inner var() has no guaranteed referent", tok.Name)
		}
	}
}

// An interaction state must not freeze the theme direction: the mixer is light-dark(black, white), never a bare black
// or white.
func TestInteractionDerivationIsThemeAware(t *testing.T) {
	for _, tok := range stateTokens() {
		if !strings.Contains(tok.GetFallback(), "light-dark(black, white)") {
			t.Errorf("%s freezes the theme direction: %s", tok.Name, tok.GetFallback())
		}
	}
}

// A state's adaptive value reads var() (that is how a Theme reaches it), so it may only ever be declared inside
// ModernColorSupport: outside it, a browser without color-mix() would take the var() at parse time and fall to the
// initial value instead of keeping the static one. The plain :root block holds only static values.
func TestInteractionStatesAdaptOnlyInsideTheGuard(t *testing.T) {
	sheet := RootCSS().String()
	guard := strings.Index(sheet, "@supports "+ModernColorSupport)
	if guard < 0 {
		t.Fatal("RootCSS has no ModernColorSupport block")
	}
	for _, tok := range stateTokens() {
		static := tok.Name + ": " + tok.LightValue() + ";"
		adaptive := tok.Name + ": " + tok.GetFallback() + ";"
		if i := strings.Index(sheet, static); i < 0 || i > guard {
			t.Errorf("%s must be declared static before the guard: %q", tok.Name, static)
		}
		if i := strings.Index(sheet, adaptive); i < guard {
			t.Errorf("%s must be declared adaptive only inside the guard: %q", tok.Name, adaptive)
		}
	}
}

// The package is build-time only: it imports the marker webtyp.com/buildassets, so sitec refuses a page or edge module
// that reaches it.
func TestPackageIsBuildAssetsCode(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", "{{join .Imports \" \"}}", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v: %s", err, out)
	}
	if !strings.Contains(" "+strings.TrimSpace(string(out))+" ", " webtyp.com/buildassets ") {
		t.Fatalf("css must import webtyp.com/buildassets (doc.go); imports: %s", out)
	}
}
