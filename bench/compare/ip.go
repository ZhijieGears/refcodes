package compare

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"math/rand/v2"
	"net/netip"
	"os"
	"path/filepath"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
	"github.com/oschwald/maxminddb-golang/v2"

	"github.com/ZhijieGears/refcodes"
	"github.com/ZhijieGears/refcodes/data"
)

// The MMDB file is DB-IP's IP to Country Lite of 2026-12 in MaxMind DB format
// (https://download.db-ip.com/free/dbip-country-lite-2026-12.mmdb.gz, CC BY
// 4.0, retrieved 2026-12-04), the same month as the CSV in the archive;
// it holds no record for unassigned and reserved space, which the CSV marks ZZ.
const mmdbFile = "dbip-country-lite-2026-12.mmdb.gz"

var ipDay = datapack.Day(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))

var ipCountry = Suite{
	Probes: ipProbes,
	Candidates: []Candidate{
		{Name: Own, Footprint: "ip-gpk", Write: writeIPGPK, Load: loadIPGPK},
		{Name: ReadIn, Footprint: "ip-gpk-read", Write: writeIPGPK, Load: func(path string) (Table, error) {
			p, err := readIn(path)
			if err != nil {
				return nil, err
			}
			return ipGPK{p}, nil
		}},
		{Name: "MMDB（oschwald/maxminddb-golang）读 DB-IP 的 MMDB", Footprint: "ip-mmdb", Write: writeMMDB, Load: loadMMDB},
	},
}

func repoDir() (string, error) {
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

func writeIPGPK(dir string) (string, error) {
	repo, err := repoDir()
	if err != nil {
		return "", err
	}
	src := filepath.Join(repo, "data", "dbip-country-lite", "sources")
	if err := build.Run(refcodes.Manifest, data.Recipes(), []string{"build", "dbip-country-lite", src, dir}, io.Discard); err != nil {
		return "", err
	}
	return filepath.Join(dir, "dbip-country-lite.gpk"), nil
}

type ipGPK struct{ p *datapack.Pack }

func loadIPGPK(path string) (Table, error) {
	p, err := datapack.Open(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil, err
	}
	return ipGPK{p}, nil
}

func (t ipGPK) Close() error { return t.p.Close() }

func (t ipGPK) Answer(pr Probe) string {
	var buf [8]int
	for _, r := range t.p.Find("ip", pr.Key, buf[:0]) {
		if from, to := t.p.Period(r); from <= pr.Day && pr.Day < to {
			if c := t.p.Value(r, "country"); c != "ZZ" {
				return c
			}
			return ""
		}
	}
	return ""
}

func writeMMDB(dir string) (string, error) {
	repo, err := repoDir()
	if err != nil {
		return "", err
	}
	gz, err := os.ReadFile(filepath.Join(repo, "bench", "testdata", mmdbFile))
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
	path := filepath.Join(dir, "dbip-country-lite.mmdb")
	return path, os.WriteFile(path, b, 0o600)
}

type mmdb struct{ r *maxminddb.Reader }

func loadMMDB(path string) (Table, error) {
	r, err := maxminddb.Open(path)
	if err != nil {
		return nil, err
	}
	return mmdb{r}, nil
}

func (t mmdb) Close() error { return t.r.Close() }

func (t mmdb) Answer(pr Probe) string {
	a, err := netip.ParseAddr(pr.Key)
	if err != nil {
		return ""
	}
	var rec struct {
		Country struct {
			ISOCode string `maxminddb:"iso_code"`
		} `maxminddb:"country"`
	}
	if err := t.r.Lookup(a).Decode(&rec); err != nil {
		return "error: " + err.Error()
	}
	return rec.Country.ISOCode
}

func ipProbes() []Probe {
	rng := rand.New(rand.NewPCG(5, 6))
	out := make([]Probe, 1000)
	for i := range out {
		var a netip.Addr
		if i%2 == 0 {
			var b [4]byte
			for j := range b {
				b[j] = byte(rng.UintN(256))
			}
			a = netip.AddrFrom4(b)
		} else {
			var b [16]byte
			b[0] = 0x20 | byte(rng.UintN(2))
			for j := 1; j < 6; j++ {
				b[j] = byte(rng.UintN(256))
			}
			a = netip.AddrFrom16(b)
		}
		out[i] = Probe{Index: "ip", Key: a.String(), Day: ipDay}
	}
	return out
}
