package main

import (
	"fmt"
	"os"
	"strings"

	uritemplate "github.com/RodimusGPT/uritemplate-t3"
	"github.com/RodimusGPT/uritemplate-t3/pkg/expand"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Printf("uritemplate %s\n", uritemplate.Version())
		return
	}
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: uritemplate --version | <template> [key=value ...]")
		os.Exit(1)
	}

	template := os.Args[1]
	vars := make(map[string]string, len(os.Args)-2)
	for _, arg := range os.Args[2:] {
		idx := strings.IndexByte(arg, '=')
		if idx <= 0 {
			fmt.Fprintf(os.Stderr, "invalid variable argument %q: expected key=value\n", arg)
			os.Exit(1)
		}
		vars[arg[:idx]] = arg[idx+1:]
	}

	out, err := expand.Expand(template, vars)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(out)
}
