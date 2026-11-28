$ErrorActionPreference = 'Stop'
$base = 'E:\mygo-desktop-dsh'
$f = Join-Path $base 'internal\app\official_sidebar.go'
$t = [IO.File]::ReadAllText($f, [Text.Encoding]::UTF8)

$oldHover = @'
				if sessionActionButton(c, "archive-outline", "归档会话") {
					a.existsOrInitSessionState()
					a.archivedSessions[session.ID] = !archived
				}
'@
$newHover = @'
				archiveIcon, archiveLabel := "archive-outline", "归档会话"
				if archived {
					archiveIcon, archiveLabel = "unarchive-outline", "取消归档"
				}
				if sessionActionButton(c, archiveIcon, archiveLabel) {
					a.existsOrInitSessionState()
					a.archivedSessions[session.ID] = !archived
				}
'@
if ($t.Contains($oldHover)) { $t = $t.Replace($oldHover, $newHover); Write-Output 'hover patched' } else { Write-Output 'hover anchor missing' }

$oldMenu = @'
			archiveLabel := "归档会话"
			if archived {
				archiveLabel = "取消归档"
			}
			if accountMenuItem(c, "archive-outline", archiveLabel).Clicked() {
'@
$newMenu = @'
			archiveLabel, archiveMenuItemIcon := "归档会话", "archive-outline"
			if archived {
				archiveLabel, archiveMenuItemIcon = "取消归档", "unarchive-outline"
			}
			if accountMenuItem(c, archiveMenuItemIcon, archiveLabel).Clicked() {
'@
if ($t.Contains($oldMenu)) { $t = $t.Replace($oldMenu, $newMenu); Write-Output 'menu patched' } else { Write-Output 'menu anchor missing' }

[IO.File]::WriteAllText($f, $t, (New-Object Text.UTF8Encoding($false)))
