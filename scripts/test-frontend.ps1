$ErrorActionPreference = "Stop"

$env:PATHEXT = ".COM;.EXE;.BAT;.CMD;.VBS;.VBE;.JS;.JSE;.WSF;.WSH;.MSC;.PY;.PYW;.CPL"

Push-Location frontend
try {
    npm.cmd run lint
    npm.cmd run build
}
finally {
    Pop-Location
}
