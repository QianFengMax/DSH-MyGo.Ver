# Check that the shared tree is buildable before ending an agent turn.
$ErrorActionPreference = 'Stop'
$workspaceRoot = Split-Path -Parent $PSScriptRoot
. (Join-Path $PSScriptRoot 'go-env.ps1')
Push-Location $workspaceRoot
try {
    $files = @()
    $files += Get-ChildItem -Path (Join-Path $workspaceRoot '*.go') -File | ForEach-Object { $_.FullName }
    foreach ($directory in @('cmd', 'internal', 'packages', 'assets', 'testdata', 'tools', 'scripts')) {
        $files += Get-ChildItem -Path (Join-Path $workspaceRoot $directory) -Recurse -Filter '*.go' -File |
            Where-Object { $_.FullName -notmatch '\\(node_modules|dist|\.cache|\.research)\\' } |
            ForEach-Object { $_.FullName }
    }
    # Reject empty/package-only stubs that previously broke the entire package.
    foreach ($file in $files) {
        if ((Get-Item -LiteralPath $file).Length -lt 30) {
            Write-Host "RED empty stub: $file" -ForegroundColor Red
            exit 1
        }
    }
    # Mojibake gate: writing a UTF-8 Go file through Set-Content/Add-Content/Out-File
    # re-encodes Chinese text (GBK round-trip) and silently breaks literals.
    $mojibake = Select-String -Path $files -Pattern '[\uFFFD]|\u9359|\u9428|\u95BF|\u95BC|\u947D|\u9227|\u951B|\u935C|\u9286|\u9287|\u93B4|\u934F|\u6D93' -Encoding utf8 -ErrorAction SilentlyContinue
    if ($mojibake) {
        Write-Host "RED mojibake (rebuild the file from a snapshot; never Set-Content a .go file):" -ForegroundColor Red
        $mojibake | Select-Object -First 8 | ForEach-Object { Write-Host "  $($_.Path):$($_.LineNumber)" }
        exit 1
    }
    if ($files.Count -gt 0) {
        # gofmt writes parse errors to stderr; capture both streams and the exit
        # code, otherwise a syntactically broken peer file still printed GREEN.
        # Windows caps a process command line near 32k characters, so pass the
        # tree in chunks instead of splatting every path at once.
        $fmt = @()
        for ($offset = 0; $offset -lt $files.Count; $offset += 150) {
            $end = [Math]::Min($offset + 149, $files.Count - 1)
            $chunk = @($files[$offset..$end])
            $out = & gofmt -l @chunk 2>&1
            $fmt += @($out)
            if ($LASTEXITCODE -ne 0) { break }
        }
        if ($fmt.Count -gt 0) {
            Write-Host "RED gofmt:" -ForegroundColor Red
            $fmt | Select-Object -First 12 | ForEach-Object { Write-Host "  $_" }
            exit 1
        }
    }
    $architecture = & go run ./tools/check-architecture 2>&1
    if ($LASTEXITCODE -ne 0) {
        $architecture | ForEach-Object { Write-Host "  $_" }
        exit 1
    }
    $architecture | ForEach-Object { Write-Host $_ }
    $build = & go build ./... 2>&1
    if ($LASTEXITCODE -ne 0) {
        Write-Host "RED build" -ForegroundColor Red
        $build | Select-Object -First 12 | ForEach-Object { Write-Host "  $_" }
        exit 1
    }
    Write-Host "GREEN build" -ForegroundColor Green
} finally {
    Pop-Location
}