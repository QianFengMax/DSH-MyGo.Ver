param(
    [string]$RuntimeRoot = $env:DSH_MYGO_RUNTIME_ROOT,
    [string]$Run = 'TestSessionForkAndSearchRequestValidation|TestInstalledSDKSession(OperationsConnectionHistory|SearchContextCancellation|ForkAndSearch)$',
    [switch]$NodeTests
)
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot '..\..\ops\go-env.ps1')
Set-Location (Join-Path $PSScriptRoot '..\..')
& gofmt -w internal/dsh/session.go internal/dsh/dsh.go internal/dsh/session_operations_test.go
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& node --check internal/dsh/session_operations.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& node --check internal/dsh/bridge.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& node --check internal/dsh/administration.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if ($RuntimeRoot) { $env:DSH_MYGO_RUNTIME_ROOT = $RuntimeRoot }
if ($NodeTests) {
    if ($RuntimeRoot) { $env:DSH_RUNTIME_ROOT = $RuntimeRoot }
    $testFiles = @(Get-ChildItem internal/dsh/*.test.mjs | ForEach-Object { $_.FullName })
    & node --test --test-isolation=none @testFiles
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
& go test ./internal/dsh -run $Run -count=1 -v
exit $LASTEXITCODE
