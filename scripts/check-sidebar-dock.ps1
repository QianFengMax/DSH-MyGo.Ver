$ErrorActionPreference = 'Stop'
. (Join-Path (Split-Path -Parent $PSScriptRoot) 'ops\go-env.ps1')
& go test . -run 'TestRightbar|TestBrowser(Panel|Storage|Session)|TestDocument|TestTerminal' -count=1
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
