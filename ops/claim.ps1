# Peer block claims: atomic, filesystem-based coordination for sibling agents
# that share this workspace but are not each other's subagents.
#
#   .\ops\claim.cmd -List
#   .\ops\claim.cmd -Block sidebar -Owner agent-sidebar -Task "侧栏字号对齐"
#   .\ops\claim.cmd -Block sidebar -Owner agent-sidebar -Done
#   .\ops\claim.cmd -Block sidebar -Owner agent-sidebar -Release
param(
    [string]$Block,
    [string]$Owner,
    [string]$Task = '',
    [switch]$Done,
    [switch]$Release,
    [switch]$List
)

$ErrorActionPreference = 'Stop'
$workspaceRoot = Split-Path -Parent $PSScriptRoot
$claimRoot = Join-Path $workspaceRoot '.research\claims'
New-Item -ItemType Directory -Force -Path $claimRoot | Out-Null

function Get-Claim {
    param([string]$Name)
    $file = Join-Path $claimRoot "$Name.json"
    if (-not (Test-Path -LiteralPath $file)) { return $null }
    try { return Get-Content -LiteralPath $file -Raw -Encoding UTF8 | ConvertFrom-Json } catch { return $null }
}

function Remove-Claim {
    param([string]$Name)
    Remove-Item -LiteralPath (Join-Path $claimRoot "$Name.json") -Force -ErrorAction SilentlyContinue
}

function Test-OwnerAlive {
    param($Claim)
    if ($null -eq $Claim) { return $false }
    if ($Claim.Pid -and (Get-Process -Id $Claim.Pid -ErrorAction SilentlyContinue)) { return $true }
    # A claim shell usually exits right after writing its claim, so a recent
    # claim stays valid even though its PID is gone; only old ones are stale.
    if ($Claim.Started) {
        try {
            $started = [datetime]::Parse($Claim.Started, [Globalization.CultureInfo]::InvariantCulture, [Globalization.DateTimeStyles]::RoundtripKind)
            if (((Get-Date) - $started).TotalMinutes -lt 30) { return $true }
        } catch { }
    }
    return $false
}

if ($List) {
    $files = Get-ChildItem -LiteralPath $claimRoot -Filter '*.json' -ErrorAction SilentlyContinue
    if (-not $files) { 'no claims'; return }
    $rows = foreach ($file in $files) {
        $block = [IO.Path]::GetFileNameWithoutExtension($file.Name)
        $claim = Get-Claim $block
        if ($null -eq $claim) {
            # A claim written with broken text (encoding) is unusable: report it
            # so the owner or lead can clear it with -Release.
            [pscustomobject]@{ Block = $block; Owner = '(unreadable)'; Task = ''; Since = ''; State = 'stale' }
            continue
        }
        $alive = if (Test-OwnerAlive $claim) { 'alive' } else { 'stale' }
        [pscustomobject]@{
            Block = $block
            Owner = $claim.Owner
            Task  = $claim.Task
            Since = $claim.Started
            State = $alive
        }
    }
    $rows | Format-Table -AutoSize
    return
}

if (-not $Block) { throw 'pass -Block <name> (see ops/blocks.md), or -List' }
if (-not $Owner) { throw 'pass -Owner <agent name>' }
$file = Join-Path $claimRoot "$Block.json"

if ($Release -or $Done) {
    $claim = Get-Claim $Block
    if ($null -eq $claim) { "free: $Block"; return }
    if ($claim.Owner -ne $Owner) { throw "block $Block is claimed by $($claim.Owner); only that owner may release it" }
    Remove-Item -LiteralPath $file -Force
    if ($Done) {
        # Finished claims leave a note so the integrator (lead) knows to review.
        $doneDir = Join-Path $claimRoot 'done'
        New-Item -ItemType Directory -Force -Path $doneDir | Out-Null
        [pscustomobject]@{
            Block = $Block; Owner = $Owner; Task = $claim.Task
            ClaimedAt = $claim.Started; FinishedAt = (Get-Date).ToString('o')
        } | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $doneDir "$Block.json") -Encoding UTF8
        "done: $Block (left a note for the integrator)"
        return
    }
    "released: $Block"
    return
}

# Claim: the exclusive create of <block>.json wins; a stale claim from a dead
# process is taken over.
try {
    $stream = [IO.File]::Open($file, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write)
    try {
        [pscustomobject]@{
            Owner = $Owner; Pid = $PID; Task = $Task; Started = (Get-Date).ToString('o')
        # UTF-8 with BOM: Windows PowerShell 5.1 otherwise reads the claim as
        # ANSI and mangles non-ASCII task text, breaking every later -List.
        } | ConvertTo-Json | ForEach-Object { $bytes = (New-Object System.Text.UTF8Encoding($true)).GetBytes($_); $stream.Write($bytes, 0, $bytes.Length) }
    } finally {
        $stream.Dispose()
    }
    "claimed: $Block by $Owner"
} catch [IO.IOException] {
    $claim = Get-Claim $Block
    if ($null -eq $claim) {
        # An unreadable claim (broken text from an older wrapper) cannot be
        # attributed: clear it so the block does not stay locked forever.
        Remove-Item -LiteralPath $file -Force -ErrorAction SilentlyContinue
        throw "block $Block had an unreadable claim; it was cleared, run the claim again"
    }
    if (-not (Test-OwnerAlive $claim)) {
        Remove-Item -LiteralPath $file -Force -ErrorAction SilentlyContinue
        throw "stale claim by $($claim.Owner) was cleared; run the claim again"
    }
    throw "block $Block is already claimed by $($claim.Owner) since $($claim.Started) (task: $($claim.Task))"
}
