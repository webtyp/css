// Root-level test (justified): the package's tests live here; it uses only the exported API.
package css_test

import (
	"strings"
	"testing"

	"webtyp.com/css"
)

type box string

func (b box) String() string { return string(b) }

// A theme for one box declares everything there, so the page's :root theme is left untouched and the colours derived
// from a token are computed with the box's own colour.
func TestThemeWithin_DeclaresTheCatalogOnTheBoxOnly(t *testing.T) {
	out := css.ThemeWithin(box("preview"), css.DefaultLight()).String()
	if strings.Contains(out, ":root") {
		t.Error("a box theme must not write on :root")
	}
	for _, want := range []string{".preview {", css.ColorPrimary.Name + ":", css.ColorPrimary.ImageVarName() + ":", "color-scheme: light"} {
		if !strings.Contains(out, want) {
			t.Errorf("box theme lacks %q", want)
		}
	}
}
