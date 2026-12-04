package measure

import (
	"fmt"
	"os"
	"runtime"

	"github.com/ZhijieGears/refcodes/bench/compare"
)

//go:noinline
func write(c compare.Candidate, dir string) string {
	path, err := c.Write(dir)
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
	if err := os.Setenv("XDG_CACHE_HOME", dir); err != nil {
		panic(err)
	}
	var tab compare.Table
	var probes []compare.Probe
	if name != "" {
		suite, c, ok := compare.ByFootprint(name)
		if !ok {
			panic("no candidate " + name)
		}
		probes = suite.Probes()
		tab, err = c.Load(write(c, dir))
		if err != nil {
			panic(err)
		}
		for _, pr := range probes {
			_ = tab.Answer(pr)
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
