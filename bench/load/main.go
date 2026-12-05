// Command load measures the Gear's load units for gearbench -load (devkit go/v0.10.3): the released packages of
// gear.yaml, installed from the user cache; the tables a project provides are not installed, their size is the
// project's (launchpad docs/platform/gears.md section 3.3).
package main

import (
	"fmt"
	"os"
	"path/filepath"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/refcodes"
)

func main() {
	dir, err := installed()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bench.Load(func(lazy bool) (bench.Units, error) {
		c := gearkit.LoadModes()["eager"]
		if lazy {
			c = gearkit.LoadModes()["lazy"]
		}
		_, units, err := refcodes.New(dir, c)
		return units, err
	})
}

func installed() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "gears", "load", "refcodes")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, datapack.Install(dir, refcodes.Manifest)
}
