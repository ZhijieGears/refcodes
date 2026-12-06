package cases

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/refcodes/bench/dbip"
	"github.com/ZhijieGears/refcodes/bench/synthetic"
	"github.com/ZhijieGears/refcodes/internal/casejson"
)

type Source struct {
	File     string
	Select   func(c map[string]any) bool
	Generate func() []map[string]any
}

// The expected values come from outside the implementations (launchpad docs/platform/gears.md section 2.4): the
// synthetic table's construction, and DB-IP's own MMDB through tests/sources/dbip-mmdb. A reading part reads the
// whole table per case, so it takes one case.
var Sources = map[string]Source{
	"数据包的格式：读入":      {Generate: func() []map[string]any { return synthetic.Cases()[:1] }},
	"数据包的格式：按代码与日期查": {Generate: synthetic.Cases},
	"IP 归属地：读入":      {Generate: func() []map[string]any { return dbip.Cases()[:1] }},
	"IP 归属地：按地址查":    {Generate: dbip.Cases},
}

func Of(part string) (Source, error) {
	s, ok := Sources[part]
	if !ok {
		return Source{}, fmt.Errorf("no case source for part %q in bench/cases", part)
	}
	return s, nil
}

func (s Source) Read(part, root string) ([]map[string]any, []string, error) {
	var out []map[string]any
	var echo []string
	if s.File != "" {
		b, err := os.ReadFile(filepath.Join(root, "tests", "cases", s.File))
		if err != nil {
			return nil, nil, err
		}
		var f struct {
			Echo  []string         `json:"echo"`
			Cases []map[string]any `json:"cases"`
		}
		if err := casejson.Decode(b, &f); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", s.File, err)
		}
		echo = f.Echo
		for _, c := range f.Cases {
			if s.Select == nil || s.Select(c) {
				out = append(out, c)
			}
		}
	}
	if s.Generate != nil {
		out = append(out, s.Generate()...)
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("%s: no cases selected from the file %q and none generated", part, s.File)
	}
	return out, echo, nil
}
