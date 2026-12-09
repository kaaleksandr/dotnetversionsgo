package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDotnetInstallDirs(t *testing.T) {
	base := t.TempDir()
	pathRoot := filepath.Join(base, "Path;With Semicolon")
	nativePF := filepath.Join(base, "Program Files")
	x86PF := filepath.Join(base, "Program Files (x86)")
	roots := []string{
		filepath.Join(base, "Install"),
		filepath.Join(base, "Root"),
		pathRoot,
		filepath.Join(x86PF, "dotnet"),
		filepath.Join(nativePF, "dotnet"),
		filepath.Join(nativePF, "dotnet", "x64"),
	}
	for _, root := range roots {
		if err := os.MkdirAll(root, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "dotnet.exe"), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	fake := filepath.Join(base, "NoHost")
	if err := os.MkdirAll(filepath.Join(fake, "dotnet.exe"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOTNET_INSTALL_DIR", roots[0])
	t.Setenv("DOTNET_ROOT", roots[1])
	t.Setenv("PATH", strings.Join([]string{
		"", fake, filepath.Join(base, "bad?name"), "\"" + pathRoot + "\"",
		strings.ToUpper(roots[0]) + string(filepath.Separator),
	}, string(os.PathListSeparator)))
	// A 32-bit process sees the x86 directory in ProgramFiles.
	t.Setenv("ProgramFiles", x86PF)
	t.Setenv("ProgramW6432", nativePF)
	t.Setenv("ProgramFiles(x86)", x86PF)

	if got := dotnetInstallDirs(); !slices.Equal(got, roots) {
		t.Errorf("dotnetInstallDirs() = %q, want %q", got, roots)
	}
}

func TestWriteCoreVersions(t *testing.T) {
	root := t.TempDir()
	sdk := filepath.Join(root, "sdk")
	framework := filepath.Join(root, "shared", "Microsoft.NETCore.App")
	for _, path := range []string{
		filepath.Join(sdk, "8.0.100-preview.1"),
		filepath.Join(framework, "8.0.0"),
		filepath.Join(framework, "logs"),
	} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{filepath.Join(sdk, "9.0.100"), filepath.Join(framework, "9.0.0")} {
		if err := os.WriteFile(path, nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	var output strings.Builder
	writeCoreVersions(&output, []string{root})
	want := fmt.Sprintf("[SDK] 8.0.100-preview.1 [%s]\n[Microsoft.NETCore.App] 8.0.0 [%s]\n",
		filepath.Join(sdk, "8.0.100-preview.1"), framework)
	if got := output.String(); got != want {
		t.Errorf("writeCoreVersions() output:\n%swant:\n%s", got, want)
	}
}
