package compare

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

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
