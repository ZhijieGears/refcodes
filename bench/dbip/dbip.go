// Package dbip holds what the IP geolocation parts compare on: the dbip-country-lite package gear.yaml lists, DB-IP's
// MMDB of the same month and the vectors in tests/sources/dbip-mmdb.
package dbip

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/refcodes"
	"github.com/ZhijieGears/refcodes/bench/synthetic"
)

// MMDBFile is DB-IP's IP to Country Lite of 2026-12 in MaxMind DB format
// (https://download.db-ip.com/free/dbip-country-lite-2026-12.mmdb.gz, CC BY 4.0, retrieved 2026-12-04), the same
// month as the CSV the package is built from; it holds no record for unassigned and reserved space, which the CSV
// marks ZZ.
const MMDBFile = "dbip-country-lite-2026-12.mmdb.gz"

const Table = "dbip-country-lite"

func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "gear.yaml")); err == nil {
			return dir, nil
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", errors.New("gear.yaml not found above the working directory")
		}
		dir = up
	}
}

// GPK is the path of the package gear.yaml lists, installed from the user cache or its release.
var GPK = sync.OnceValues(func() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "gears", "bench", "refcodes", "installed")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	if err := datapack.Install(dir, refcodes.Manifest); err != nil {
		return "", err
	}
	return filepath.Join(dir, Table+".gpk"), nil
})

// MMDB is the path of the MMDB, unpacked from bench/testdata.
var MMDB = sync.OnceValues(func() (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	gz, err := os.ReadFile(filepath.Join(root, "bench", "testdata", MMDBFile))
	if err != nil {
		return "", err
	}
	z, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return "", err
	}
	b, err := io.ReadAll(z)
	if err != nil {
		return "", err
	}
	return synthetic.Cached("dbip-country-lite.mmdb", b)
})

type Vectors struct {
	Note    string   `json:"note"`
	Vectors []Vector `json:"vectors"`
}

type Vector struct {
	Value   string `json:"value"`
	Country string `json:"country"`
}

// VectorsFile is where bench/vectors writes the MMDB's answers, under the Gear's root.
var VectorsFile = filepath.Join("tests", "sources", "dbip-mmdb", "country.json")

// Cases are the vectors: an address and the country the MMDB gives it ("" for none).
func Cases() []map[string]any {
	root, err := Root()
	if err != nil {
		panic(err)
	}
	b, err := os.ReadFile(filepath.Join(root, VectorsFile))
	if err != nil {
		panic(err)
	}
	var v Vectors
	if err := json.Unmarshal(b, &v); err != nil {
		panic(err)
	}
	out := make([]map[string]any, len(v.Vectors))
	for i, x := range v.Vectors {
		out[i] = map[string]any{"value": x.Value, "want": x.Country}
	}
	return out
}

func Addr(c map[string]any) string {
	s, _ := c["value"].(string)
	return s
}

// Country reads the package as the Gear's lookupCodes does for a snapshot (contract/openapi.yaml): the range holding
// the address; ZZ, unassigned or reserved space, is no country.
func Country(p interface {
	Find(index, key string, buf []int) []int
	Value(row int, col string) string
}, addr string) string {
	var buf [8]int
	for _, r := range p.Find("ip", addr, buf[:0]) {
		if c := p.Value(r, "country"); c != "ZZ" {
			return c
		}
		return ""
	}
	return ""
}
