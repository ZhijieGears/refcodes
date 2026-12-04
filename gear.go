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

func New(dataDir string) (*Gear, error) {
	s, err := datapack.Load(dataDir, Manifest)
	if err != nil {
		return nil, err
	}
	return &Gear{now: time.Now, tables: s}, nil
}

func Open(dataDir string) (http.Handler, error) {
	g, err := New(dataDir)
	if err != nil {
		return nil, err
	}
	return Server(g)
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
	day := datapack.Day(req.Date.Or(g.now()))
	out := &gen.LookupCodesOK{Table: req.Table, Version: p.Meta.Version, Results: make([]gen.LookupResult, len(req.Values))}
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

func Server(g *Gear) (*gen.Server, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}
