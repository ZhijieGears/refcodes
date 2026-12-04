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

type rowTable interface {
	Find(index, key string, buf []int) []int
	Period(row int) (from, to int64)
	Value(row int, col string) string
}

type formatTable struct{ rowTable }

func (t formatTable) Answer(p Probe) string {
	r, status := Resolve(t, p.Index, p.Key, p.Day)
	if r < 0 {
		return status
	}
	return status + "\t" + t.Value(r, "name")
}

func formatCandidate(name, footprint, ext string, encode func([]byte) ([]byte, error), load func(string) (rowTable, error)) Candidate {
	return Candidate{
		Name: name, Footprint: footprint,
		Write: func(dir string) (string, error) {
			gpk, err := Synthetic()
			if err != nil {
				return "", err
			}
			b, err := encode(gpk)
			if err != nil {
				return "", err
			}
			path := filepath.Join(dir, "synthetic"+ext)
			return path, os.WriteFile(path, b, 0o600)
		},
		Load: func(path string) (Table, error) {
			t, err := load(path)
			if err != nil {
				return nil, err
			}
			return formatTable{t}, nil
		},
	}
}

func same(gpk []byte) ([]byte, error) { return gpk, nil }

var formats = Suite{
	Probes: Probes,
	Candidates: []Candidate{
		formatCandidate(Own, "gpk", ".gpk", same, func(path string) (rowTable, error) {
			return datapack.Open(filepath.Dir(path), filepath.Base(path))
		}),
		formatCandidate("gpk 用 mmap 映射（syscall.Mmap）", "mmap", ".gpk", same, loadMmap),
		formatCandidate("JSON（encoding/json）解码后建 map 索引", "json", ".json", encodeJSON, loadJSON),
	},
}

func loadMmap(path string) (rowTable, error) {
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

func loadJSON(path string) (rowTable, error) {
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

func Resolve(t rowTable, index, key string, day int64) (row int, status string) {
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
