// Package jsonmap keeps the table as JSON (encoding/json, Go 1.27.4) and builds a map index per key on reading.
package jsonmap

import (
	"encoding/json"
	"os"
	"sort"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/refcodes/bench/synthetic"
)

const Name = "JSON（encoding/json）解码后建 map 索引"

type file struct {
	Meta datapack.Meta `json:"meta"`
	Rows []row         `json:"rows"`
}

type row struct {
	From   int64             `json:"from"`
	To     int64             `json:"to"`
	Values map[string]string `json:"values"`
}

var path = sync.OnceValues(func() (string, error) {
	b, err := synthetic.Pack()
	if err != nil {
		return "", err
	}
	p, err := datapack.Parse(b)
	if err != nil {
		return "", err
	}
	f := file{Meta: p.Meta}
	for r := range p.Rows() {
		from, to := p.Period(r)
		v := map[string]string{}
		for _, c := range p.Meta.Columns {
			if s := p.Value(r, c); s != "" {
				v[c] = s
			}
		}
		f.Rows = append(f.Rows, row{from, to, v})
	}
	j, err := json.Marshal(f)
	if err != nil {
		return "", err
	}
	return synthetic.Cached("synthetic.json", j)
})

func must() string {
	p, err := path()
	if err != nil {
		panic(err)
	}
	return p
}

type table struct {
	rows    []row
	indexes map[string]map[string][]int
}

func open(path string) *table {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var f file
	if err := json.Unmarshal(b, &f); err != nil {
		panic(err)
	}
	t := &table{rows: f.Rows, indexes: map[string]map[string][]int{}}
	for name, cols := range f.Meta.Keys {
		ix := map[string][]int{}
		for i, r := range f.Rows {
			seen := map[string]bool{}
			for _, c := range cols {
				if v := r.Values[c]; v != "" && !seen[v] {
					seen[v] = true
					ix[v] = append(ix[v], i)
				}
			}
		}
		for _, rs := range ix {
			sort.Slice(rs, func(a, b int) bool { return f.Rows[rs[a]].From < f.Rows[rs[b]].From })
		}
		t.indexes[name] = ix
	}
	return t
}

func (t *table) Find(index, key string, _ []int) []int { return t.indexes[index][key] }

func (t *table) Period(r int) (int64, int64) { return t.rows[r].From, t.rows[r].To }

func (t *table) Value(r int, col string) string { return t.rows[r].Values[col] }

var synth = sync.OnceValue(func() *table { return open(must()) })

type load struct {
	path  string
	probe synthetic.Probe
}

func PrepareLoad(c map[string]any) any { return load{must(), synthetic.ProbeOf(c)} }

// Load reads and indexes the table and answers one probe.
func Load(in any) any {
	l, _ := in.(load)
	return synthetic.Answer(open(l.path), l.probe)
}

type lookup struct {
	t     *table
	probe synthetic.Probe
}

func PrepareLookup(c map[string]any) any { return lookup{synth(), synthetic.ProbeOf(c)} }

func Lookup(in any) any {
	l, _ := in.(lookup)
	return synthetic.Answer(l.t, l.probe)
}
