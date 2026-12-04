package refcodes

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/go-faster/yaml"

	"github.com/ZhijieGears/refcodes/gen"
	"github.com/ZhijieGears/refcodes/ops"
	"github.com/ZhijieGears/refcodes/pack"
)

//go:embed gear.yaml
var Manifest []byte

type DataPackage struct {
	Name    string `yaml:"name"`
	Format  int    `yaml:"format"`
	Release string `yaml:"release"`
	Version string `yaml:"version"`
	Size    int64  `yaml:"size"`
	SHA256  string `yaml:"sha256"`
}

func DataPackages() ([]DataPackage, error) {
	var m struct {
		Data []DataPackage `yaml:"data"`
	}
	if err := yaml.Unmarshal(Manifest, &m); err != nil {
		return nil, fmt.Errorf("gear.yaml: %w", err)
	}
	return m.Data, nil
}

type Gear struct {
	now    func() time.Time
	tables map[string]*pack.Pack
}

var _ gen.Handler = (*Gear)(nil)

// New opens the data packages of the manifest found in dir as <name>.gpk; a
// table whose file is absent answers refcodes.data_missing.
func New(dir string) (*Gear, error) {
	ds, err := DataPackages()
	if err != nil {
		return nil, err
	}
	g := &Gear{now: time.Now, tables: map[string]*pack.Pack{}}
	for _, d := range ds {
		p, err := pack.Open(filepath.Join(dir, d.Name+".gpk"))
		switch {
		case errors.Is(err, os.ErrNotExist):
			g.tables[d.Name] = nil
		case err != nil:
			return nil, fmt.Errorf("data package %s: %w", d.Name, err)
		case p.Meta.Name != d.Name:
			return nil, fmt.Errorf("data package %s.gpk holds %s", d.Name, p.Meta.Name)
		default:
			g.tables[d.Name] = p
		}
	}
	return g, nil
}

type requestError struct {
	status int
	code   string
	detail string
}

func (e *requestError) Error() string { return e.detail }

func (g *Gear) LookupCodes(_ context.Context, req *gen.LookupRequest) (*gen.LookupCodesOK, error) {
	p, known := g.tables[req.Table]
	switch {
	case !known:
		return nil, &requestError{http.StatusBadRequest, "refcodes.unknown_table", "no table " + req.Table}
	case p == nil:
		return nil, &requestError{http.StatusServiceUnavailable, "refcodes.data_missing",
			"the data package of table " + req.Table + " is not installed"}
	case !p.HasIndex(req.Key):
		return nil, &requestError{http.StatusBadRequest, "refcodes.unknown_key", "table " + req.Table + " has no key " + req.Key}
	}
	day := pack.Day(req.Date.Or(g.now()))
	out := &gen.LookupCodesOK{Table: req.Table, Version: p.Meta.Version, Results: make([]gen.LookupResult, len(req.Values))}
	for i, v := range req.Values {
		out.Results[i] = ops.Lookup(p, req.Key, day, v)
	}
	return out, nil
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	var p gearkit.Problem
	if re, ok := errors.AsType[*requestError](err); ok {
		p = gearkit.Problem{Status: re.status, Code: re.code, Detail: re.detail}
	} else {
		p = gearkit.ProblemFor(ctx, err)
	}
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

func Server(g *Gear) (*gen.Server, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}
