package main

import (
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/refcodes"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "refcodes", Version: version, Manifest: refcodes.Manifest, Open: refcodes.Open,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
