// Package readin reads the whole package into the heap (os.ReadFile and datapack.Parse), as gearkit go/v0.2.0 and
// earlier did.
package readin

import (
	"os"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/refcodes/bench/dbip"
	"github.com/ZhijieGears/refcodes/bench/synthetic"
)

const Name = "gpk 整个读进内存（os.ReadFile 加 datapack.Parse）"

func open(path string) *datapack.Pack {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	p, err := datapack.Parse(b)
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

// Load reads the table in and answers one probe.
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
