package refcodes

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/refcodes/data"
)

func dataDir(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	for _, args := range [][]string{
		{"build", "iso639-2", filepath.Join("tests", "data", "iso639-2"), dir},
		{"build", "iso639-3", filepath.Join("tests", "data", "iso639-3"), dir},
		{"build", "dbip-country-lite", filepath.Join("tests", "data", "dbip-country-lite"), dir},
		{"csv", "iso3166-1", filepath.Join("tests", "data", "iso3166-1.csv"), dir},
	} {
		if err := build.Run(Manifest, data.Recipes, args, io.Discard); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	return dir
}

func testServer(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	g, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	g.now = func() time.Time { return time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC) }
	srv, err := Server(g)
	if err != nil {
		t.Fatal(err)
	}
	h := gearkit.Mux(gearkit.Gear{Name: "refcodes", Version: "test", Manifest: Manifest, Handler: srv},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s
}

func post(t *testing.T, url string, body any) (int, string, []byte) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out
}

func TestCasesOverHTTP(t *testing.T) {
	s := testServer(t, dataDir(t))
	raw, err := os.ReadFile(filepath.Join("tests", "cases", "lookup.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Cases []map[string]any `json:"cases"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	for _, c := range f.Cases {
		req := map[string]any{}
		params, _ := c["params"].(map[string]any)
		for k, v := range params {
			req[k] = v
		}
		req["values"] = []any{c["value"]}
		code, _, body := post(t, s.URL+"/codes/lookup", req)
		if code != 200 {
			t.Fatalf("%v: status %d %s", req, code, body)
		}
		var got struct {
			Table, Version string
			Results        []map[string]any
		}
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		want := map[string]any{}
		for k, v := range c {
			if k != "params" && k != "value" {
				want[k] = v
			}
		}
		if got.Table != req["table"] || got.Version == "" || !reflect.DeepEqual(got.Results[0], want) {
			t.Errorf("%v:\n got  %s %s %v\n want %v", req, got.Table, got.Version, got.Results[0], want)
		}
	}
}

func TestBatchKeepsOrder(t *testing.T) {
	s := testServer(t, dataDir(t))
	code, _, body := post(t, s.URL+"/codes/lookup", map[string]any{
		"table": "iso639-2", "key": "alpha2", "values": []string{"fr", "zz", "mo"},
	})
	var got struct{ Results []struct{ Status string } }
	_ = json.Unmarshal(body, &got)
	if code != 200 || len(got.Results) != 3 || got.Results[0].Status != "valid" ||
		got.Results[1].Status != "unknown" || got.Results[2].Status != "withdrawn" {
		t.Fatalf("%d %s", code, body)
	}
}

func TestRejectedRequests(t *testing.T) {
	s := testServer(t, dataDir(t))
	missing := testServer(t, t.TempDir())
	ok := map[string]any{"table": "iso639-2", "key": "alpha3", "values": []string{"fre"}}
	with := func(k string, v any) map[string]any {
		m := map[string]any{}
		for a, b := range ok {
			m[a] = b
		}
		m[k] = v
		return m
	}
	cases := []struct {
		name   string
		server *httptest.Server
		body   any
		status int
		code   string
	}{
		{"unknown table", s, with("table", "nope"), 400, "refcodes.unknown_table"},
		{"unknown key", s, with("key", "numeric"), 400, "refcodes.unknown_key"},
		{"package not installed", missing, ok, 503, gearkit.CodeDataMissing},
		{"no values", s, with("values", []string{}), 400, gearkit.CodeInvalidRequest},
		{"too many", s, with("values", make([]string, 1001)), 400, gearkit.CodeInvalidRequest},
		{"bad date", s, with("date", "2026-13-01"), 400, gearkit.CodeInvalidRequest},
		{"not json", s, "{", 400, gearkit.CodeInvalidRequest},
	}
	for _, c := range cases {
		code, ct, body := post(t, c.server.URL+"/codes/lookup", c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != c.status || ct != "application/problem+json" || p["code"] != c.code || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
}

func TestManifest(t *testing.T) {
	s := testServer(t, dataDir(t))
	resp, err := http.Get(s.URL + "/manifest")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	if !bytes.Equal(b, Manifest) || !strings.Contains(string(b), "lookupCodes:") {
		t.Fatalf("manifest: %s", b)
	}
}
