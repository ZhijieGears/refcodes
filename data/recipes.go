package data

import "github.com/ZhijieGears/gearkit/go/datapack/build"

var Recipes = map[string]build.Recipe{
	"iso639-2":          iso6392,
	"iso639-3":          iso6393,
	"dbip-country-lite": dbipCountry,
}
