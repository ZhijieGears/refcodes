package data

import (
	"bytes"
	"compress/gzip"
	"encoding/csv"
	"fmt"
	"io"
	"net/netip"
	"os"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

// DB-IP publishes the IP to Country Lite database monthly as
// dbip-country-lite-YYYY-MM.csv.gz under CC BY 4.0, with attribution to
// DB-IP.com required (https://db-ip.com/db/download/ip-to-country-lite: "Our
// IP to Country Lite database is updated monthly", hence Updates P1M; the page
// gives no date the content holds until, so no Covers).
// Columns, no header: first address, last address, ISO 3166-1 alpha-2 code
// (ZZ for unassigned and reserved space); the ranges of one file do not overlap.
var dbipCountry = build.Recipe{
	License:     "CC-BY-4.0",
	Attribution: "IP Geolocation by DB-IP (https://db-ip.com), IP to Country Lite, licensed under CC BY 4.0 (https://creativecommons.org/licenses/by/4.0/)",
	Snapshot:    true,
	Updates:     "P1M",
	Sources: func(today time.Time) map[string]string {
		f := "dbip-country-lite-" + today.Format("2006-01") + ".csv.gz"
		return map[string]string{f: "https://download.db-ip.com/free/" + f}
	},
	Build: buildDBIPCountry,
}

func buildDBIPCountry(sources *os.Root, recorded []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	if len(recorded) != 1 {
		return datapack.Meta{}, nil, fmt.Errorf("dbip-country-lite is built from one monthly file, the archive records %d", len(recorded))
	}
	file := recorded[0].File
	b, err := sources.ReadFile(file)
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return datapack.Meta{}, nil, fmt.Errorf("%s: %w", file, err)
	}
	r := csv.NewReader(z)
	r.FieldsPerRecord = 3
	var rows []datapack.Row
	for {
		f, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return datapack.Meta{}, nil, fmt.Errorf("%s: %w", file, err)
		}
		for _, a := range f[:2] {
			if _, err := netip.ParseAddr(a); err != nil {
				return datapack.Meta{}, nil, fmt.Errorf("%s: %w", file, err)
			}
		}
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{"start": f[0], "end": f[1], "country": f[2]}})
	}
	meta := datapack.Meta{
		Columns: []string{"start", "end", "country"},
		Ranges:  map[string]datapack.Range{"ip": {Encoding: "ip", Start: "start", End: "end"}},
	}
	return meta, rows, nil
}
