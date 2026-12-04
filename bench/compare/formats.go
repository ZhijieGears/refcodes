package compare

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

type Table interface {
	Find(index, key string, buf []int) []int
	Period(row int) (from, to int64)
	Value(row int, col string) string
}

type Candidate struct {
	Name      string
	Footprint string
	Ext       string
	Encode    func(gpk []byte) ([]byte, error)
	Load      func(path string) (Table, error)
}

const Own = "自己写"

var Candidates = []Candidate{
	{
		Name: Own, Footprint: "gpk", Ext: ".gpk",
		Encode: func(gpk []byte) ([]byte, error) { return gpk, nil },
		Load: func(path string) (Table, error) {
			return loadGPK(datapack.Open(filepath.Dir(path), filepath.Base(path)))
		},
	},
	{
		Name: "gpk 用 mmap 映射（syscall.Mmap）", Footprint: "mmap", Ext: ".gpk",
		Encode: func(gpk []byte) ([]byte, error) { return gpk, nil },
		Load:   loadMmap,
	},
	{
		Name: "JSON（encoding/json）解码后建 map 索引", Footprint: "json", Ext: ".json",
		Encode: encodeJSON, Load: loadJSON,
	},
}

func loadGPK(p *datapack.Pack, err error) (Table, error) {
	if err != nil {
		return nil, err
	}
	return p, nil
}

func loadMmap(path string) (Table, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	b, err := syscall.Mmap(int(f.Fd()), 0, int(st.Size()), syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return nil, err
	}
	p, err := datapack.Parse(b)
	if err != nil {
		_ = syscall.Munmap(b)
		return nil, err
	}
	runtime.AddCleanup(p, func(b []byte) { _ = syscall.Munmap(b) }, b)
	return p, nil
}

type jsonFile struct {
	Meta datapack.Meta `json:"meta"`
	Rows []jsonRow     `json:"rows"`
}

type jsonRow struct {
	From   int64             `json:"from"`
	To     int64             `json:"to"`
	Values map[string]string `json:"values"`
}

func encodeJSON(gpk []byte) ([]byte, error) {
	p, err := datapack.Parse(gpk)
	if err != nil {
		return nil, err
	}
	f := jsonFile{Meta: p.Meta}
	for r := range p.Rows() {
		from, to := p.Period(r)
		v := map[string]string{}
		for _, c := range p.Meta.Columns {
			if s := p.Value(r, c); s != "" {
				v[c] = s
			}
		}
		f.Rows = append(f.Rows, jsonRow{from, to, v})
	}
	return json.Marshal(f)
}

type jsonTable struct {
	rows    []jsonRow
	indexes map[string]map[string][]int
}

func loadJSON(path string) (Table, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f jsonFile
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	t := &jsonTable{rows: f.Rows, indexes: map[string]map[string][]int{}}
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
	return t, nil
}

func (t *jsonTable) Find(index, key string, _ []int) []int { return t.indexes[index][key] }

func (t *jsonTable) Period(row int) (int64, int64) { return t.rows[row].From, t.rows[row].To }

func (t *jsonTable) Value(row int, col string) string { return t.rows[row].Values[col] }

func Resolve(t Table, index, key string, day int64) (row int, status string) {
	var buf [8]int
	rows := t.Find(index, key, buf[:0])
	if len(rows) == 0 {
		return -1, "unknown"
	}
	before := -1
	for _, r := range rows {
		from, to := t.Period(r)
		if from <= day && day < to {
			return r, "valid"
		}
		if to <= day {
			before = r
		}
	}
	if before < 0 {
		return rows[0], "not_yet_valid"
	}
	return before, "withdrawn"
}
