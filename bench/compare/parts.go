package compare

import (
	"fmt"
	"slices"
	"strings"
)

type Probe struct {
	Index, Key string
	Day        int64
}

type Table interface {
	Answer(p Probe) string
	Close() error
}

type Candidate struct {
	Name      string
	Footprint string
	Write     func(dir string) (string, error)
	Load      func(path string) (Table, error)
}

type Suite struct {
	Candidates []Candidate
	Probes     func() []Probe
}

type Part struct {
	Name   string
	Lookup bool
	Suite  *Suite
}

const Own = "自己写"

var Parts = []Part{
	{Name: "数据包的格式：读入", Lookup: false, Suite: &formats},
	{Name: "数据包的格式：按代码与日期查", Lookup: true, Suite: &formats},
	{Name: "IP 归属地：读入", Lookup: false, Suite: &ipCountry},
	{Name: "IP 归属地：按地址查", Lookup: true, Suite: &ipCountry},
}

func BenchPart(name string) string { return strings.ReplaceAll(name, " ", "_") }

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}

func ByFootprint(name string) (Suite, Candidate, bool) {
	for _, p := range Parts {
		for _, c := range p.Suite.Candidates {
			if c.Footprint == name {
				return *p.Suite, c, true
			}
		}
	}
	return Suite{}, Candidate{}, false
}
