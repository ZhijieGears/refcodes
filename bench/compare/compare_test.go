package compare

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func parts(tb testing.TB) []Part {
	tb.Helper()
	var names []string
	for _, n := range strings.Split(os.Getenv("PARTS"), "\n") {
		if n != "" {
			names = append(names, n)
		}
	}
	ps, err := Find(names)
	if err != nil {
		tb.Fatal(err)
	}
	return ps
}

func files(tb testing.TB, s *Suite) []string {
	tb.Helper()
	dir := tb.TempDir()
	var out []string
	for i, c := range s.Candidates {
		sub := fmt.Sprintf("%s/c%d", dir, i)
		if err := os.Mkdir(sub, 0o750); err != nil {
			tb.Fatal(err)
		}
		path, err := c.Write(sub)
		if err != nil {
			tb.Fatal(err)
		}
		out = append(out, path)
	}
	return out
}

func TestCorrectness(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	paths := map[*Suite][]string{}
	for _, p := range parts(t) {
		if paths[p.Suite] == nil {
			paths[p.Suite] = files(t, p.Suite)
		}
		ps := paths[p.Suite]
		probes := p.Suite.Probes()
		ref, err := p.Suite.Candidates[0].Load(ps[0])
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = ref.Close() }()
		for i, c := range p.Suite.Candidates {
			tab, err := c.Load(ps[i])
			if err != nil {
				t.Fatal(err)
			}
			wrong := 0
			for _, pr := range probes {
				if w, g := ref.Answer(pr), tab.Answer(pr); g != w {
					if wrong < 5 {
						t.Logf("%s %s %v: %q, want %q", p.Name, c.Name, pr, g, w)
					}
					wrong++
				}
			}
			if err := tab.Close(); err != nil {
				t.Error(err)
			}
			if wrong > 0 {
				t.Errorf("%s %s: %d of %d probes differ", p.Name, c.Name, wrong, len(probes))
			}
			t.Logf("CASES\t%s\t%s\t%d/%d", p.Name, c.Name, len(probes)-wrong, len(probes))
		}
	}
}

func cpuTime() time.Duration {
	var u syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

func measure(b *testing.B, per int, f func()) {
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
	b.ReportMetric(float64(wall.Nanoseconds())/float64(n), "ns/value")
	b.ReportMetric(float64(cpu.Nanoseconds())/float64(n), "cpu-ns/value")
	b.ReportMetric(float64(m1.TotalAlloc-m0.TotalAlloc)/float64(n), "B/value")
	b.ReportMetric(float64(m1.Mallocs-m0.Mallocs)/float64(n), "allocs/value")
}

func BenchmarkFormat(b *testing.B) {
	b.Setenv("XDG_CACHE_HOME", b.TempDir())
	paths := map[*Suite][]string{}
	for _, p := range parts(b) {
		if paths[p.Suite] == nil {
			paths[p.Suite] = files(b, p.Suite)
		}
		ps := paths[p.Suite]
		probes := p.Suite.Probes()
		b.Run(BenchPart(p.Name), func(b *testing.B) {
			for ci, c := range p.Suite.Candidates {
				if !p.Lookup {
					b.Run(fmt.Sprintf("c%d", ci), func(b *testing.B) {
						measure(b, 1, func() {
							tab, err := c.Load(ps[ci])
							if err != nil {
								b.Fatal(err)
							}
							if err := tab.Close(); err != nil {
								b.Fatal(err)
							}
						})
					})
					continue
				}
				tab, err := c.Load(ps[ci])
				if err != nil {
					b.Fatal(err)
				}
				b.Run(fmt.Sprintf("c%d", ci), func(b *testing.B) {
					measure(b, len(probes), func() {
						for _, pr := range probes {
							_ = tab.Answer(pr)
						}
					})
				})
				if err := tab.Close(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
