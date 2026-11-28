# Serialized build and GUI-acceptance lock for parallel agents.
#
# The workspace has exactly one canonical build (dist\) and one GUI instance
# (single-instance lock, live.sock). Both are shared resources: acquire the
# matching lock before using them, release it when done.
#
#   . .\ops\go-env.ps1
#   .\ops\build-lock.ps1 -Resource build -Owner agent-sidebar -ScriptBlock { ... }
#   .\ops\build-lock.ps1 -Resource gui   -Owner lead          -ScriptBlock { node scripts\test-admin-desktop.mjs ... }
#   .\ops\build-lock.ps1 -Status
#   .\ops\build-lock.ps1 -Resource build -Owner agent-sidebar -Release
param(
    [Parameter(Mandatory = $false)]
    [ValidateSet('build', 'gui')]
    [string]$Resource = 'build',
    [string]$Owner = 'unknown',
    [int]$TimeoutSeconds = 1800,
    [scriptblock]$ScriptBlock,
    [ValidateSet('none', 'canonical-build', 'full-test', 'gui-accept')]
    [string]$Preset = 'none',
    [switch]$Release,
    [switch]$Status
)

$ErrorActionPreference = 'Stop'
$workspaceRoot = Split-Path -Parent $PSScriptRoot
. (Join-Path $PSScriptRoot 'go-env.ps1')
$lockRoot = Join-Path $workspaceRoot '.research\locks'
New-Item -ItemType Directory -Force -Path $lockRoot | Out-Null
$lockPath = Join-Path $lockRoot "$Resource.lock"

function Get-LockInfo {
    if (-not (Test-Path -LiteralPath $lockPath)) { return $null }
    $ownerFile = Join-Path $lockPath 'owner.json'
    if (-not (Test-Path -LiteralPath $ownerFile)) { return [pscustomobject]@{ Owner = '?'; Pid = 0; Started = $null } }
    try { return Get-Content -LiteralPath $ownerFile -Raw | ConvertFrom-Json } catch { return [pscustomobject]@{ Owner = '?'; Pid = 0; Started = $null } }
}

function Test-LockStale {
    param($Info)
    if ($null -eq $Info) { return $true }
    if ($Info.Pid -and (Get-Process -Id $Info.Pid -ErrorAction SilentlyContinue)) {
        # A live process still holds it.
        return $false
    }
    return $true
}

if ($Status) {
    $info = Get-LockInfo
    if ($null -eq $info) { "free: $Resource" } else { "held: $Resource by $($info.Owner) (pid $($info.Pid), since $($info.Started))" }
    return
}

if ($Release) {
    $info = Get-LockInfo
    if ($null -eq $info) { "free: $Resource"; return }
    if ($info.Owner -ne $Owner -and $Owner -ne 'lead') {
        throw "lock $Resource is held by $($info.Owner); only its owner or lead may release it"
    }
    Remove-Item -LiteralPath $lockPath -Recurse -Force
    "released: $Resource"
    return
}

$deadline = (Get-Date).AddSeconds($TimeoutSeconds)
while ($true) {
    try {
        # Directory creation is atomic on NTFS: exactly one caller wins.
        New-Item -ItemType Directory -Path $lockPath -ErrorAction Stop | Out-Null
        [pscustomobject]@{ Owner = $Owner; Pid = $PID; Started = (Get-Date).ToString('o') } |
            ConvertTo-Json | Set-Content -LiteralPath (Join-Path $lockPath 'owner.json')
        break
    } catch {
        $info = Get-LockInfo
        if (Test-LockStale $info) {
            try { Remove-Item -LiteralPath $lockPath -Recurse -Force -ErrorAction Stop; continue } catch { }
        }
        if ((Get-Date) -gt $deadline) { throw "timed out waiting for $Resource lock held by $($info.Owner)" }
        Start-Sleep -Seconds 3
    }
}

try {
    "acquired: $Resource by $Owner"
    $effective = $ScriptBlock
    $builtIn = $null -eq $effective
    if ($builtIn) {
        switch ($Preset) {
            'canonical-build' {
                $effective = {
                    # Snapshot the app package first: the encoding incident left no
                    # recoverable copy newer than the last snapshot.
                    & (Join-Path (Split-Path -Parent $PSScriptRoot) 'ops\snapshot.ps1')
                    $exe = Invoke-MyGoBuild -Canonical -Automation
                    "built: $exe"
                    & go test ./... -count=1
                    if ($LASTEXITCODE -ne 0) { throw "go test failed with exit code $LASTEXITCODE" }
                }
            }
            'full-test' {
                $effective = {
                    & go test ./... -count=1
                    if ($LASTEXITCODE -ne 0) { throw "go test failed with exit code $LASTEXITCODE" }
                }
            }
            'gui-accept' {
                $effective = {
                    & node scripts\test-admin-desktop.mjs `
                        'E:\DSH-Tauri-data\dependencies\dsh-0.2.1-rc.5-41234040595' `
                        '.research/windows-probe/mygo-automation.exe' `
                        'dist\DSH-MyGo-automation.exe' all
                    if ($LASTEXITCODE -ne 0) { throw "Native GUI acceptance failed with exit code $LASTEXITCODE" }
                }
            }
        }
    }
    if ($null -ne $effective) {
        if ($builtIn) {
            Push-Location $workspaceRoot
            try { & $effective } finally { Pop-Location }
        } else {
            & $effective
        }
    }
} finally {
    Remove-Item -LiteralPath $lockPath -Recurse -Force -ErrorAction SilentlyContinue
    "released: $Resource"
}
