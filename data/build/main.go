// Command build fetches the official sources of a data package and builds the
// package from them.
//
//	go run ./data/build fetch <table> <sources dir>
//	go run ./data/build build <table> <sources dir> <output dir>
//
// fetch downloads every source and records its URL, the retrieval date and its
// sha256 in sources.json; build reads only the sources dir, checks the hashes
// and always gives the same bytes for the same sources.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ZhijieGears/refcodes/pack"
)

type recipe struct {
	license string
	sources map[string]string
	build   func(sources *os.Root) (pack.Meta, []pack.Row, error)
}

var recipes = map[string]recipe{
	"iso639-2": iso6392,
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("usage: build fetch <table> <sources dir> | build <table> <sources dir> <output dir>")
	}
	r, ok := recipes[args[1]]
	if !ok {
		return fmt.Errorf("no recipe for table %q", args[1])
	}
	switch args[0] {
	case "fetch":
		return fetch(r, args[2])
	case "build":
		if len(args) != 4 {
			return fmt.Errorf("build needs an output dir")
		}
		return build(args[1], r, args[2], args[3])
	}
	return fmt.Errorf("unknown command %q", args[0])
}

func makeDir(path string) (*os.Root, error) {
	parent, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer func() { _ = parent.Close() }()
	if err := parent.MkdirAll(filepath.Base(path), 0o750); err != nil {
		return nil, err
	}
	return parent.OpenRoot(filepath.Base(path))
}

func fetch(r recipe, dir string) error {
	root, err := makeDir(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	today := time.Now().UTC().Format(time.DateOnly)
	var srcs []pack.Source
	for _, file := range sortedKeys(r.sources) {
		url := r.sources[file]
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		b, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return err
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("%s: %s", url, resp.Status)
		}
		if err := root.WriteFile(file, b, 0o600); err != nil {
			return err
		}
		srcs = append(srcs, pack.Source{URL: url, Retrieved: today, SHA256: sum(b)})
	}
	j, err := json.MarshalIndent(srcs, "", " ")
	if err != nil {
		return err
	}
	return root.WriteFile("sources.json", append(j, '\n'), 0o600)
}

func build(name string, r recipe, dir, out string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	j, err := root.ReadFile("sources.json")
	if err != nil {
		return err
	}
	var srcs []pack.Source
	if err := json.Unmarshal(j, &srcs); err != nil {
		return err
	}
	latest := ""
	for _, s := range srcs {
		file := ""
		for f, u := range r.sources {
			if u == s.URL {
				file = f
			}
		}
		b, err := root.ReadFile(file)
		if err != nil {
			return err
		}
		if sum(b) != s.SHA256 {
			return fmt.Errorf("%s does not match the sha256 in sources.json", file)
		}
		latest = max(latest, s.Retrieved)
	}
	meta, rows, err := r.build(root)
	if err != nil {
		return err
	}
	meta.Name = name
	meta.Version = strings.ReplaceAll(latest, "-", ".")
	meta.License = r.license
	meta.Sources = srcs
	b, err := pack.Build(meta, rows)
	if err != nil {
		return err
	}
	outRoot, err := makeDir(out)
	if err != nil {
		return err
	}
	defer func() { _ = outRoot.Close() }()
	if err := outRoot.WriteFile(name+".gpk", b, 0o600); err != nil {
		return err
	}
	if err := pack.Store(b); err != nil {
		return err
	}
	fmt.Printf("%s %s size %d sha256 %s\n", name, meta.Version, len(b), sum(b))
	return nil
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
