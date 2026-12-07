package data

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

// The ISO 639-3 Registration Authority (SIL International) publishes the code
// set and the retired codes with the date each retirement took effect; its
// terms allow use in products but name its site as the only distribution
// site (https://iso639-3.sil.org/code_tables/download_tables). Retirement
// reasons: C change, D duplicate, N non-existent, S split, M merge. The same
// page names "the annual update to the 639-3 code set", hence Updates P1Y.
var iso6393 = build.Recipe{
	License: "ISO 639-3 code tables, SIL International as the ISO 639-3 Registration Authority; provided by the project, not redistributed",
	Updates: "P1Y",
	Sources: func(time.Time) map[string]string {
		return map[string]string{
			"iso-639-3.tab":             "https://iso639-3.sil.org/sites/iso639-3/files/downloads/iso-639-3.tab",
			"iso-639-3_Retirements.tab": "https://iso639-3.sil.org/sites/iso639-3/files/downloads/iso-639-3_Retirements.tab",
		}
	},
	Build: buildISO6393,
}

func readTab(sources *os.Root, name string, header []string) ([][]string, error) {
	b, err := sources.ReadFile(name)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(b), "\ufeff"), "\r\n", "\n"), "\n")
	if got := strings.Split(lines[0], "\t"); strings.Join(got, "|") != strings.Join(header, "|") {
		return nil, fmt.Errorf("%s: header %q, want %q", name, got, header)
	}
	var out [][]string
	for i, l := range lines[1:] {
		if l == "" {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != len(header) {
			return nil, fmt.Errorf("%s line %d: %d fields, want %d", name, i+2, len(f), len(header))
		}
		out = append(out, f)
	}
	return out, nil
}

func buildISO6393(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	codes, err := readTab(sources, "iso-639-3.tab",
		[]string{"Id", "Part2b", "Part2t", "Part1", "Scope", "Language_Type", "Ref_Name", "Comment"})
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	retired, err := readTab(sources, "iso-639-3_Retirements.tab",
		[]string{"Id", "Ref_Name", "Ret_Reason", "Change_To", "Ret_Remedy", "Effective"})
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	var rows []datapack.Row
	for _, c := range codes {
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
			"id": c[0], "part2b": c[1], "part2t": c[2], "part1": c[3], "scope": c[4], "type": c[5], "name": c[6], "comment": c[7],
		}})
	}
	for _, r := range retired {
		d, err := time.Parse(time.DateOnly, r[5])
		if err != nil {
			return datapack.Meta{}, nil, fmt.Errorf("retirement of %s: %w", r[0], err)
		}
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.Day(d), Values: map[string]string{
			"id": r[0], "name": r[1], "retired_reason": r[2], "change_to": r[3], "remedy": r[4],
		}})
	}
	return datapack.Meta{}, rows, nil
}
