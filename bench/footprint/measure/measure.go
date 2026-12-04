package measure

import (
	"fmt"
	"os"
	"runtime"
	"slices"

	"github.com/ZhijieGears/refcodes/bench/compare"
)

//go:noinline
func write(c compare.Candidate, dir string) string {
	path, err := compare.Write(c, dir)
	if err != nil {
		panic(err)
	}
	return path
}

func Run(name string) {
	dir, err := os.MkdirTemp("", "refcodes-footprint")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	probes := compare.Probes()
	var tab compare.Table
	if name != "" {
		i := slices.IndexFunc(compare.Candidates, func(c compare.Candidate) bool { return c.Footprint == name })
		path := write(compare.Candidates[i], dir)
		tab, err = compare.Candidates[i].Load(path)
		if err != nil {
			panic(err)
		}
		for _, pr := range probes {
			compare.Resolve(tab, pr.Index, pr.Key, pr.Day)
		}
	}
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("heap_bytes %d\n", m.HeapAlloc)
	runtime.KeepAlive(tab)
	runtime.KeepAlive(probes)
}
