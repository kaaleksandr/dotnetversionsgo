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

## License

This project uses the [MIT License](LICENSE).

## Acknowledgments

Inspired by [DotNetVersions](https://github.com/jmalarcon/DotNetVersions).
