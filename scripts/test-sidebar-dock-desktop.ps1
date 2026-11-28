param(
    [string]$Runtime = 'E:\DSH-Tauri-data\dependencies\dsh-0.2.1-rc.5-41234040595',
    [switch]$LayoutOnly,
    [string]$Evidence,
    [switch]$CompositedScreenshots,
    [switch]$FloatToBottom
)
$ErrorActionPreference = 'Stop'
$sidebarWorkspace = Split-Path -Parent $PSScriptRoot
& (Join-Path $sidebarWorkspace 'ops\build-lock.ps1') -Resource gui -Owner lead -ScriptBlock {
    $sidebarArguments = @('--runtime', $Runtime)
    if ($LayoutOnly) {
        $sidebarArguments += '--layout-only'
        if (-not $Evidence) { $Evidence = '.research/sidebar-layout-evidence' }
    }
    if ($Evidence) { $sidebarArguments += @('--evidence', $Evidence) }
    if ($CompositedScreenshots) { $sidebarArguments += '--composited-screenshots' }
    if ($FloatToBottom) { $sidebarArguments += '--float-to-bottom' }
    & node (Join-Path $PSScriptRoot 'test-sidebar-dock-desktop.mjs') @sidebarArguments
    if ($LASTEXITCODE -ne 0) { throw "Native sidebar acceptance failed with exit code $LASTEXITCODE" }
}
