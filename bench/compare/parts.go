package compare

import (
	"fmt"
	"slices"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/refcodes/bench/adapt/jsonmap"
	"github.com/ZhijieGears/refcodes/bench/adapt/mmdb"
	"github.com/ZhijieGears/refcodes/bench/adapt/own"
	"github.com/ZhijieGears/refcodes/bench/adapt/readin"
	"github.com/ZhijieGears/refcodes/bench/cases"
	"github.com/ZhijieGears/refcodes/internal/casejson"
)

const Own = "自己写"

type Candidate struct {
	Name      string
	Footprint string
	Prepare   func(c map[string]any) any
	Run       func(in any) any
	Same      bool
}

func (c Candidate) Input(k map[string]any) any {
	if c.Prepare == nil {
		return k
	}
	return c.Prepare(k)
}

type Part struct {
	Name       string
	Input      []string
	Candidates []Candidate
	Check      func(got any, k map[string]any) bool
}

func want(got any, k map[string]any) bool { return got == k["want"] }

// Parts: every part has at least two candidates passing fit (launchpad docs/platform/gears.md section 2.3), so all
// are timed. A candidate's footprint program runs its lookup part: the table stays open, as it does in the Gear.
var Parts = []Part{
	{Name: "数据包的格式：读入", Check: want, Candidates: []Candidate{
		{Name: Own, Footprint: "gpk", Prepare: own.PrepareLoad, Run: own.Load},
		{Name: readin.Name, Footprint: "gpk-read", Prepare: readin.PrepareLoad, Run: readin.Load},
		{Name: jsonmap.Name, Footprint: "json", Prepare: jsonmap.PrepareLoad, Run: jsonmap.Load},
	}},
	{Name: "数据包的格式：按代码与日期查", Check: want, Candidates: []Candidate{
		{Name: Own, Footprint: "gpk", Prepare: own.PrepareLookup, Run: own.Lookup},
		{Name: readin.Name, Footprint: "gpk-read", Prepare: readin.PrepareLookup, Run: readin.Lookup},
		{Name: jsonmap.Name, Footprint: "json", Prepare: jsonmap.PrepareLookup, Run: jsonmap.Lookup},
	}},
	{Name: "IP 归属地：读入", Check: want, Candidates: []Candidate{
		{Name: Own, Footprint: "ip-gpk", Prepare: own.PrepareIPLoad, Run: own.IPLoad},
		{Name: readin.Name, Footprint: "ip-gpk-read", Prepare: readin.PrepareIPLoad, Run: readin.IPLoad},
		{Name: mmdb.Name, Footprint: "ip-mmdb", Prepare: mmdb.PrepareIPLoad, Run: mmdb.IPLoad},
	}},
	{Name: "IP 归属地：按地址查", Check: want, Candidates: []Candidate{
		{Name: Own, Footprint: "ip-gpk", Prepare: own.PrepareIP, Run: own.IP},
		{Name: readin.Name, Footprint: "ip-gpk-read", Prepare: readin.PrepareIP, Run: readin.IP},
		{Name: mmdb.Name, Footprint: "ip-mmdb", Prepare: mmdb.PrepareIP, Run: mmdb.IP},
	}},
}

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

func (p Part) OwnIndex() int {
	return slices.IndexFunc(p.Candidates, func(c Candidate) bool { return c.Name == Own })
}

func (p Part) Cases(root string) ([]map[string]any, []string, error) {
	src, err := cases.Of(p.Name)
	if err != nil {
		return nil, nil, err
	}
	return src.Read(p.Name, root)
}

func (p Part) BenchCandidates(cs []map[string]any, echo []string) []bench.Candidate {
	out := make([]bench.Candidate, len(p.Candidates))
	for i, c := range p.Candidates {
		out[i] = bench.Candidate{Calls: make([]func(), len(cs)), Pass: make([]bool, len(cs)), Same: c.Same}
		for j, k := range cs {
			in := c.Input(k)
			out[i].Calls[j] = func() { c.Run(in) }
			out[i].Pass[j] = p.Passes(c, in, k, echo)
		}
	}
	return out
}

func (p Part) Passes(c Candidate, in any, k map[string]any, echo []string) (pass bool) {
	defer func() {
		if recover() != nil {
			pass = false
		}
	}()
	if p.Check != nil {
		return p.Check(c.Run(in), k)
	}
	return casejson.Matches(c.Run(in), k, p.Input, echo)
}
