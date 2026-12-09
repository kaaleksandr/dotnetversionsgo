@echo off
setlocal DisableDelayedExpansion
pushd "%~dp0" || exit /b 1

set "projectVersion=dev"
for /f "eol=: delims=" %%T in ('git describe --tags --exact-match HEAD 2^>nul') do set "projectVersion=%%T"
setlocal EnableDelayedExpansion
if "!GITHUB_REF_TYPE!"=="tag" (
    git describe --tags --exact-match --match "!GITHUB_REF_NAME!" HEAD >nul || goto :failed
    set "projectVersion=!GITHUB_REF_NAME!"
)
if "!projectVersion:~0,8!"=="version_" (
    set "projectVersion=!projectVersion:~8!"
    set "projectVersion=!projectVersion:_=.!"
)
if not exist bin mkdir bin || goto :failed
>bin\VERSION echo(!projectVersion!|| goto :failed

set "GOOS=windows"
call :build 386 x86 || goto :failed
call :build amd64 x64 || goto :failed
call :build arm64 arm64 || goto :failed

go tool dist list | findstr /x /c:"windows/arm" >nul
if errorlevel 1 (
    echo Skipping Windows ARM32 because this Go toolchain does not list windows/arm.
) else (
    call :build arm arm || goto :failed
)

popd
exit /b 0

:build
set "GOARCH=%~1"
echo Building bin\%~2\dotnetversionsgo.exe
go build -ldflags "-s -w -X main.version=!projectVersion!" -o "bin\%~2\dotnetversionsgo.exe" .
exit /b %errorlevel%

:failed
popd
exit /b 1
