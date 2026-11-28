$ErrorActionPreference = 'Stop'
$workspaceRoot = Split-Path -Parent $PSScriptRoot
. (Join-Path $workspaceRoot 'ops\go-env.ps1')
Push-Location $workspaceRoot
try {
    & go test ./internal/app -run 'TestRightbar|TestBrowser(Panel|Storage|Session)|TestDocument|TestTerminal' -count=1
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Pop-Location
}
