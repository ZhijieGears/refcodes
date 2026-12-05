package main

import (
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/refcodes"
	"github.com/ZhijieGears/refcodes/data"
)

func main() { build.Main(refcodes.Manifest, data.Recipes()) }
