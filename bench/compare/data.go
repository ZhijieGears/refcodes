package compare

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

type Probe struct {
	Index, Key string
	Day        int64
}

type Part struct {
	Name   string
	Lookup bool
}

var Parts = []Part{
	{Name: "数据包的格式：读入", Lookup: false},
	{Name: "数据包的格式：按代码与日期查", Lookup: true},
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

const entities = 500_000

var days = []int64{datapack.Day(time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)), datapack.Day(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))}

func code(i int) string { return fmt.Sprintf("%09d", i*7919%1_000_000_000) }

func Synthetic() ([]byte, error) {
	rng := rand.New(rand.NewPCG(1, 2))
	meta := datapack.Meta{
		Name: "synthetic", Version: "1", Columns: []string{"entity", "code", "name"},
		Keys: map[string][]string{"code": {"code"}, "entity": {"entity"}},
	}
	rows := make([]datapack.Row, 0, 2*entities)
	for i := range entities {
		change := days[0] + rng.Int64N(days[1]-days[0])
		name := fmt.Sprintf("entry %d of the synthetic table", i)
		rows = append(rows,
			datapack.Row{From: datapack.OpenFrom, To: change, Values: map[string]string{"entity": code(i), "code": code(i + entities), "name": name}},
			datapack.Row{From: change, To: datapack.OpenTo, Values: map[string]string{"entity": code(i), "code": code(i), "name": name}})
	}
	return datapack.Build(meta, rows)
}

func Probes() []Probe {
	rng := rand.New(rand.NewPCG(3, 4))
	out := make([]Probe, 1000)
	for i := range out {
		out[i] = Probe{"code", code(rng.IntN(3 * entities)), days[0] + rng.Int64N(days[1]-days[0]+1)}
	}
	return out
}

func Write(c Candidate, dir string) (string, error) {
	gpk, err := Synthetic()
	if err != nil {
		return "", err
	}
	b, err := c.Encode(gpk)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "synthetic"+c.Ext)
	return path, os.WriteFile(path, b, 0o600)
}
