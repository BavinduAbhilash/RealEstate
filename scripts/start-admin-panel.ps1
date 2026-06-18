param(
    [int]$Port = 3002
)

$ErrorActionPreference = "Stop"

$env:PATHEXT = ".COM;.EXE;.BAT;.CMD;.VBS;.VBE;.JS;.JSE;.WSF;.WSH;.MSC;.PY;.PYW;.CPL"

Push-Location frontend/admin-panel
try {
    npm.cmd run dev -- --host 127.0.0.1 --port $Port
}
finally {
    Pop-Location
}
