@echo off
setlocal
pushd "%~dp0" || exit /b 1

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
go build -ldflags "-s -w" -o "bin\%~2\dotnetversionsgo.exe" .
exit /b %errorlevel%

:failed
popd
exit /b 1
