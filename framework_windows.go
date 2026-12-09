package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	framework10 = `SOFTWARE\Microsoft\.NETFramework\Policy\v1.0`
	ndp         = `SOFTWARE\Microsoft\NET Framework Setup\NDP\`
)

// Each group describes one installation. In particular, Full supersedes Client,
// and the deprecated v4.0 compatibility key is not an installed framework.
func frameworkVersions(read func(string) string) []string {
	var versions []string
	for _, paths := range [][]string{
		{framework10, framework10 + `\3705`},
		{ndp + "v1.1.4322"},
		{ndp + "v2.0.50727"},
		{ndp + "v3.0", ndp + `v3.0\Setup`},
		{ndp + "v3.5"},
		{ndp + `v4\Full`, ndp + `v4\Client`},
	} {
		for _, path := range paths {
			if version := read(path); version != "" {
				versions = append(versions, version)
				break
			}
		}
	}
	return versions
}

func readFrameworkVersion(path string) string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE|registry.WOW64_32KEY)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
		}
		return ""
	}
	defer key.Close()
	return frameworkVersion(path, key)
}

type registryValues interface {
	GetStringValue(string) (string, uint32, error)
	GetIntegerValue(string) (uint64, uint32, error)
}

func frameworkVersion(path string, key registryValues) string {
	switch path {
	case framework10:
		buildRange, _, _ := key.GetStringValue("3705")
		if buildRange == "3321-3705" {
			return "1.0.3705"
		}
		return ""
	case framework10 + `\3705`:
		install, _, _ := key.GetStringValue("Install")
		if install == "1" {
			return "1.0.3705"
		}
		return ""
	}

	marker := "Install"
	if path == ndp+`v3.0\Setup` {
		marker = "InstallSuccess"
	}
	install, _, err := key.GetIntegerValue(marker)
	if path == ndp+`v4\Full` && (install == 1 || errors.Is(err, registry.ErrNotExist)) {
		release, _, _ := key.GetIntegerValue("Release")
		if version := frameworkReleaseVersion(release); version != "" {
			return version
		}
	}
	if err != nil || install != 1 {
		return ""
	}
	version, _, _ := key.GetStringValue("Version")
	version = strings.TrimSpace(version)
	if sp, _, err := key.GetIntegerValue("SP"); version != "" && err == nil && sp > 0 {
		return fmt.Sprintf("%s Service Pack %d", version, sp)
	}
	return version
}

func frameworkReleaseVersion(release uint64) string {
	switch {
	case release >= 533320:
		return "4.8.1"
	case release >= 528040:
		return "4.8"
	case release >= 461808:
		return "4.7.2"
	case release >= 461308:
		return "4.7.1"
	case release >= 460798:
		return "4.7"
	case release >= 394802:
		return "4.6.2"
	case release >= 394254:
		return "4.6.1"
	case release >= 393295:
		return "4.6"
	case release >= 379893:
		return "4.5.2"
	case release >= 378675:
		return "4.5.1"
	case release >= 378389:
		return "4.5"
	default:
		return ""
	}
}
