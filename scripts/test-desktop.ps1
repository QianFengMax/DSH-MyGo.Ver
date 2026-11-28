param(
    [Parameter(Mandatory)] [string] $RuntimeRoot,
    [Parameter(Mandatory)] [string] $AutomationTool,
    [string] $Node = 'node',
    [string] $App
)

$ErrorActionPreference = 'Stop'
$driverArgs = @((Join-Path $PSScriptRoot 'test-desktop.mjs'), $RuntimeRoot, $AutomationTool)
if ($App) { $driverArgs += $App }
& $Node @driverArgs
exit $LASTEXITCODE
