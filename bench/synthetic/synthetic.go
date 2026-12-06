// Package synthetic is the table the parts on the data package format compare on: 1,000,000 rows, the size of
// number ranges and tariff tables (launchpad docs/platform/gears.md section 3.3), two periods per entry, and the
// probes with the answers the table's construction gives them.
package synthetic

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

const (
	entities = 500_000
	Rows     = 2 * entities
	Index    = "code"
)

var days = [2]int64{datapack.Day(time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)), datapack.Day(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))}

// code is injective below 10^9: 7919 is prime and shares no factor with 10^9.
func code(i int) string { return fmt.Sprintf("%09d", i*7919%1_000_000_000) }

func name(i int) string { return fmt.Sprintf("entry %d of the synthetic table", i) }

// changes gives each entity the day its code changes: before it the entity has code(i+entities), from it on code(i).
func changes() []int64 {
	rng := rand.New(rand.NewPCG(1, 2))
	out := make([]int64, entities)
	for i := range out {
		out[i] = days[0] + rng.Int64N(days[1]-days[0])
	}
	return out
}

func Pack() ([]byte, error) {
	meta := datapack.Meta{
		Name: "synthetic", Version: "1", Columns: []string{"entity", Index, "name"},
		Keys: map[string][]string{Index: {Index}, "entity": {"entity"}},
	}
	rows := make([]datapack.Row, 0, Rows)
	for i, change := range changes() {
		rows = append(rows,
			datapack.Row{From: datapack.OpenFrom, To: change, Values: map[string]string{"entity": code(i), Index: code(i + entities), "name": name(i)}},
			datapack.Row{From: change, To: datapack.OpenTo, Values: map[string]string{"entity": code(i), Index: code(i), "name": name(i)}})
	}
	return datapack.Build(meta, rows)
}

// Cases are 1000 probes, a code and a day, each with the answer the construction gives: status, a tab and the
// entry's name (launchpad docs/platform/gears.md section 3.3: valid, withdrawn, not yet valid, unknown).
func Cases() []map[string]any {
	ch := changes()
	rng := rand.New(rand.NewPCG(3, 4))
	out := make([]map[string]any, 1000)
	for j := range out {
		r := rng.IntN(3 * entities)
		day := days[0] + rng.Int64N(days[1]-days[0]+1)
		var want string
		switch {
		case r < entities && day >= ch[r]:
			want = "valid\t" + name(r)
		case r < entities:
			want = "not_yet_valid\t" + name(r)
		case r < Rows && day < ch[r-entities]:
			want = "valid\t" + name(r-entities)
		case r < Rows:
			want = "withdrawn\t" + name(r-entities)
		default:
			want = "unknown"
		}
		out[j] = map[string]any{"key": code(r), "day": day, "want": want}
	}
	return out
}

type Probe struct {
	Key string
	Day int64
}

func ProbeOf(c map[string]any) Probe {
	key, _ := c["key"].(string)
	day, _ := c["day"].(int64)
	return Probe{key, day}
}

type Table interface {
	Find(index, key string, buf []int) []int
	Period(row int) (from, to int64)
	Value(row int, col string) string
}

// Answer reads a table the way the Gear's lookupCodes does (ops.Lookup): the period holding the day, else the last
// one before it, else the first one after it; the format candidates share it so that only the reading differs.
func Answer(t Table, p Probe) string {
	var buf [8]int
	rows := t.Find(Index, p.Key, buf[:0])
	if len(rows) == 0 {
		return "unknown"
	}
	before := -1
	for _, r := range rows {
		from, to := t.Period(r)
		if from <= p.Day && p.Day < to {
			return "valid\t" + t.Value(r, "name")
		}
		if to <= p.Day {
			before = r
		}
	}
	if before < 0 {
		return "not_yet_valid\t" + t.Value(rows[0], "name")
	}
	return "withdrawn\t" + t.Value(before, "name")
}

// Cached writes b as name into the user cache's gears/bench/refcodes, the directory bench/load also uses the user
// cache for, unless the file there already has these bytes; the files are rebuilt from code on every run.
func Cached(name string, b []byte) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "gears", "bench", "refcodes")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, b) {
		return path, nil
	}
	tmp, err := os.CreateTemp(dir, name+".*")
	if err != nil {
		return "", err
	}
	_, err = tmp.Write(b)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	return path, nil
}

// GPK is the path of the table as a .gpk file.
var GPK = sync.OnceValues(func() (string, error) {
	b, err := Pack()
	if err != nil {
		return "", err
	}
	return Cached("synthetic.gpk", b)
})
