package main

import (
	"fmt"
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/refcodes"
)

var version = "dev"

func main() {
	dir, args, err := dataDir(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	g, err := refcodes.New(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	srv, err := refcodes.Server(g)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "refcodes", Version: version, Manifest: refcodes.Manifest, Handler: srv,
	}, args, os.Stdout, os.Stderr))
}

// dataDir takes --data DIR, the directory the supervisor installed the data
// packages in, out of the arguments gearkit parses.
func dataDir(args []string) (string, []string, error) {
	dir := ""
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--data" {
			if i+1 == len(args) {
				return "", nil, fmt.Errorf("--data needs a directory")
			}
			dir = args[i+1]
			i++
			continue
		}
		rest = append(rest, args[i])
	}
	return dir, rest, nil
}
