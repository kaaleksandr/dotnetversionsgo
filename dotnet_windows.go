package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/blang/semver/v4"
)

func dotnetInstallDirs() []string {
	candidates := []string{os.Getenv("DOTNET_INSTALL_DIR"), os.Getenv("DOTNET_ROOT")}
	candidates = append(candidates, filepath.SplitList(os.Getenv("PATH"))...)
	for _, name := range []string{"ProgramFiles", "ProgramW6432", "ProgramFiles(x86)"} {
		if base := os.Getenv(name); base != "" {
			root := filepath.Join(base, "dotnet")
			candidates = append(candidates, root, filepath.Join(root, "x64"))
		}
	}

	var roots []string
	seen := make(map[string]bool)
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		root, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		key := strings.ToLower(root)
		if seen[key] {
			continue
		}
		host, err := os.Stat(filepath.Join(root, "dotnet.exe"))
		if err == nil && host.Mode().IsRegular() {
			seen[key] = true
			roots = append(roots, root)
		}
	}
	return roots
}

func versionDirs(path string) []string {
	entries, _ := os.ReadDir(path)
	var versions []string
	for _, entry := range entries {
		name := entry.Name()
		if _, err := semver.Make(name); err != nil {
			continue
		}
		info, err := os.Stat(filepath.Join(path, name))
		if err == nil && info.IsDir() {
			versions = append(versions, name)
		}
	}
	return versions
}

func writeCoreVersions(w io.Writer, roots []string) {
	for _, root := range roots {
		sdk := filepath.Join(root, "sdk")
		for _, version := range versionDirs(sdk) {
			fmt.Fprintf(w, "[SDK] %s [%s]\n", version, filepath.Join(sdk, version))
		}
	}
	for _, root := range roots {
		shared := filepath.Join(root, "shared")
		frameworks, _ := os.ReadDir(shared)
		for _, framework := range frameworks {
			path := filepath.Join(shared, framework.Name())
			for _, version := range versionDirs(path) {
				fmt.Fprintf(w, "[%s] %s [%s]\n", framework.Name(), version, path)
			}
		}
	}
}
