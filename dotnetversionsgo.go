//go:build windows

package main

import (
	"flag"
	"fmt"
	"os"
)

func banner() {
	fmt.Printf(`
    _   _ _____ _____                      _
    | \ | | ____|_   _| __   _____ _ __ ___(_) ___  _ __  ___
    |  \| |  _|   | |   \ \ / / _ \ '__/ __| |/ _ \| '_ \/ __|
   _| |\  | |___  | |    \ V /  __/ |  \__ \ | (_) | | | \__ \
  (_)_| \_|_____| |_|     \_/ \___|_|  |___/_|\___/|_| |_|___/ ver. %s

`, version)
}

func main() {
	noBanner := flag.Bool("nobanner", false, "Hide the banner")
	batch := flag.Bool("batch", false, "Hide section headings and exit without waiting for Enter")
	flag.Parse()

	if !*noBanner {
		banner()
	}
	if !*batch {
		fmt.Println("Currently installed .NET Framework versions:")
	}
	for _, version := range frameworkVersions(readFrameworkVersion) {
		fmt.Println(version)
	}

	if !*batch {
		fmt.Println("\nCurrently installed .NET SDKs and runtimes:")
	}
	writeCoreVersions(os.Stdout, dotnetInstallDirs())

	if !*batch {
		fmt.Println()
		fmt.Scanln()
	}
}
