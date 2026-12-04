package data

import (
	"bytes"
	"compress/gzip"
	"encoding/csv"
	"fmt"
	"io"
	"net/netip"
	"os"
	"regexp"
	"slices"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

// DB-IP publishes the IP to Country Lite database monthly as
// dbip-country-lite-YYYY-MM.csv.gz under CC BY 4.0, with attribution to
// DB-IP.com required (https://db-ip.com/db/download/ip-to-country-lite).
// Columns, no header: first address, last address, ISO 3166-1 alpha-2 code
// (ZZ for unassigned and reserved space). On 2026-12-04 the server held the
// files of 2026-10, 2026-11 and 2026-12 and answered 404 for older months.
var dbipCountry = build.Recipe{
	License:     "CC-BY-4.0",
	Attribution: "IP Geolocation by DB-IP (https://db-ip.com), IP to Country Lite, licensed under CC BY 4.0 (https://creativecommons.org/licenses/by/4.0/)",
	Sources: func(today time.Time) map[string]string {
		out := map[string]string{}
		for back := range 3 {
			f := "dbip-country-lite-" + today.AddDate(0, -back, 1-today.Day()).Format("2006-01") + ".csv.gz"
			out[f] = "https://download.db-ip.com/free/" + f
		}
		return out
	},
	Build: buildDBIPCountry,
}

var dbipMonth = regexp.MustCompile(`^dbip-country-lite-(\d{4}-\d{2})\.csv\.gz$`)

type dbipRange struct{ start, end, country string }

func buildDBIPCountry(sources *os.Root, recorded []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	opened := map[dbipRange]int64{}
	var rows []datapack.Row
	closeRow := func(r dbipRange, from, to int64) {
		rows = append(rows, datapack.Row{From: from, To: to, Values: map[string]string{"start": r.start, "end": r.end, "country": r.country}})
	}
	for _, s := range recorded {
		m := dbipMonth.FindStringSubmatch(s.File)
		if m == nil {
			return datapack.Meta{}, nil, fmt.Errorf("%s is not a monthly DB-IP file", s.File)
		}
		t, err := time.Parse("2006-01", m[1])
		if err != nil {
			return datapack.Meta{}, nil, err
		}
		day := datapack.Day(t)
		month, err := readDBIP(sources, s.File)
		if err != nil {
			return datapack.Meta{}, nil, err
		}
		for r, from := range opened {
			if !month[r] {
				closeRow(r, from, day)
				delete(opened, r)
			}
		}
		for r := range month {
			if _, ok := opened[r]; !ok {
				opened[r] = day
			}
		}
	}
	for r, from := range opened {
		closeRow(r, from, datapack.OpenTo)
	}
	slices.SortFunc(rows, func(a, b datapack.Row) int {
		if c := netip.MustParseAddr(a.Values["start"]).Compare(netip.MustParseAddr(b.Values["start"])); c != 0 {
			return c
		}
		return int(a.From - b.From)
	})
	meta := datapack.Meta{
		Columns: []string{"start", "end", "country"},
		Ranges:  map[string]datapack.Range{"ip": {Encoding: "ip", Start: "start", End: "end"}},
	}
	return meta, rows, nil
}

func readDBIP(sources *os.Root, file string) (map[dbipRange]bool, error) {
	b, err := sources.ReadFile(file)
	if err != nil {
		return nil, err
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	r := csv.NewReader(z)
	r.FieldsPerRecord = 3
	out := map[dbipRange]bool{}
	for {
		f, err := r.Read()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		for _, a := range f[:2] {
			if _, err := netip.ParseAddr(a); err != nil {
				return nil, fmt.Errorf("%s: %w", file, err)
			}
		}
		out[dbipRange{f[0], f[1], f[2]}] = true
	}
}
