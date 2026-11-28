param(
    [string]$Runtime = 'E:\DSH-Tauri-data\dependencies\dsh-0.2.1-rc.5-41234040595',
    [string]$App,
    [string]$Driver,
    [string]$Evidence,
    [switch]$SelfCheck
)
$ErrorActionPreference = 'Stop'
$browserWorkspace = Split-Path -Parent $PSScriptRoot
$browserScript = Join-Path $PSScriptRoot 'test-sidebar-browser-desktop.mjs'
$browserArguments = @('--runtime', $Runtime)
if ($App) { $browserArguments += @('--app', $App) }
if ($Driver) { $browserArguments += @('--driver', $Driver) }
if ($Evidence) { $browserArguments += @('--evidence', $Evidence) }
if ($SelfCheck) { $browserArguments += '--self-check' }
$browserRun = {
    Push-Location $browserWorkspace
    try {
        & node $browserScript @browserArguments
        if ($LASTEXITCODE -ne 0) { throw "Browser continuation failed with exit code $LASTEXITCODE" }
    } finally {
        Pop-Location
    }
}
if ($SelfCheck) {
    # Loopback fixture protocol only: no app, WebView, driver or GUI lock.
    & $browserRun
} else {
    & (Join-Path $browserWorkspace 'ops\build-lock.ps1') -Resource gui -Owner lead -ScriptBlock $browserRun
}
