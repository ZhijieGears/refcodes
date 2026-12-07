package refcodes

import (
	"fmt"
	"net/netip"
	"os"
	"testing"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/refcodes/gen"
	"github.com/ZhijieGears/refcodes/internal/casejson"
	"github.com/ZhijieGears/refcodes/internal/ipref"
	"github.com/ZhijieGears/refcodes/ops"
)

// TestIPAgainstDBIPMMDB compares the released dbip-country-lite package with DB-IP's own MMDB of the same month,
// entry by entry on the addresses of internal/ipref (tests/sources/dbip-mmdb, written by bench/vectors; launchpad
// docs/platform/gears.md section 2.4); ZZ, unassigned or reserved space, is where the MMDB has no record.
func TestIPAgainstDBIPMMDB(t *testing.T) {
	b, err := os.ReadFile(ipref.Path)
	var f ipref.File
	if err == nil {
		err = casejson.Decode(b, &f)
	}
	if err != nil {
		t.Fatalf("%s: %v", ipref.Path, err)
	}
	p, err := datapack.Open(dataDir(t), "dbip-country-lite.gpk")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = p.Close() }()
	day := datapack.Day(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	country := func(addr string) string {
		r := ops.Lookup(p, "ip", day, addr)
		if r.Status != gen.LookupResultStatusValid || r.Entry.Value.Fields["country"] == "ZZ" {
			return ""
		}
		return r.Entry.Value.Fields["country"]
	}
	for _, problem := range referenceProblems(f, ipref.Addresses(), country) {
		t.Errorf("%s: %s", ipref.Path, problem)
	}
}

// referenceProblems lists what keeps the reference file from being a check: an address asked but without an entry,
// an entry for an address not asked or for one asked already, a skip or a difference without its reason, and a
// difference listed where the package and the reference now agree (the file is stale).
func referenceProblems(f ipref.File, asked []netip.Addr, country func(string) string) []string {
	var out []string
	if f.Reference == "" {
		out = append(out, "no reference name and version")
	}
	want := map[string]bool{}
	for _, a := range asked {
		want[a.String()] = true
	}
	seen := map[string]bool{}
	for _, e := range f.Entries {
		switch {
		case !want[e.Value]:
			out = append(out, e.Value+" is not an address of internal/ipref")
			continue
		case seen[e.Value]:
			out = append(out, e.Value+" twice")
			continue
		}
		seen[e.Value] = true
		if e.Skip != "" {
			continue
		}
		got := country(e.Value)
		switch {
		case got == e.Country && e.Differs != "":
			out = append(out, fmt.Sprintf("%s: listed as differing (%s), but both say %q", e.Value, e.Differs, got))
		case got != e.Country && e.Differs == "":
			out = append(out, fmt.Sprintf("%s: package %q, reference %q, and no reason", e.Value, got, e.Country))
		}
	}
	for _, a := range asked {
		if !seen[a.String()] {
			out = append(out, a.String()+" has no entry")
		}
	}
	return out
}

// The check fails on each way the file can stop checking (broken on purpose here, as it would be by hand).
func TestReferenceProblemsCatchABrokenFile(t *testing.T) {
	a, b := netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("2001:db8::1")
	country := map[string]string{a.String(): "DE", b.String(): ""}
	ok := ipref.File{Reference: "r", Entries: []ipref.Entry{{Value: a.String(), Country: "DE"}, {Value: b.String(), Skip: "why"}}}
	if p := referenceProblems(ok, []netip.Addr{a, b}, func(s string) string { return country[s] }); len(p) != 0 {
		t.Fatalf("a sound file: %v", p)
	}
	for name, f := range map[string]ipref.File{
		"no reference":        {Entries: ok.Entries},
		"missing":             {Reference: "r", Entries: ok.Entries[:1]},
		"duplicate":           {Reference: "r", Entries: append([]ipref.Entry{ok.Entries[0]}, ok.Entries...)},
		"not asked":           {Reference: "r", Entries: append([]ipref.Entry{{Value: "198.51.100.1"}}, ok.Entries...)},
		"differs, no reason":  {Reference: "r", Entries: []ipref.Entry{{Value: a.String(), Country: "FR"}, ok.Entries[1]}},
		"stale differs":       {Reference: "r", Entries: []ipref.Entry{{Value: a.String(), Country: "DE", Differs: "why"}, ok.Entries[1]}},
		"skip without reason": {Reference: "r", Entries: []ipref.Entry{ok.Entries[0], {Value: b.String(), Country: "US"}}},
	} {
		if p := referenceProblems(f, []netip.Addr{a, b}, func(s string) string { return country[s] }); len(p) == 0 {
			t.Errorf("%s: no problem found", name)
		}
	}
}
