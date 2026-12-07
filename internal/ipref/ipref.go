// Package ipref is the differential check of the dbip-country-lite package against DB-IP's own MMDB of the same
// month (launchpad docs/platform/gears.md section 2.4): the 1000 addresses asked (half IPv4, half IPv6 in 2000::/3),
// and the file under the repository root that bench/vectors writes the reference's answers to and the Gear's test
// compares entry by entry. An entry's Differs says why the package answers otherwise, Skip why it is not compared;
// both are written by hand and kept when bench/vectors rewrites the file.
package ipref

import (
	"math/rand/v2"
	"net/netip"
	"path/filepath"
)

var Path = filepath.Join("tests", "sources", "dbip-mmdb", "country.json")

type File struct {
	Reference string  `json:"reference"`
	Note      string  `json:"note"`
	Entries   []Entry `json:"entries"`
}

type Entry struct {
	Value   string `json:"value"`
	Country string `json:"country"`
	Differs string `json:"differs,omitempty"`
	Skip    string `json:"skip,omitempty"`
}

func Addresses() []netip.Addr {
	rng := rand.New(rand.NewPCG(5, 6)) //nolint:gosec // a fixed sample of addresses, the same on every run; nothing secret
	out := make([]netip.Addr, 1000)
	for i := range out {
		if i%2 == 0 {
			var b [4]byte
			for j := range b {
				b[j] = byte(rng.UintN(256)) //nolint:gosec // UintN(256) is below 256
			}
			out[i] = netip.AddrFrom4(b)
			continue
		}
		var b [16]byte
		b[0] = 0x20 | byte(rng.UintN(2)) //nolint:gosec // UintN(2) is 0 or 1
		for j := 1; j < 6; j++ {
			b[j] = byte(rng.UintN(256)) //nolint:gosec // UintN(256) is below 256
		}
		out[i] = netip.AddrFrom16(b)
	}
	return out
}
