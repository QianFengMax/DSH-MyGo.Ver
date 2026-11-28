$ErrorActionPreference = 'Stop'
$base = 'E:\mygo-desktop-dsh'
$f = Join-Path $base 'internal\app\desktop.go'
if (Test-Path $f) { $target = $f } else {
    $target = Get-ChildItem -LiteralPath (Join-Path $base 'internal\app') -Filter '*.go' | Where-Object {
        (Get-Content -LiteralPath $_.FullName -Raw) -match 'func \(a \*desktop\) openSession\('
    } | Select-Object -First 1 -ExpandProperty FullName
}
if (-not $target) { Write-Output 'openSession not found'; exit 0 }
$t = [IO.File]::ReadAllText($target, [Text.Encoding]::UTF8)
$marker = 'func (a *desktop) openSession('
$idx = $t.IndexOf($marker)
if ($idx -lt 0) { Write-Output 'marker missing'; exit 0 }
$brace = $t.IndexOf('{', $idx)
if ($brace -lt 0) { Write-Output 'brace missing'; exit 0 }
$clear = @'

	// Opening a session consumes its unread completion/failure mark.
	if a.completedSessions != nil {
		delete(a.completedSessions, sessionID)
		delete(a.failedSessions, sessionID)
	}
'@
if ($t.Contains('Opening a session consumes')) { Write-Output 'already patched'; exit 0 }
$t = $t.Insert($brace + 1, $clear)
[IO.File]::WriteAllText($target, $t, (New-Object Text.UTF8Encoding($false)))
Write-Output ('patched ' + $target)
