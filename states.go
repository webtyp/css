package css

// interactiveBases are the colours a widget's hover, focus and press derive from — the family colours of
// widgetstyle's familyBase. Each gets one :root property per state (see stateTokens).
var interactiveBases = []Token{ColorBackground, ColorSurface, ColorPrimary, ColorAccent, ColorSuccess, ColorDanger, ColorWarning}

// stateKind is one interaction state: the suffix of its :root property and the intensity token it mixes by.
type stateKind struct {
	suffix string
	mix    Token
}

var (
	stateHovered = stateKind{"-hovered", MixHover}
	stateFocused = stateKind{"-focused", MixFocus}
	statePressed = stateKind{"-pressed", MixPress}
	stateKinds   = []stateKind{stateHovered, stateFocused, statePressed}
)

// stateToken is base in state k: base mixed toward the theme's contrasting extreme by k's intensity. The mixer is
// light-dark(black, white), so a hover darkens on a light theme and lightens on a dark one.
//
// Its adaptive value reads base and the intensity live, through var(): it is only ever declared inside
// ModernColorSupport (enhancedDecls), where every function in it is understood, so var() cannot defer it to an
// invalid computed value. That is what lets a Theme reach it. A browser outside the guard keeps the static value,
// base's LightValue mixed toward black — and Theme recomputes that one too (derivedStates).
func stateToken(base Token, k stateKind) Token {
	return Token{
		Name:        base.Name + k.suffix,
		Dark:        "color-mix(in oklab, var(" + base.Name + "), light-dark(black, white) var(" + k.mix.Name + "))",
		LightStatic: staticState(base.LightValue(), k.mix.LightValue()),
	}
}

func staticState(baseHex, mixPercent string) string {
	return staticMix(baseHex, "#000000", parsePercent(mixPercent))
}

// stateTokens are every base's three state properties, declared in :root next to the theme colours.
func stateTokens() []Token {
	var out []Token
	for _, base := range interactiveBases {
		for _, k := range stateKinds {
			out = append(out, stateToken(base, k))
		}
	}
	return out
}

// derivedStates recomputes the static value of every state property whose base colour or intensity the overrides
// set. Theme emits it inside `@supports not ModernColorSupport`: only a browser that keeps the static value reads it,
// and a modern one keeps its adaptive value, which already follows the override through var().
//
// A base set to something that is not a #hex (a var(), a light-dark()) cannot be mixed in Go: its static value stays
// the catalog's.
func derivedStates(overrides []Override) []decl {
	var out []decl
	for _, base := range interactiveBases {
		baseHex := base.LightValue()
		baseSet := false
		for _, o := range overrides {
			if o.token.Name == base.Name && isHex(overrideLight(o)) {
				baseHex, baseSet = overrideLight(o), true
			}
		}
		for _, k := range stateKinds {
			mix := k.mix.LightValue()
			mixSet := false
			for _, o := range overrides {
				if o.token.Name == k.mix.Name && parsePercent(o.value) > 0 {
					mix, mixSet = o.value, true
				}
			}
			if baseSet || mixSet {
				out = append(out, decl{base.Name + k.suffix, staticState(baseHex, mix)})
			}
		}
	}
	return out
}

// overrideLight is the light-theme value an override gives its token: the light half of SetTheme, or Set's value.
func overrideLight(o Override) string {
	if o.light != "" {
		return o.light
	}
	return o.value
}

func isHex(v string) bool { return len(v) > 0 && v[0] == '#' }
