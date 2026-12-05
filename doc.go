// Package css builds stylesheets as Go values: the tokens, the reset, the brand and the DSL that widget/style composes.
//
// It is build-time code: it only runs while sitec builds the site and never ships. The blank import of
// webtyp.com/buildassets marks it so: sitec refuses a page or edge module that reaches it, naming the chain of imports
// (BUILD_DESTINATIONS D34).
package css

import _ "webtyp.com/buildassets"
