package css

import (
	clr "webtyp.com/color"
	"webtyp.com/font"

	. "webtyp.com/fmt"
)

// FontStack returns a CSS font family stack starting with the given font family.
func FontStack(family font.Family) string {
	return `"` + string(family) + `", system-ui, -apple-system, sans-serif`
}

func RootCSS() *Stylesheet {
	items := append([]item{brandRoot()}, defaultRoots()...)
	items = append(items, toneRules()...)
	return NewStylesheet(items...)
}

// RenderCSS is the base reset, emitted in the `tokens` layer — the lowest of
// the four the widget style DSL declares. Unlayered, `svg { display: block }`
// would beat `@layer widgets { .part { display: none } }` regardless of
// specificity, so any component hiding an icon by state could not.
//
// The responsive touch/mobile control-height override sits unlayered after
// @layer tokens so it outranks RootCSS()'s desktop :root defaults on phones
// and coarse-pointer devices.
func RenderCSS() *Stylesheet {
	return NewStylesheet(
		layer("tokens", resetRules()...),
		media(Mobile.Query()+", (pointer: coarse)",
			root(
				decl{ControlHeight.Name, "3rem"},
				decl{ControlHeightCompact.Name, "2.75rem"},
			),
		),
	)
}

// Override is the customized override of a single Token's value.
type Override struct {
	token Token
	value string

	// light and dark, when non-empty, additionally override the token's
	// LightVarName()/DarkVarName() split properties — see Token.EnhancedVar.
	// Only SetTheme populates these; a plain Set() on a theme token still
	// fills them (forcing one value for both halves, consistent with
	// forcing token.Name to a single value), but Set() on a static token
	// leaves them empty since there is no split to override.
	light, dark string

	// gradient, when non-empty, overrides the token's ImageVarName()
	// companion property instead of the token itself — see SetGradient.
	// Mutually independent from value/light/dark: a SetGradient-only
	// Override carries no value, so Theme leaves the token's own solid
	// declaration untouched.
	gradient string

	// gradientStops holds just the two colour stops ("var(--from), var(--to)")
	// so Theme can also publish ImageStopsVarName() — the hook a single surface
	// uses to repaint this gradient at its own angle (widget/style's
	// GradientAngle). Set only by SetGradient, alongside gradient.
	gradientStops string

	// scheme, when non-empty, is the color-scheme the page uses while no
	// data-theme attribute says otherwise — see DefaultLight. Carries no
	// token: it is the one Override that is not about a single token.
	scheme string
}

// Set builds an Override for a designated Token with the specified custom value.
func Set(t Token, value string) Override {
	o := Override{token: t, value: value}
	if t.Light != "" {
		o.light, o.dark = value, value
	}
	return o
}

// SetTheme builds an Override for a theme-aware Token with a custom light/dark pair.
func SetTheme(t Token, light, dark string) Override {
	return Override{token: t, value: "light-dark(" + light + ", " + dark + ")", light: light, dark: dark}
}

// SetGradient layers a linear-gradient between from and to on top of t's own
// solid background — widget/style always emits t's background-image as
// var(t.ImageVarName(), none), so this is what makes that property resolve
// to something other than "none". t's own solid value (its Set/SetTheme
// override, or its catalog default if neither was called) still applies as
// the background-color underneath, and still drives Hover/Focus/Press —
// color-mix() has no gradient analogue, so interaction states stay solid;
// only the resting background gets the gradient. angle is a raw CSS
// <linear-gradient> direction, e.g. "135deg" or "to right".
//
// from/to are referenced through Var(), not NestedEnhanced(): unlike
// Hover/Focus/Press's color-mix() (whose *Static counterpart exists
// precisely because legacy browsers can't parse it), linear-gradient() is
// universally supported, so there is no parse-time-deferral hazard to dodge
// — and Var() is what lets a from/to token's OWN Set() override in the same
// Theme() call resolve live from the cascade instead of this gradient
// baking in that token's catalog default from Go, stale the moment the app
// overrides it.
func SetGradient(t Token, angle string, from, to Token) Override {
	stops := from.Var() + ", " + to.Var()
	return Override{
		token:         t,
		gradient:      "linear-gradient(" + angle + ", " + stops + ")",
		gradientStops: stops,
	}
}

// ClearGradient turns off token t's default gradient, restoring a flat
// solid fill — the opposite of SetGradient. Use it when an app overrides
// t's own color (Theme(Set(t, ...))) and wants that override to render flat
// instead of inheriting t's catalog default gradient (see ColorPrimary /
// ColorPrimaryGradient in brandRoot()).
//
// It clears only ImageVarName() (what widget/style actually paints).
// ImageStopsVarName() is left as-is: nothing reads the stops companion
// without also reading the image var first, so there is nothing to
// desynchronize.
func ClearGradient(t Token) Override {
	return Override{token: t, gradient: "none"}
}

// DefaultLight makes the app light unless a theme toggle has written
// data-theme on <html>. Without it every page follows the OS (the reset's
// `color-scheme: light dark`).
//
// It lives in the stylesheet, not in WASM, because a page served before login
// carries HTML+CSS only: a scheme set from Go code never reaches it, and the
// login would come out dark on a dark OS while the app behind it is light.
// The rule is scoped to :root:not([data-theme]) so an explicit choice — the
// reset's [data-theme="dark"] — still wins, whatever its cascade layer.
func DefaultLight() Override {
	return Override{scheme: "light"}
}

// Theme returns the entire RootCSS() catalog with custom overrides appended.
func Theme(overrides ...Override) *Stylesheet {
	catalog := RootCSS() // default catalog
	if len(overrides) == 0 {
		return catalog
	}
	var decls []decl
	scheme := ""
	for _, o := range overrides {
		if o.scheme != "" {
			scheme = o.scheme
			continue
		}
		if o.value != "" {
			decls = append(decls, decl{o.token.Name, o.value})
		}
		if o.light != "" {
			decls = append(decls, decl{o.token.LightVarName(), o.light})
			decls = append(decls, decl{o.token.DarkVarName(), o.dark})
		}
		if o.gradient != "" {
			decls = append(decls, decl{o.token.ImageVarName(), o.gradient})
		}
		if o.gradientStops != "" {
			decls = append(decls, decl{o.token.ImageStopsVarName(), o.gradientStops})
		}
	}
	decls = append(decls, derivedFrom(overrides)...)
	if len(decls) > 0 {
		catalog = withRootTail(catalog, root(decls...))
	}
	if scheme != "" {
		catalog = withRootTail(catalog, rule(selector(":root:not([data-theme])"), decl{"color-scheme", scheme}))
	}
	return catalog
}

// derivedFades are the catalog tokens computed from another colour (ColorSelection is ColorPrimary faded 85%): the
// catalog bakes them from its default colours, so a Theme that sets the source colour must recompute them too.
var derivedFades = []struct {
	from, to Token
	pct      float64
}{
	{ColorPrimary, ColorSelection, 0.85},
	{ColorAccent, ColorAccentWash, 0.85},
	{ColorAccent, ColorAccentHover, 0.30},
}

// derivedFrom recomputes every derived token whose source colour the overrides set as a #hex, unless the overrides
// set that derived token themselves. Without it a brand colour changes the buttons but leaves the selection tint and
// the accent washes in the catalog's default hue.
func derivedFrom(overrides []Override) []decl {
	var out []decl
	for _, d := range derivedFades {
		src := ""
		explicit := false
		for _, o := range overrides {
			if o.token.Name == d.from.Name && len(o.value) > 0 && o.value[0] == '#' {
				src = o.value
			}
			if o.token.Name == d.to.Name {
				explicit = true
			}
		}
		if src != "" && !explicit {
			out = append(out, decl{d.to.Name, staticMix(src, "transparent", d.pct)})
		}
	}
	return out
}

func withRootTail(s *Stylesheet, it item) *Stylesheet {
	s.items = append(s.items, it)
	return s
}

// Hover, Focus and Press return the standard interaction-state derivation for
// any base token: the base mixed toward the theme's contrasting extreme.
// The mixer is light-dark(black, white) so a hover darkens on a light theme
// and lightens on a dark one. The intensity is a token, so an app can retune
// it with Theme(Set(MixHover, "22%")) without republishing this package.
func Hover(t Token) string { return mixToward(t, MixHover) }
func Focus(t Token) string { return mixToward(t, MixFocus) }
func Press(t Token) string { return mixToward(t, MixPress) }

func mixToward(t, amount Token) string {
	return "color-mix(in oklab, " + t.NestedEnhanced() + ", light-dark(black, white) " + amount.NestedEnhanced() + ")"
}

// HoverStatic, FocusStatic and PressStatic are the browser-safe counterparts
// of Hover/Focus/Press: t's LightValue mixed toward black by the same
// intensity, computed once in Go instead of once per paint in the browser.
// Callers emit this as the first of a double declaration — see
// webtyp/widget/style — so a browser without color-mix() support (Safari <
// 16.2) keeps it, permanently in the light theme, instead of an invalid
// declaration.
func HoverStatic(t Token) string { return staticMixToward(t, MixHover) }
func FocusStatic(t Token) string { return staticMixToward(t, MixFocus) }
func PressStatic(t Token) string { return staticMixToward(t, MixPress) }

func staticMixToward(t, amount Token) string {
	return staticMix(t.LightValue(), "#000000", parsePercent(amount.LightValue()))
}

// FadeStatic is the static counterpart of the color-mix(in <space>, TOKEN
// P%, transparent) pattern used for a token faded toward transparency (e.g.
// ColorSelection, or a veil/backdrop wash): t's LightValue faded toward
// transparent by transparentPct (0.0-1.0 — the weight transparent gets).
func FadeStatic(t Token, transparentPct float64) string {
	return staticMix(t.LightValue(), "transparent", transparentPct)
}

// staticMix is the shared computation every *Static derivation reduces to.
func staticMix(aHex, bHex string, pct float64) string {
	return string(clr.Mix(clr.Color(aHex), clr.Color(bHex), pct))
}

// parsePercent parses a token's plain percentage literal (e.g. "15%", the
// only shape MixHover/MixFocus/MixPress ever hold — static Dark-only tokens,
// never light-dark pairs) into a 0.0-1.0 weight. Malformed input — which
// cannot happen for the catalog's own tokens — yields 0 (no shift).
func parsePercent(s string) float64 {
	n := len(s)
	if n < 2 || s[n-1] != '%' {
		return 0
	}
	v, err := Convert(s[:n-1]).Float64()
	if err != nil {
		return 0
	}
	return v / 100.0
}
