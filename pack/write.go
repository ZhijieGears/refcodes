package pack

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"
)

type Row struct {
	From, To int32
	Values   map[string]string
}

// Build lays out rows and indexes deterministically: the same meta and rows
// give the same bytes. keys names, for each index of meta, the columns whose
// values the index finds a row by.
func Build(meta Meta, keys map[string][]string, rows []Row) ([]byte, error) {
	if len(keys) != len(meta.Indexes) {
		return nil, fmt.Errorf("indexes %v and keys differ", meta.Indexes)
	}
	cols := map[string]bool{}
	for _, c := range meta.Columns {
		cols[c] = true
	}
	for _, r := range rows {
		if r.From >= r.To {
			return nil, fmt.Errorf("row %v: empty period", r.Values)
		}
		for c := range r.Values {
			if !cols[c] {
				return nil, fmt.Errorf("row %v: column %q not in meta", r.Values, c)
			}
		}
	}
	blob := []byte{0}
	offsets := map[string]uint32{"": 0}
	intern := func(s string) uint32 {
		if o, ok := offsets[s]; ok {
			return o
		}
		o := uint32(len(blob))
		blob = binary.AppendUvarint(blob, uint64(len(s)))
		blob = append(blob, s...)
		offsets[s] = o
		return o
	}
	var b bytes.Buffer
	b.WriteString(magic)
	u32 := func(v uint32) { _ = binary.Write(&b, binary.LittleEndian, v) }
	u32(Format)
	mj, err := json.Marshal(meta)
	if err != nil {
		return nil, err
	}
	u32(uint32(len(mj)))
	b.Write(mj)
	b.Write(make([]byte, (4-b.Len()%4)%4))
	u32(uint32(len(rows)))
	u32(uint32(len(meta.Columns)))
	for _, r := range rows {
		u32(uint32(r.From))
		u32(uint32(r.To))
		for _, c := range meta.Columns {
			u32(intern(r.Values[c]))
		}
	}
	u32(uint32(len(meta.Indexes)))
	for _, name := range meta.Indexes {
		kc, ok := keys[name]
		if !ok {
			return nil, fmt.Errorf("index %q has no key columns", name)
		}
		type entry struct {
			key string
			row int
		}
		var es []entry
		for i, r := range rows {
			seen := map[string]bool{}
			for _, c := range kc {
				if v := r.Values[c]; v != "" && !seen[v] {
					seen[v] = true
					es = append(es, entry{v, i})
				}
			}
		}
		sort.SliceStable(es, func(i, j int) bool {
			if es[i].key != es[j].key {
				return es[i].key < es[j].key
			}
			return rows[es[i].row].From < rows[es[j].row].From
		})
		for i := 1; i < len(es); i++ {
			a, c := rows[es[i-1].row], rows[es[i].row]
			if es[i].key == es[i-1].key && a.To > c.From {
				return nil, fmt.Errorf("index %q: periods of %q overlap", name, es[i].key)
			}
		}
		u32(intern(name))
		u32(uint32(len(es)))
		for _, e := range es {
			u32(intern(e.key))
			u32(uint32(e.row))
		}
	}
	u32(uint32(len(blob)))
	b.Write(blob)
	return b.Bytes(), nil
}
