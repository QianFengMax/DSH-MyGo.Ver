# Encoding guard: fails when a source file was rewritten by a lossy encoder.
# A PowerShell 5.1 Get-Content/Set-Content round trip decodes UTF-8 as GBK and
# re-encodes it, leaving this class of mojibake behind. Use the edit/write tools
# or [IO.File]::WriteAllText($path, $text, [Text.UTF8Encoding]::new($false)).
#   powershell.exe -NoProfile -ExecutionPolicy Bypass -File ops\check-encoding.ps1
param([string]$Root = (Split-Path -Parent $PSScriptRoot))

$ErrorActionPreference = 'Stop'
$patterns = @(
    ([string][char]0x9515 + [char]0x51FA), # 鍧? / 鍚?
    ([char]0x93C2 + [char]0x8B69),         # 锛?
    ([char]0x95CD + [char]0x8B63),         # 閾?
    ([char]0x9370 + [char]0x5BFF),         # 鑰?
    ([char]0x516D + [char]0x8DDF)          # 六?
)
$extensions = @('.go', '.md', '.mjs', '.ps1')
$excludedDirs = @('\\\.research\\', '\\\.cache\\', '\\\.pnpm-store\\', '\\\.tmpaudit[^\\]*\\', '\\\.temp\\', '\\\.tmp\\', '\\\.gocache\\', '\\\.gomodcache\\', '\\\.gotmp\\', '\\third_party\\', '\\node_modules\\', '\\dist\\', '\\\.recover\\')
function Get-EncodingSourceFiles([string]$Directory) {
    foreach ($entry in Get-ChildItem -LiteralPath $Directory -ErrorAction SilentlyContinue) {
        $path = $entry.FullName
        if ($entry.PSIsContainer) { $path += [IO.Path]::DirectorySeparatorChar }
        $excluded = $false
        foreach ($pattern in $excludedDirs) {
            if ($path -match $pattern) { $excluded = $true; break }
        }
        if ($excluded) { continue }
        if ($entry.PSIsContainer) {
            # Prune excluded trees before descending, rather than enumerating
            # millions of cache/dependency files and filtering them afterwards.
            if (-not ($entry.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
                Get-EncodingSourceFiles $entry.FullName
            }
        } elseif ($extensions -contains $entry.Extension.ToLowerInvariant()) {
            $entry
        }
    }
}
$files = @(Get-EncodingSourceFiles $Root)
$bad = New-Object System.Collections.ArrayList
foreach ($file in $files) {
    try {
        $bytes = [IO.File]::ReadAllBytes($file.FullName)
    } catch [System.IO.FileNotFoundException] {
        # A concurrent agent deleted or renamed the file between listing and reading.
        continue
    } catch [System.IO.IOException] {
        continue
    }
    if ($bytes.Length -gt 4 -and $bytes[0] -eq 0xFF -and $bytes[1] -eq 0xFE) {
        [void]$bad.Add("$($file.FullName): UTF-16 encoded source")
        continue
    }
    $text = [Text.Encoding]::UTF8.GetString($bytes)
    if ($text.Contains([string][char]0xFFFD)) {
        [void]$bad.Add("$($file.FullName): invalid UTF-8 byte sequence")
        continue
    }
    foreach ($pattern in $patterns) {
        if ($text.Contains($pattern)) { [void]$bad.Add("$($file.FullName): mojibake pattern $pattern"); break }
    }
    if ($file.Extension -eq '.go' -and $bytes.Length -ge 3 -and $bytes[0] -eq 0xEF -and $bytes[1] -eq 0xBB -and $bytes[2] -eq 0xBF) {
        [void]$bad.Add("$($file.FullName): .go file carries a UTF-8 BOM (gofmt/compiler reject it)")
    }
}
if ($bad.Count -eq 0) { 'ENCODING OK'; exit 0 }
$bad | ForEach-Object { Write-Output "BAD $_" }
Write-Output "encoding check failed: $($bad.Count) file(s). Restore from a baseline snapshot, do not rewrite them with PowerShell."
exit 1
