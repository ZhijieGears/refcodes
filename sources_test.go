package refcodes

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/refcodes/gen"
	"github.com/ZhijieGears/refcodes/internal/casejson"
	"github.com/ZhijieGears/refcodes/ops"
)

// TestIPAgainstDBIPMMDB compares the released dbip-country-lite package with DB-IP's own MMDB of the same month on
// 1000 random addresses, read with oschwald/maxminddb-golang v2.9.1 (tests/sources/dbip-mmdb, written by
// bench/vectors; launchpad docs/platform/gears.md section 2.4); ZZ, unassigned or reserved space, is
// where the MMDB has no record.
func TestIPAgainstDBIPMMDB(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("tests", "sources", "dbip-mmdb", "country.json"))
	var f struct {
		Vectors []struct {
			Value   string `json:"value"`
			Country string `json:"country"`
		} `json:"vectors"`
	}
	if err == nil {
		err = casejson.Decode(b, &f)
	}
	if err != nil || len(f.Vectors) == 0 {
		t.Fatalf("vectors: %v", err)
	}
	p, err := datapack.Open(dataDir(t), "dbip-country-lite.gpk")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = p.Close() }()
	day := datapack.Day(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	for _, v := range f.Vectors {
		r := ops.Lookup(p, "ip", day, v.Value)
		got := ""
		if r.Status == gen.LookupResultStatusValid {
			got = r.Entry.Value.Fields["country"]
		}
		if got == "ZZ" {
			got = ""
		}
		if got != v.Country {
			t.Errorf("%s: package %q (%s), MMDB %q", v.Value, got, r.Status, v.Country)
		}
	}
}
