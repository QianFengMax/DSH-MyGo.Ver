# Snapshots the application package before a canonical build: the encoding incident
# (GBK round-trip through Set-Content) destroyed desktop.go's Chinese text and
# the only recoverable copy was an older snapshot plus a field list mined from
# the corrupt file. Keep the newest 10 application snapshots.
$ErrorActionPreference = 'Stop'
$workspaceRoot = Split-Path -Parent $PSScriptRoot
$snapshots = Join-Path $workspaceRoot '.research\snapshots'
New-Item -ItemType Directory -Force -Path $snapshots | Out-Null
$dest = Join-Path $snapshots ("app-" + (Get-Date -Format 'yyyyMMdd-HHmmss'))
New-Item -ItemType Directory -Force -Path $dest | Out-Null
Copy-Item -Path (Join-Path $workspaceRoot 'internal\app\*.go') -Destination $dest -Force
Get-ChildItem -Path $snapshots -Directory -Filter 'app-*' |
    Sort-Object Name -Descending | Select-Object -Skip 10 |
    ForEach-Object { Remove-Item -LiteralPath $_.FullName -Recurse -Force }
"snapshot: $dest"
