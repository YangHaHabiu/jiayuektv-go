@echo off
setlocal EnableExtensions DisableDelayedExpansion

pushd "%~dp0"
if errorlevel 1 exit /b 1

set "KTV_BINARY=ktv-server.exe"
if not exist "%KTV_BINARY%" set "KTV_BINARY=build\ktv-server.exe"
if not exist "%KTV_BINARY%" (
    echo KTV server executable not found. Put ktv-server.exe next to this script or in build\. 1>&2
    popd
    exit /b 1
)

if not defined PORT set "PORT=8086"
if not defined DATA_DIR set "DATA_DIR=%CD%\data"
if not defined MV_DIR set "MV_DIR=%CD%\mv"
if not defined MV_NET_DIR set "MV_NET_DIR=%CD%\mv-net"
if not defined SINGER_DIR set "SINGER_DIR=%CD%\singer"
if not defined WEB_DIR if exist "web\index.html" set "WEB_DIR=%CD%\web"
if not defined WEB_DIR set "WEB_DIR=%CD%\build\web"
if not exist "%WEB_DIR%\index.html" (
    echo KTV web resources not found. Put web\ next to this script or in build\. 1>&2
    popd
    exit /b 1
)

echo KTV admin: http://localhost:%PORT%/admin/
".\%KTV_BINARY%"
set "KTV_EXIT=%ERRORLEVEL%"

popd
exit /b %KTV_EXIT%
