package ops

import (
	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/refcodes/gen"
)

const entityColumn = "entity"

func Lookup(p *datapack.Pack, key string, day int64, value string) gen.LookupResult {
	var buf [8]int
	rows := p.Find(key, value, buf[:0])
	if len(rows) == 0 {
		return gen.LookupResult{Status: gen.LookupResultStatusUnknown}
	}
	before := -1
	for _, r := range rows {
		from, to := p.Period(r)
		switch {
		case from <= day && day < to:
			return gen.LookupResult{Status: gen.LookupResultStatusValid, Entry: gen.NewOptEntry(entry(p, r))}
		case to <= day:
			before = r
		}
	}
	if before < 0 {
		return gen.LookupResult{Status: gen.LookupResultStatusNotYetValid, Entry: gen.NewOptEntry(entry(p, rows[0]))}
	}
	res := gen.LookupResult{Status: gen.LookupResultStatusWithdrawn, Entry: gen.NewOptEntry(entry(p, before))}
	if s, ok := successor(p, before); ok {
		res.Successor = gen.NewOptEntry(entry(p, s))
	}
	return res
}

func successor(p *datapack.Pack, row int) (int, bool) {
	if !p.HasIndex(entityColumn) {
		return 0, false
	}
	_, to := p.Period(row)
	var buf [8]int
	for _, r := range p.Find(entityColumn, p.Value(row, entityColumn), buf[:0]) {
		if from, _ := p.Period(r); from == to {
			return r, true
		}
	}
	return 0, false
}

func entry(p *datapack.Pack, row int) gen.Entry {
	from, to := p.Period(row)
	e := gen.Entry{Fields: gen.EntryFields{}}
	if from != datapack.OpenFrom {
		e.ValidFrom = gen.NewOptDate(datapack.DayTime(from))
	}
	if to != datapack.OpenTo {
		e.ValidTo = gen.NewOptDate(datapack.DayTime(to))
	}
	for _, c := range p.Meta.Columns {
		if v := p.Value(row, c); c != entityColumn && v != "" {
			e.Fields[c] = v
		}
	}
	return e
}
