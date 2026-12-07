// Command vectors writes what DB-IP's own MMDB of 2026-12 (bench/testdata, read with oschwald/maxminddb-golang
// v2.9.1) says of the addresses of internal/ipref as tests/sources/dbip-mmdb/country.json: the reference the Gear's
// package is compared with entry by entry (launchpad docs/platform/gears.md section 2.4). The differs and skip
// reasons of the file it replaces are kept by address. Run from bench/ after a new month or a new reader version:
// go run ./vectors
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/oschwald/maxminddb-golang/v2"

	"github.com/ZhijieGears/refcodes/bench/dbip"
	"github.com/ZhijieGears/refcodes/internal/ipref"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	root, err := dbip.Root()
	if err != nil {
		return err
	}
	out := filepath.Join(root, ipref.Path)
	kept := map[string]ipref.Entry{}
	switch b, err := os.ReadFile(out); {
	case err == nil:
		var old ipref.File
		if err := json.Unmarshal(b, &old); err != nil {
			return fmt.Errorf("%s: %w", out, err)
		}
		for _, e := range old.Entries {
			kept[e.Value] = e
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	path, err := dbip.MMDB()
	if err != nil {
		return err
	}
	r, err := maxminddb.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	f := ipref.File{
		Reference: "DB-IP IP to Country Lite 2026-12 in MaxMind DB format (https://download.db-ip.com/free/dbip-country-lite-2026-12.mmdb.gz, CC BY 4.0, IP Geolocation by DB-IP, https://db-ip.com), read with oschwald/maxminddb-golang v2.9.1",
		Note:      "country is empty where the MMDB has no record (unassigned and reserved space, ZZ in the CSV). Written by bench/vectors.",
	}
	for _, a := range ipref.Addresses() {
		var rec struct {
			Country struct {
				ISOCode string `maxminddb:"iso_code"`
			} `maxminddb:"country"`
		}
		if err := r.Lookup(a).Decode(&rec); err != nil {
			return fmt.Errorf("%s: %w", a, err)
		}
		e := ipref.Entry{Value: a.String(), Country: rec.Country.ISOCode}
		e.Differs, e.Skip = kept[e.Value].Differs, kept[e.Value].Skip
		f.Entries = append(f.Entries, e)
	}
	b, err := json.MarshalIndent(f, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o750); err != nil {
		return err
	}
	return os.WriteFile(out, append(b, '\n'), 0o600)
}
