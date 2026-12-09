package main

import (
	"slices"
	"testing"

	"golang.org/x/sys/windows/registry"
)

type testRegistryValues map[string]any

func (v testRegistryValues) GetStringValue(name string) (string, uint32, error) {
	if value, ok := v[name].(string); ok {
		return value, registry.SZ, nil
	}
	return "", 0, registry.ErrNotExist
}

func (v testRegistryValues) GetIntegerValue(name string) (uint64, uint32, error) {
	if value, ok := v[name].(int); ok {
		return uint64(value), registry.DWORD, nil
	}
	return 0, 0, registry.ErrNotExist
}

func TestFrameworkProfiles(t *testing.T) {
	installed := map[string]testRegistryValues{
		ndp + `v3.0\Setup`:  {"InstallSuccess": 1, "Version": "3.0.4506"},
		ndp + `v4.0\Client`: {"Install": 1, "Version": "4.0.0.0"},
		ndp + `v4\Full`:     {"Version": "4.8.09221", "Release": 533325},
		ndp + `v4\Client`:   {"Install": 1, "Version": "4.0.30319"},
	}
	read := func(path string) string { return frameworkVersion(path, installed[path]) }
	if got, want := frameworkVersions(read), []string{"3.0.4506", "4.8.1"}; !slices.Equal(got, want) {
		t.Errorf("with Full installed, got %v, want %v", got, want)
	}
	delete(installed, ndp+`v4\Full`)
	if got, want := frameworkVersions(read), []string{"3.0.4506", "4.0.30319"}; !slices.Equal(got, want) {
		t.Errorf("with Client only, got %v, want %v", got, want)
	}
}

func TestFrameworkInstallMarkers(t *testing.T) {
	for _, tt := range []struct {
		path   string
		values testRegistryValues
		want   string
	}{
		{framework10, testRegistryValues{"3705": "3321-3705"}, "1.0.3705"},
		{ndp + "v3.5", testRegistryValues{"Install": 0, "Version": "3.5"}, ""},
		{ndp + "v3.5", testRegistryValues{"Install": 1, "Version": "3.5"}, "3.5"},
		{ndp + "v3.5", testRegistryValues{"Install": 1, "Version": "3.5", "SP": 1}, "3.5 Service Pack 1"},
	} {
		if got := frameworkVersion(tt.path, tt.values); got != tt.want {
			t.Errorf("%s %v: got %q, want %q", tt.path, tt.values, got, tt.want)
		}
	}
}

func TestFrameworkReleaseVersion(t *testing.T) {
	for release, want := range map[uint64]string{
		378388: "", 378389: "4.5", 528049: "4.8", 533319: "4.8",
		533320: "4.8.1", 533325: "4.8.1",
	} {
		if got := frameworkReleaseVersion(release); got != want {
			t.Errorf("release %d: got %q, want %q", release, got, want)
		}
	}
}
