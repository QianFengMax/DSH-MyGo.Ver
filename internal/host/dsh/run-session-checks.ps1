param(
    [string]$RuntimeRoot = $env:DSH_MYGO_RUNTIME_ROOT,
    [string]$Run = 'TestSessionForkAndSearchRequestValidation|TestInstalledSDKSession(OperationsConnectionHistory|SearchContextCancellation|ForkAndSearch)$',
    [switch]$NodeTests
)
$ErrorActionPreference = 'Stop'
$workspaceRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..\..\..'))
. (Join-Path $workspaceRoot 'ops\go-env.ps1')
Push-Location $workspaceRoot
try {
    & gofmt -w internal/host/dsh/session.go internal/host/dsh/dsh.go internal/host/dsh/session_operations_test.go
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    & node --check internal/host/dsh/session_operations.mjs
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    & node --check internal/host/dsh/bridge.mjs
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    & node --check internal/host/dsh/administration.mjs
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    if ($RuntimeRoot) { $env:DSH_MYGO_RUNTIME_ROOT = $RuntimeRoot }
    if ($NodeTests) {
        if ($RuntimeRoot) { $env:DSH_RUNTIME_ROOT = $RuntimeRoot }
        $testFiles = @(Get-ChildItem internal/host/dsh/*.test.mjs | ForEach-Object { $_.FullName })
        & node --test --test-isolation=none @testFiles
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    }
    & go test ./internal/host/dsh -run $Run -count=1 -v
    exit $LASTEXITCODE
} finally {
    Pop-Location
}
