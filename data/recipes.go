package data

import "github.com/ZhijieGears/gearkit/go/datapack/build"

// Recipes are the tables this Gear builds; a function, so that importing the package builds nothing (launchpad
// docs/platform/performance.md section 2).
func Recipes() map[string]build.Recipe {
	return map[string]build.Recipe{
		"iso639-2":          iso6392,
		"iso639-3":          iso6393,
		"dbip-country-lite": dbipCountry,
	}
}
