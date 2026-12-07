package data

import (
	"bytes"
	"fmt"
	"html"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/encoding/charmap"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

// The ISO 639-2 Registration Authority (Library of Congress) publishes the
// current code list and the dated additions and changes since ISO 639-1:1988
// and ISO 639-2:1998. Category key from the changes page: Add newly added,
// Dep deprecated, CC code change, NC name change, NA variant names added;
// deprecated codes are written in brackets with a hyphen, e.g. "srp [-scc]".
// The changes page dates each change on the day it was decided, years apart,
// and neither page states a schedule, so the recipe has no Updates.
var iso6392 = build.Recipe{
	License: "ISO 639-2 codes, published by the Library of Congress as the ISO 639-2 Registration Authority; provided by the project, not redistributed",
	Sources: func(time.Time) map[string]string {
		return map[string]string{
			"list.txt":     "https://www.loc.gov/standards/iso639-2/ISO-639-2_utf-8.txt",
			"changes.html": "https://www.loc.gov/standards/iso639-2/php/code_changes.php",
		}
	},
	Build: buildISO6392,
}

type lang struct {
	b, t, a2, en, fr string
}

type change struct {
	date  int64
	a2    string
	a3    string
	bOnly bool
	note  string
}

type entity struct {
	cur     lang
	from    int64
	changes []change
}

var deprecated = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`\[-([a-z]+)\]`) })

func codes(cell string) (current, old []string) {
	for _, m := range deprecated().FindAllStringSubmatch(cell, -1) {
		old = append(old, m[1])
	}
	for _, f := range strings.Fields(deprecated().ReplaceAllString(cell, " ")) {
		if f != "(none)" {
			current = append(current, f)
		}
	}
	return current, old
}

func one(s []string) (string, error) {
	switch len(s) {
	case 0:
		return "", nil
	case 1:
		return s[0], nil
	}
	return "", fmt.Errorf("more than one code in %q", s)
}

func readList(sources *os.Root) ([]lang, error) {
	b, err := sources.ReadFile("list.txt")
	if err != nil {
		return nil, err
	}
	b = bytes.TrimPrefix(b, []byte("\ufeff"))
	var out []lang
	for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if line == "" {
			continue
		}
		f := strings.Split(line, "|")
		if len(f) != 5 {
			return nil, fmt.Errorf("list.txt: %q has %d fields", line, len(f))
		}
		l := lang{b: f[0], t: f[1], a2: f[2], en: f[3], fr: f[4]}
		if l.t == "" {
			l.t = l.b
		}
		if from, to, ok := strings.Cut(l.b, "-"); ok {
			for c := from; c <= to; c = next(c) {
				r := l
				r.b, r.t = c, c
				out = append(out, r)
			}
			continue
		}
		out = append(out, l)
	}
	return out, nil
}

func next(c string) string {
	b := []byte(c)
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] < 'z' {
			b[i]++
			return string(b)
		}
		b[i] = 'a'
	}
	return "~"
}

var (
	rowRE  = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`) })
	cellRE = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`(?i)<td[^>]*>`) })
	tagRE  = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`<[^>]*>`) })
)

func readChanges(sources *os.Root) ([][]string, error) {
	raw, err := sources.ReadFile("changes.html")
	if err != nil {
		return nil, err
	}
	b, err := charmap.ISO8859_1.NewDecoder().Bytes(raw)
	if err != nil {
		return nil, err
	}
	var rows [][]string
	for _, m := range rowRE().FindAllStringSubmatch(string(b), -1) {
		parts := cellRE().Split(m[1], -1)
		if len(parts) != 8 {
			continue
		}
		cells := make([]string, 7)
		for i, p := range parts[1:] {
			t := html.UnescapeString(tagRE().ReplaceAllString(p, ""))
			cells[i] = strings.Join(strings.Fields(strings.ReplaceAll(t, "\u00a0", " ")), " ")
		}
		rows = append(rows, cells)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("changes.html: no rows")
	}
	return rows, nil
}

func buildISO6392(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	meta := datapack.Meta{}
	list, err := readList(sources)
	if err != nil {
		return meta, nil, err
	}
	changes, err := readChanges(sources)
	if err != nil {
		return meta, nil, err
	}
	byCode := map[string]*entity{}
	var ents []*entity
	for _, l := range list {
		e := &entity{cur: l, from: datapack.OpenFrom}
		ents = append(ents, e)
		for _, c := range []string{l.b, l.t, l.a2} {
			if c != "" {
				byCode[c] = e
			}
		}
	}
	var rows []datapack.Row
	for _, c := range changes {
		cat := c[5]
		if cat != "Add" && cat != "Dep" && cat != "CC" {
			continue
		}
		d, err := time.Parse(time.DateOnly, c[4])
		if err != nil {
			return meta, nil, fmt.Errorf("change %q: %w", c, err)
		}
		day := datapack.Day(d)
		cur2, old2 := codes(c[0])
		cur3, old3 := codes(c[1])
		a2, err := one(old2)
		if err != nil {
			return meta, nil, err
		}
		a3, err := one(old3)
		if err != nil {
			return meta, nil, err
		}
		key := append(cur3, cur2...)
		if len(key) == 0 {
			rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: day, Values: map[string]string{
				"entity": firstNonEmpty(a3, a2), "alpha3_b": a3, "alpha3_t": a3, "alpha2": a2,
				"name_en": c[2], "name_fr": c[3], "note": c[6],
			}})
			continue
		}
		e, ok := byCode[key[0]]
		if !ok {
			return meta, nil, fmt.Errorf("change %q: %s is not in the current list", c, key[0])
		}
		if cat == "Add" {
			e.from = day
			continue
		}
		if a2 != "" || a3 != "" {
			e.changes = append(e.changes, change{
				date: day, a2: a2, a3: a3,
				bOnly: strings.Contains(c[6], "639-2/B code deprecated"), note: c[6],
			})
		}
	}
	for _, e := range ents {
		r, err := e.rows()
		if err != nil {
			return meta, nil, err
		}
		rows = append(rows, r...)
	}
	return meta, rows, nil
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}

func (e *entity) rows() ([]datapack.Row, error) {
	sort.SliceStable(e.changes, func(i, j int) bool { return e.changes[i].date > e.changes[j].date })
	l := e.cur
	id := l.t
	to := int64(datapack.OpenTo)
	note := ""
	var out []datapack.Row
	emit := func(from int64) {
		out = append(out, datapack.Row{From: from, To: to, Values: map[string]string{
			"entity": id, "alpha3_b": l.b, "alpha3_t": l.t, "alpha2": l.a2,
			"name_en": l.en, "name_fr": l.fr, "note": note,
		}})
	}
	for i := 0; i < len(e.changes); {
		d := e.changes[i].date
		if d <= e.from {
			return nil, fmt.Errorf("%s changed on day %d, before it was added", id, d)
		}
		emit(d)
		to = d
		note = ""
		for ; i < len(e.changes) && e.changes[i].date == d; i++ {
			c := e.changes[i]
			if c.a2 != "" {
				l.a2 = c.a2
			}
			if c.a3 != "" {
				l.b = c.a3
				if !c.bOnly {
					l.t = c.a3
				}
			}
			if c.note != "" && !strings.Contains(note, c.note) {
				note = strings.TrimPrefix(note+"; "+c.note, "; ")
			}
		}
	}
	emit(e.from)
	return out, nil
}
