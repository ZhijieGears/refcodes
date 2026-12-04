package compare

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

type prepared struct {
	part   Part
	probes []Probe
	files  []string
}

func prepare(tb testing.TB, names []string) []prepared {
	tb.Helper()
	parts, err := Find(names)
	if err != nil {
		tb.Fatal(err)
	}
	dir := tb.TempDir()
	var out []prepared
	for _, p := range parts {
		gpk, err := p.GPK()
		if err != nil {
			tb.Fatal(err)
		}
		probes, err := p.Probes(gpk)
		if err != nil {
			tb.Fatal(err)
		}
		pr := prepared{part: p, probes: probes}
		for i, c := range Candidates {
			b, err := c.Encode(gpk)
			if err != nil {
				tb.Fatal(err)
			}
			path := filepath.Join(dir, fmt.Sprintf("%d-%d%s", len(out), i, c.Ext))
			if err := os.WriteFile(path, b, 0o644); err != nil {
				tb.Fatal(err)
			}
			pr.files = append(pr.files, path)
		}
		out = append(out, pr)
	}
	return out
}

func parts() []string {
	var names []string
	for _, n := range strings.Split(os.Getenv("PARTS"), "\n") {
		if n != "" {
			names = append(names, n)
		}
	}
	return names
}

func TestCorrectness(t *testing.T) {
	for _, p := range prepare(t, parts()) {
		ref, err := Candidates[0].Load(p.files[0])
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range Candidates {
			tab, err := c.Load(p.files[i])
			if err != nil {
				t.Fatal(err)
			}
			wrong := 0
			for _, pr := range p.probes {
				wr, ws := Resolve(ref, pr.Index, pr.Key, pr.Day)
				gr, gs := Resolve(tab, pr.Index, pr.Key, pr.Day)
				if gs != ws || (wr >= 0 && (gr < 0 || tab.Value(gr, "name_en")+tab.Value(gr, "name") != ref.Value(wr, "name_en")+ref.Value(wr, "name"))) {
					wrong++
				}
			}
			if wrong > 0 {
				t.Errorf("%s %s: %d of %d probes differ", p.part.Name, c.Name, wrong, len(p.probes))
			}
			st, _ := os.Stat(p.files[i])
			t.Logf("CASES\t%s\t%s\t%d/%d\tsize %d", p.part.Name, c.Name, len(p.probes)-wrong, len(p.probes), st.Size())
		}
	}
}

func cpuTime() time.Duration {
	var u syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

func measure(b *testing.B, per int, unit string, f func()) {
	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	cpu0, wall0 := cpuTime(), time.Now()
	n := 0
	for b.Loop() {
		f()
		n += per
	}
	wall, cpu := time.Since(wall0), cpuTime()-cpu0
	runtime.ReadMemStats(&m1)
	b.ReportMetric(0, "ns/op")
	b.ReportMetric(float64(wall.Nanoseconds())/float64(n), "ns/"+unit)
	b.ReportMetric(float64(cpu.Nanoseconds())/float64(n), "cpu-ns/"+unit)
	b.ReportMetric(float64(m1.TotalAlloc-m0.TotalAlloc)/float64(n), "B/"+unit)
	b.ReportMetric(float64(m1.Mallocs-m0.Mallocs)/float64(n), "allocs/"+unit)
}

func BenchmarkLoad(b *testing.B) {
	for pi, p := range prepare(b, parts()) {
		for ci, c := range Candidates {
			b.Run(fmt.Sprintf("p%d/c%d", pi, ci), func(b *testing.B) {
				measure(b, 1, "load", func() {
					if _, err := c.Load(p.files[ci]); err != nil {
						b.Fatal(err)
					}
				})
			})
		}
	}
}

func BenchmarkLookup(b *testing.B) {
	for pi, p := range prepare(b, parts()) {
		for ci, c := range Candidates {
			tab, err := c.Load(p.files[ci])
			if err != nil {
				b.Fatal(err)
			}
			b.Run(fmt.Sprintf("p%d/c%d", pi, ci), func(b *testing.B) {
				measure(b, len(p.probes), "value", func() {
					for _, pr := range p.probes {
						if r, _ := Resolve(tab, pr.Index, pr.Key, pr.Day); r >= 0 {
							_ = tab.Value(r, "name")
						}
					}
				})
			})
		}
	}
}
