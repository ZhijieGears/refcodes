// Command vectors writes what DB-IP's own MMDB of 2026-12 (bench/testdata, read with oschwald/maxminddb-golang
// v2.9.1) says of 1000 random addresses, half IPv4 and half IPv6 in 2000::/3, as tests/sources/dbip-mmdb/country.json:
// the reference the Gear's package is compared with (launchpad docs/platform/gears.md section 2.4). Run from bench/:
// go run ./vectors
package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/netip"
	"os"
	"path/filepath"

	"github.com/oschwald/maxminddb-golang/v2"

	"github.com/ZhijieGears/refcodes/bench/dbip"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func addresses() []netip.Addr {
	rng := rand.New(rand.NewPCG(5, 6))
	out := make([]netip.Addr, 1000)
	for i := range out {
		if i%2 == 0 {
			var b [4]byte
			for j := range b {
				b[j] = byte(rng.UintN(256))
			}
			out[i] = netip.AddrFrom4(b)
			continue
		}
		var b [16]byte
		b[0] = 0x20 | byte(rng.UintN(2))
		for j := 1; j < 6; j++ {
			b[j] = byte(rng.UintN(256))
		}
		out[i] = netip.AddrFrom16(b)
	}
	return out
}

func run() error {
	path, err := dbip.MMDB()
	if err != nil {
		return err
	}
	r, err := maxminddb.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	v := dbip.Vectors{Note: "DB-IP IP to Country Lite 2026-12 in MaxMind DB format (https://download.db-ip.com/free/dbip-country-lite-2026-12.mmdb.gz, CC BY 4.0, IP Geolocation by DB-IP, https://db-ip.com), read with oschwald/maxminddb-golang v2.9.1; country is empty where the MMDB has no record (unassigned and reserved space, ZZ in the CSV). Written by bench/vectors."}
	for _, a := range addresses() {
		var rec struct {
			Country struct {
				ISOCode string `maxminddb:"iso_code"`
			} `maxminddb:"country"`
		}
		if err := r.Lookup(a).Decode(&rec); err != nil {
			return fmt.Errorf("%s: %w", a, err)
		}
		v.Vectors = append(v.Vectors, dbip.Vector{Value: a.String(), Country: rec.Country.ISOCode})
	}
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	root, err := dbip.Root()
	if err != nil {
		return err
	}
	out := filepath.Join(root, dbip.VectorsFile)
	if err := os.MkdirAll(filepath.Dir(out), 0o750); err != nil {
		return err
	}
	return os.WriteFile(out, append(b, '\n'), 0o600)
}
