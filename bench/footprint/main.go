package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/ZhijieGears/refcodes/bench/compare"
)

func rss() int64 {
	b, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		panic(err)
	}
	f := strings.Fields(string(b))
	pages, _ := strconv.ParseInt(f[1], 10, 64)
	return pages * int64(os.Getpagesize())
}

func heap() int64 {
	runtime.GC()
	debug.FreeOSMemory()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc)
}

//go:noinline
func write(p compare.Part, c compare.Candidate, path string) []compare.Probe {
	gpk, err := p.GPK()
	if err != nil {
		panic(err)
	}
	probes, err := p.Probes(gpk)
	if err != nil {
		panic(err)
	}
	b, err := c.Encode(gpk)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		panic(err)
	}
	return probes
}

func main() {
	ci, err := strconv.Atoi(os.Args[1])
	if err != nil || ci < 0 || ci >= len(compare.Candidates) {
		fmt.Fprintln(os.Stderr, "usage: footprint <candidate index> [part]…")
		os.Exit(2)
	}
	c := compare.Candidates[ci]
	parts, err := compare.Find(os.Args[2:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	dir, err := os.MkdirTemp("", "refcodes-footprint")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	for pi, p := range parts {
		path := filepath.Join(dir, strconv.Itoa(pi)+c.Ext)
		probes := write(p, c, path)
		h0, r0 := heap(), rss()
		tab, err := c.Load(path)
		if err != nil {
			panic(err)
		}
		for _, pr := range probes {
			compare.Resolve(tab, pr.Index, pr.Key, pr.Day)
		}
		h1, r1 := heap(), rss()
		fmt.Printf("footprint\t%s\t%s\theap_bytes %d\trss_bytes %d\n", p.Name, c.Name, h1-h0, r1-r0)
		runtime.KeepAlive(tab)
	}
}
