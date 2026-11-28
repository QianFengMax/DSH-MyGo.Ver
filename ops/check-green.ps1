# 一行检查共享树是否可提交（绿线规则）。所有 agent 结束本轮前必须跑一次。
$ErrorActionPreference = 'Stop'
$workspaceRoot = Split-Path -Parent $PSScriptRoot
. (Join-Path $PSScriptRoot 'go-env.ps1')
Push-Location $workspaceRoot
try {
    $files = @()
    $files += Get-ChildItem -Path (Join-Path $workspaceRoot '*.go') -File | ForEach-Object { $_.FullName }
    $files += Get-ChildItem -Path (Join-Path $workspaceRoot 'internal') -Recurse -Filter '*.go' -File |
        Where-Object { $_.FullName -notmatch '\\.research\\' } | ForEach-Object { $_.FullName }
    # 0 字节 / 只有 package 行的占位文件曾让整包不编译（marquee.go 事故）。
    foreach ($file in $files) {
        if ((Get-Item -LiteralPath $file).Length -lt 30) {
            Write-Host "RED empty stub: $file" -ForegroundColor Red
            exit 1
        }
    }
    # Mojibake gate: writing a UTF-8 Go file through Set-Content/Add-Content/Out-File
    # re-encodes Chinese text (GBK round-trip) and silently breaks literals.
    $mojibake = Select-String -Path $files -Pattern '[\uFFFD]|鍙|鐨|閿|閼|鑽|鈧|锛|鍜|銆|銇|鎴|鍏|涓' -Encoding utf8 -ErrorAction SilentlyContinue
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