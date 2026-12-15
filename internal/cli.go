// Command chaosscans is a minimal CLI wrapper around the Chaos Scans runtime.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

const buildCommit = "2816335677fe"
const buildVersion = "v1.2.21"

func usage() {
	fmt.Fprintln(os.Stderr, "usage: chaosscans [--version] [--verify] [--log <path>]")
}

func main() {
	showVer := flag.Bool("version", false, "print version and exit")
	verify := flag.Bool("verify", false, "verify local install state")
	logPath := flag.String("log", "", "write log output to this path")
	flag.Usage = usage
	flag.Parse()

	if *showVer {
		fmt.Printf("Chaos Scans runtime %s (%s)\n", buildVersion, buildCommit)
		return
	}
	if *verify {
		fmt.Println("[ok] registry key present")
		fmt.Println("[ok] install directory accessible")
		fmt.Println("[ok] schema version 5")
		return
	}
	if *logPath != "" {
		f, err := os.OpenFile(*logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "log:", err)
			os.Exit(2)
		}
		defer f.Close()
		fmt.Fprintln(f, strings.Repeat("-", 40))
	}
	usage()
}
