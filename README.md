# dotnetversionsgo

A standalone Windows command-line tool that lists installed .NET Framework versions, .NET SDKs and shared runtimes. The executable runs without a .NET installation.

## Usage

Run the executable to list versions. Press Enter to close it.

```powershell
.\dotnetversionsgo.exe
```

For scripts, combine `-batch` to skip section headings and the pause with `-nobanner` to suppress the banner.

```powershell
.\dotnetversionsgo.exe -batch -nobanner
```

The tool reads .NET Framework versions from the 32-bit Windows registry view. For .NET Framework 4.5 and later, it uses the `Release` value to identify the product version. [Microsoft's registry reference](https://learn.microsoft.com/en-us/dotnet/framework/install/how-to-determine-which-versions-are-installed)

SDK and runtime entries include their installation paths. The tool looks for `dotnet.exe` in `DOTNET_INSTALL_DIR`, `DOTNET_ROOT`, directories on `PATH`, and the standard .NET directories under Program Files, including x86 and side-by-side x64 installations.

![Demo](demo.png)

## Build and test

From the project directory on Windows, run these commands with Go 1.21.1 or later.

```powershell
go test ./...
go build -o dotnetversionsgo.exe .
```

Run `.\make.cmd` to build x86, x64 and ARM64 executables under `bin\<architecture>\`. The script also builds ARM32 when the Go toolchain supports it.

The script writes the version to `bin\VERSION` and embeds it in each executable. It uses a tag pointing directly to the current commit (`version_0_4` becomes `0.4`). Untagged commits and direct `go build` builds display `dev`.

## Releases

GitHub Actions runs the Windows tests and builds the executables on pushes and pull requests. To publish a release, push a new tag pointing to the commit you want to ship. This example tags the current commit using the project's naming convention.

```powershell
git tag version_0_4 HEAD
git push origin refs/tags/version_0_4
```

After the tagged build passes, the workflow publishes one executable per architecture under [GitHub Releases](https://github.com/kaaleksandr/dotnetversionsgo/releases). Choose the file ending in `-x86.exe`, `-x64.exe` or `-arm64.exe` for your Windows system.

## License

This project uses the [Apache License 2.0](LICENSE).

## Acknowledgments

Inspired by [DotNetVersions](https://github.com/jmalarcon/DotNetVersions).
