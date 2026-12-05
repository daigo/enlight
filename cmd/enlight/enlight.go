package main

import (
	"flag"
	"fmt"

	"github.com/daigo/enlight/v2/osl"
)

var (
	buildstamp = "unknown"
	githash    = "unknown"
)

func main() {
	version := flag.Bool("version", false, "print the build time and Git commit")
	flag.Parse()
	if *version {
		fmt.Printf("enlight (built %s, commit %s)\n", buildstamp, githash)
		return
	}

	m := osl.PTYPE_EMPTY
	fmt.Print(m)
}
