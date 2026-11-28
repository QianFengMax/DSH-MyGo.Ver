$ErrorActionPreference = 'Stop'
$base = 'E:\mygo-desktop-dsh'

# 1) desktop state
$f = Join-Path $base 'internal\app\desktop.go'
$t = [IO.File]::ReadAllText($f, [Text.Encoding]::UTF8)
if (-not $t.Contains('completedSessions')) {
    $t = $t.Replace("	showArchived                             bool", "	showArchived                             bool`n	completedSessions, failedSessions        map[string]bool")
}
[IO.File]::WriteAllText($f, $t, (New-Object Text.UTF8Encoding($false)))

# 2) runtime status marks
$f = Join-Path $base 'internal\app\runtime.go'
$t = [IO.File]::ReadAllText($f, [Text.Encoding]::UTF8)
$oldStart = @'
	case "turn/start":
		a.running[id] = true
	case "turn/end":
		delete(a.running, id)
		delete(a.pending, id)
	case "error":
		delete(a.running, id)
		delete(a.pending, id)
'@
$newStart = @'
	case "turn/start":
		a.running[id] = true
		if a.completedSessions != nil {
			delete(a.completedSessions, id)
			delete(a.failedSessions, id)
		}
	case "turn/end":
		delete(a.running, id)
		delete(a.pending, id)
		// A turn that ends while the user is looking elsewhere is unread.
		if id != "" && id != a.sessionID {
			if a.completedSessions == nil {
				a.completedSessions = map[string]bool{}
				a.failedSessions = map[string]bool{}
			}
			a.completedSessions[id] = true
		}
	case "error":
		delete(a.running, id)
		delete(a.pending, id)
		if id != "" && id != a.sessionID {
			if a.failedSessions == nil {
				a.completedSessions = map[string]bool{}
				a.failedSessions = map[string]bool{}
			}
			a.failedSessions[id] = true
		}
'@
if ($t.Contains($oldStart)) { $t = $t.Replace($oldStart, $newStart); Write-Output 'runtime patched' } else { Write-Output 'runtime anchor missing' }
[IO.File]::WriteAllText($f, $t, (New-Object Text.UTF8Encoding($false)))

# 3) sidebar dots
$f = Join-Path $base 'internal\app\official_sidebar.go'
$t = [IO.File]::ReadAllText($f, [Text.Encoding]::UTF8)
$anchor = '			} else if pinned {'
$dots = @'
			} else if a.failedSessions[session.ID] {
				ui.Box(c).Size(6, 6).Radius(3).Background(c.Theme().Danger)
			} else if a.completedSessions[session.ID] {
				ui.Box(c).Size(6, 6).Radius(3).Background(ui.Hex("#3ddc84"))
			} else if pinned {
'@
if ($t.Contains($anchor)) { $t = $t.Replace($anchor, $dots); Write-Output 'sidebar patched' } else { Write-Output 'sidebar anchor missing' }
[IO.File]::WriteAllText($f, $t, (New-Object Text.UTF8Encoding($false)))
Write-Output 'done'
