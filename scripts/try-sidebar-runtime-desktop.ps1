param(
    [string]$Runtime = 'E:\DSH-Tauri-data\dependencies\dsh-0.2.1-rc.5-41234040595',
    [string]$Evidence
)
$ErrorActionPreference = 'Stop'
$demoWorkspace = Split-Path -Parent $PSScriptRoot
& (Join-Path $demoWorkspace 'ops\build-lock.ps1') -Resource gui -Owner lead -TimeoutSeconds 60 -ScriptBlock {
    $demoArguments = @('--runtime', $Runtime)
    if ($Evidence) { $demoArguments += @('--evidence', $Evidence) }
    & node (Join-Path $PSScriptRoot 'try-sidebar-runtime-desktop.mjs') @demoArguments
    if ($LASTEXITCODE -ne 0) { throw "Native live demonstration failed with exit code $LASTEXITCODE" }
}
