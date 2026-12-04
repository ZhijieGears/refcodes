// Package pack reads and writes data packages: read-only tables whose rows are
// validity periods, looked up by key and date without decoding the file.
//
// Layout (little-endian):
//
//	"GEARPACK" | u32 format | u32 metaLen | meta JSON | pad to 4
//	u32 rows | u32 cols | rows × (i32 from, i32 to, cols × u32 string)
//	u32 indexes | per index: u32 name, u32 n, n × (u32 key string, u32 row), sorted by key then from
//	u32 blobLen | blob of strings, each a uvarint length and the bytes; offset 0 is the empty string
//
// Dates are days since 1970-01-01; a period is [from, to), with OpenFrom and
// OpenTo for no bound.
package pack

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"time"
)

const (
	Format   = 1
	magic    = "GEARPACK"
	OpenFrom = math.MinInt32
	OpenTo   = math.MaxInt32
)

type Source struct {
	URL       string `json:"url"`
	Retrieved string `json:"retrieved"`
	SHA256    string `json:"sha256"`
}

type Meta struct {
	Name    string   `json:"name"`
	Version string   `json:"version"`
	License string   `json:"license"`
	Sources []Source `json:"sources"`
	Columns []string `json:"columns"`
	Indexes []string `json:"indexes"`
}

type Pack struct {
	Meta    Meta
	SHA256  string
	data    []byte
	rows    []byte
	stride  int
	nrows   int
	indexes map[string]index
	blob    []byte
	columns map[string]int
}

type index struct {
	entries []byte
	n       int
}

func Day(t time.Time) int32 {
	return int32(t.UTC().Unix() / 86400)
}

func DayTime(d int32) time.Time {
	return time.Unix(int64(d)*86400, 0).UTC()
}

func Open(path string) (*Pack, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

var errCorrupt = errors.New("data package is corrupt")

type reader struct {
	b   []byte
	off int
	err error
}

func (r *reader) u32() uint32 {
	if r.err != nil || r.off+4 > len(r.b) {
		r.err = errCorrupt
		return 0
	}
	v := binary.LittleEndian.Uint32(r.b[r.off:])
	r.off += 4
	return v
}

func (r *reader) take(n int) []byte {
	if r.err != nil || n < 0 || r.off+n > len(r.b) {
		r.err = errCorrupt
		return nil
	}
	s := r.b[r.off : r.off+n]
	r.off += n
	return s
}

// Parse keeps b and reads from it on every lookup.
func Parse(b []byte) (*Pack, error) {
	if !bytes.HasPrefix(b, []byte(magic)) {
		return nil, errCorrupt
	}
	r := &reader{b: b, off: len(magic)}
	if f := r.u32(); r.err == nil && f != Format {
		return nil, fmt.Errorf("data package format %d, this Gear reads %d", f, Format)
	}
	p := &Pack{data: b, indexes: map[string]index{}, columns: map[string]int{}}
	metaJSON := r.take(int(r.u32()))
	if r.err != nil {
		return nil, r.err
	}
	if err := json.Unmarshal(metaJSON, &p.Meta); err != nil {
		return nil, fmt.Errorf("data package meta: %w", err)
	}
	r.take((4 - r.off%4) % 4)
	p.nrows = int(r.u32())
	cols := int(r.u32())
	if r.err == nil && cols != len(p.Meta.Columns) {
		return nil, errCorrupt
	}
	for i, c := range p.Meta.Columns {
		p.columns[c] = i
	}
	p.stride = 8 + 4*cols
	p.rows = r.take(p.nrows * p.stride)
	nidx := int(r.u32())
	type rawIndex struct {
		name uint32
		ix   index
	}
	raws := make([]rawIndex, 0, nidx)
	for range nidx {
		name := r.u32()
		n := int(r.u32())
		raws = append(raws, rawIndex{name, index{entries: r.take(n * 8), n: n}})
	}
	p.blob = r.take(int(r.u32()))
	if r.err != nil {
		return nil, r.err
	}
	for _, ri := range raws {
		p.indexes[string(p.str(ri.name))] = ri.ix
	}
	p.SHA256 = hash(b)
	return p, nil
}

func (p *Pack) str(off uint32) []byte {
	if int(off) >= len(p.blob) {
		return nil
	}
	n, k := binary.Uvarint(p.blob[off:])
	start := int(off) + k
	if k <= 0 || start+int(n) > len(p.blob) {
		return nil
	}
	return p.blob[start : start+int(n)]
}

func (p *Pack) Rows() int { return p.nrows }

func (p *Pack) Period(row int) (from, to int32) {
	o := row * p.stride
	return int32(binary.LittleEndian.Uint32(p.rows[o:])), int32(binary.LittleEndian.Uint32(p.rows[o+4:]))
}

func (p *Pack) Value(row int, col string) string {
	c, ok := p.columns[col]
	if !ok {
		return ""
	}
	return string(p.str(binary.LittleEndian.Uint32(p.rows[row*p.stride+8+4*c:])))
}

func (p *Pack) HasIndex(name string) bool {
	_, ok := p.indexes[name]
	return ok
}

// Find returns the rows whose index value is key, ordered by the start of
// their period.
func (p *Pack) Find(name, key string) []int {
	ix, ok := p.indexes[name]
	if !ok {
		return nil
	}
	k := []byte(key)
	keyAt := func(i int) []byte { return p.str(binary.LittleEndian.Uint32(ix.entries[i*8:])) }
	lo := sort.Search(ix.n, func(i int) bool { return bytes.Compare(keyAt(i), k) >= 0 })
	var out []int
	for i := lo; i < ix.n && bytes.Equal(keyAt(i), k); i++ {
		out = append(out, int(binary.LittleEndian.Uint32(ix.entries[i*8+4:])))
	}
	return out
}
