// Command load measures the Gear's load units for gearbench -load: the released packages of gear.yaml, installed
// from the user cache, and the tables a project provides, built from the samples in tests/data (the project's CSV
// for iso3166-1, excerpts of the registration authorities' files for iso639-2 and iso639-3). A provided table's
// size is the project's, so its reading is the cost of a unit, not of the project's table (launchpad
// docs/platform/gears.md section 3.3).
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/refcodes"
	"github.com/ZhijieGears/refcodes/data"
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
	if err := datapack.Install(dir, refcodes.Manifest); err != nil {
		return "", err
	}
	m, err := datapack.ParseManifest(refcodes.Manifest)
	if err != nil {
		return "", err
	}
	for _, p := range m.Provided {
		sample := filepath.Join("..", "tests", "data", p.Name)
		args := []string{"build", p.Name, sample, dir}
		if _, err := os.Stat(sample + ".csv"); err == nil {
			args = []string{"csv", p.Name, sample + ".csv", dir}
		}
		if err := build.Run(refcodes.Manifest, data.Recipes(), args, io.Discard); err != nil {
			return "", fmt.Errorf("the table %s the project provides, from the samples %s: %w", p.Name, sample, err)
		}
	}
	return dir, nil
}
