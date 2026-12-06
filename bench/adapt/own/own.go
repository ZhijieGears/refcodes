// Package own is the Gear's own reading: gearkit's datapack.Open, which maps the package read-only (gearkit
// go/v0.4.5, Unix).
package own

import (
	"path/filepath"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/refcodes/bench/dbip"
	"github.com/ZhijieGears/refcodes/bench/synthetic"
)

func open(path string) *datapack.Pack {
	p, err := datapack.Open(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		panic(err)
	}
	return p
}

func must(path string, err error) string {
	if err != nil {
		panic(err)
	}
	return path
}

var (
	synth = sync.OnceValue(func() *datapack.Pack { return open(must(synthetic.GPK())) })
	ip    = sync.OnceValue(func() *datapack.Pack { return open(must(dbip.GPK())) })
)

type load struct {
	path  string
	probe synthetic.Probe
}

func PrepareLoad(c map[string]any) any { return load{must(synthetic.GPK()), synthetic.ProbeOf(c)} }

// Load opens the table, answers one probe and unmaps it again.
func Load(in any) any {
	l, _ := in.(load)
	p := open(l.path)
	defer func() { _ = p.Close() }()
	return synthetic.Answer(p, l.probe)
}

type lookup struct {
	p     *datapack.Pack
	probe synthetic.Probe
}

func PrepareLookup(c map[string]any) any { return lookup{synth(), synthetic.ProbeOf(c)} }

func Lookup(in any) any {
	l, _ := in.(lookup)
	return synthetic.Answer(l.p, l.probe)
}

type ipLoad struct{ path, addr string }

func PrepareIPLoad(c map[string]any) any { return ipLoad{must(dbip.GPK()), dbip.Addr(c)} }

func IPLoad(in any) any {
	l, _ := in.(ipLoad)
	p := open(l.path)
	defer func() { _ = p.Close() }()
	return dbip.Country(p, l.addr)
}

type ipLookup struct {
	p    *datapack.Pack
	addr string
}

func PrepareIP(c map[string]any) any { return ipLookup{ip(), dbip.Addr(c)} }

func IP(in any) any {
	l, _ := in.(ipLookup)
	return dbip.Country(l.p, l.addr)
}
