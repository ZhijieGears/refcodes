package refcodes

import (
	"context"
	_ "embed"
	"errors"
	"net/http"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/refcodes/gen"
	"github.com/ZhijieGears/refcodes/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct {
	now    func() time.Time
	tables *datapack.Set
}

var _ gen.Handler = (*Gear)(nil)

// New opens the Gear on a data directory; its load units (launchpad docs/platform/performance.md section 2) are the
// tables, one data package each, opened at start-up unless the config makes them lazy.
func New(dataDir string, c gearkit.Config) (*Gear, *gearkit.Units, error) {
	units := gearkit.NewUnits(c)
	s, err := units.Data(dataDir, Manifest)
	if err != nil {
		return nil, nil, err
	}
	if err := units.Start(); err != nil {
		return nil, nil, err
	}
	return &Gear{now: time.Now, tables: s}, units, nil
}

func Open(dataDir string, c gearkit.Config) (http.Handler, error) {
	g, _, err := New(dataDir, c)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

type requestError struct {
	code   string
	detail string
}

func (e *requestError) Error() string { return e.detail }

func (g *Gear) LookupCodes(_ context.Context, req *gen.LookupRequest) (*gen.LookupCodesOK, error) {
	p, err := g.tables.Get(req.Table)
	switch {
	case errors.Is(err, datapack.ErrUnknown):
		return nil, &requestError{"refcodes.unknown_table", "no table " + req.Table}
	case err != nil:
		return nil, err
	case !p.HasIndex(req.Key):
		return nil, &requestError{"refcodes.unknown_key", "table " + req.Table + " has no key " + req.Key}
	}
	now := g.now()
	day := datapack.Day(req.Date.Or(now))
	out := &gen.LookupCodesOK{Table: req.Table, Version: p.Meta.Version, Stale: p.Stale(now), Results: make([]gen.LookupResult, len(req.Values))}
	for i, v := range req.Values {
		out.Results[i] = ops.Lookup(p, req.Key, day, v)
	}
	return out, nil
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	var p gearkit.Problem
	if re, ok := errors.AsType[*requestError](err); ok {
		p = gearkit.Problem{Status: http.StatusBadRequest, Code: re.code, Detail: re.detail}
	} else {
		p = gearkit.ProblemFor(ctx, err)
	}
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

func Handler(g *Gear) (http.Handler, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}
