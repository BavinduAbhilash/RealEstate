$ErrorActionPreference = "Stop"

$env:PATHEXT = ".COM;.EXE;.BAT;.CMD;.VBS;.VBE;.JS;.JSE;.WSF;.WSH;.MSC;.PY;.PYW;.CPL"

$apps = @(
    "frontend",
    "frontend/admin-panel"
)

foreach ($app in $apps) {
    Write-Host "Checking $app"
    Push-Location $app
    try {
        npm.cmd run lint
        npm.cmd run build
    }
    finally {
        Pop-Location
    }
}
