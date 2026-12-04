package compare

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"time"

	"github.com/ZhijieGears/refcodes"
	"github.com/ZhijieGears/refcodes/pack"
)

type Probe struct {
	Index, Key string
	Day        int64
}

type Part struct {
	Name   string
	GPK    func() ([]byte, error)
	Probes func(gpk []byte) ([]Probe, error)
}

var Parts = []Part{
	{Name: "ISO 639-2", GPK: installed("iso639-2"), Probes: everyCode},
	{Name: "合成的 100 万行", GPK: synthetic, Probes: randomCodes},
}

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}

func installed(name string) func() ([]byte, error) {
	return func() ([]byte, error) {
		ds, err := refcodes.DataPackages()
		if err != nil {
			return nil, err
		}
		for _, d := range ds {
			if d.Name == name {
				path, err := pack.Fetch(d.Release, d.SHA256)
				if err != nil {
					return nil, err
				}
				return os.ReadFile(path)
			}
		}
		return nil, fmt.Errorf("gear.yaml has no data package %s", name)
	}
}

var days = []int64{pack.Day(time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)), pack.Day(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))}

func everyCode(gpk []byte) ([]Probe, error) {
	p, err := pack.Parse(gpk)
	if err != nil {
		return nil, err
	}
	var out []Probe
	for r := range p.Rows() {
		for _, d := range days {
			out = append(out, Probe{"alpha3", p.Value(r, "alpha3_b"), d}, Probe{"alpha2", p.Value(r, "alpha2"), d})
		}
	}
	return out, nil
}

const syntheticEntities = 500_000

func code(i int) string { return fmt.Sprintf("%09d", i*7919%1_000_000_000) }

func synthetic() ([]byte, error) {
	rng := rand.New(rand.NewPCG(1, 2))
	meta := pack.Meta{
		Name: "synthetic", Version: "1", Columns: []string{"entity", "code", "name"},
		Keys: map[string][]string{"code": {"code"}, "entity": {"entity"}},
	}
	rows := make([]pack.Row, 0, 2*syntheticEntities)
	for i := range syntheticEntities {
		change := days[0] + rng.Int64N(days[1]-days[0])
		name := fmt.Sprintf("entry %d of the synthetic table", i)
		rows = append(rows,
			pack.Row{From: pack.OpenFrom, To: change, Values: map[string]string{"entity": code(i), "code": code(i + syntheticEntities), "name": name}},
			pack.Row{From: change, To: pack.OpenTo, Values: map[string]string{"entity": code(i), "code": code(i), "name": name}})
	}
	return pack.Build(meta, rows)
}

func randomCodes([]byte) ([]Probe, error) {
	rng := rand.New(rand.NewPCG(3, 4))
	out := make([]Probe, 1000)
	for i := range out {
		out[i] = Probe{"code", code(rng.IntN(3 * syntheticEntities)), days[0] + rng.Int64N(days[1]-days[0]+1)}
	}
	return out, nil
}
