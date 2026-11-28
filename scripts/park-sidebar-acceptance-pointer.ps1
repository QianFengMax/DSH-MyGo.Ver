param([int]$TargetProcessId, [switch]$Verify, [int]$ExpectedX, [int]$ExpectedY, [switch]$Restore, [int]$RestoreX, [int]$RestoreY)
$ErrorActionPreference = 'Stop'
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class SidebarAcceptancePointer {
    [StructLayout(LayoutKind.Sequential)] public struct Point { public int X, Y; }
    [StructLayout(LayoutKind.Sequential)] public struct Rect { public int Left, Top, Right, Bottom; }
    [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
    [DllImport("user32.dll")] public static extern bool GetCursorPos(out Point p);
    [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out Rect r);
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] public static extern int GetSystemMetrics(int n);
}
'@
[SidebarAcceptancePointer]::SetProcessDPIAware() | Out-Null
if ($Restore) {
    $owned = New-Object SidebarAcceptancePointer+Point
    [SidebarAcceptancePointer]::GetCursorPos([ref]$owned) | Out-Null
    $restored = $false
    if ($owned.X -eq $ExpectedX -and $owned.Y -eq $ExpectedY) { $restored = [SidebarAcceptancePointer]::SetCursorPos($RestoreX, $RestoreY) }
    @{ restored = $restored; expectedX = $ExpectedX; expectedY = $ExpectedY } | ConvertTo-Json -Compress
    return
}
# Reacquire foreground in the same process that parks the cursor.
# Verify must observe external focus changes instead of repairing them.
if (-not $Verify) {
    . (Join-Path $PSScriptRoot 'activate-sidebar-acceptance-window.ps1') -TargetProcessId $TargetProcessId | Out-Null
}
$handle = (Get-Process -Id $TargetProcessId).MainWindowHandle
if ($handle -eq [IntPtr]::Zero -or [SidebarAcceptancePointer]::GetForegroundWindow() -ne $handle) { throw 'Native drag target is not the foreground window' }
$point = New-Object SidebarAcceptancePointer+Point
if (-not [SidebarAcceptancePointer]::GetCursorPos([ref]$point)) { throw 'GetCursorPos failed' }
$beforeX = $point.X; $beforeY = $point.Y
if ($Verify) {
    if ($point.X -ne $ExpectedX -or $point.Y -ne $ExpectedY) { throw "Physical cursor changed during synthetic drag: expected $ExpectedX,$ExpectedY actual $($point.X),$($point.Y)" }
} else {
    $rect = New-Object SidebarAcceptancePointer+Rect
    if (-not [SidebarAcceptancePointer]::GetWindowRect($handle, [ref]$rect)) { throw 'GetWindowRect failed' }
    if ($point.X -ge $rect.Left -and $point.X -lt $rect.Right -and $point.Y -ge $rect.Top -and $point.Y -lt $rect.Bottom) {
        $left = [SidebarAcceptancePointer]::GetSystemMetrics(76)
        $top = [SidebarAcceptancePointer]::GetSystemMetrics(77)
        $right = $left + [SidebarAcceptancePointer]::GetSystemMetrics(78) - 1
        $bottom = $top + [SidebarAcceptancePointer]::GetSystemMetrics(79) - 1
        $chosen = $null
        foreach ($candidate in @(@($left,$bottom),@($right,$bottom),@($left,$top),@($right,$top))) {
            if ($candidate[0] -lt $rect.Left -or $candidate[0] -ge $rect.Right -or $candidate[1] -lt $rect.Top -or $candidate[1] -ge $rect.Bottom) { $chosen = $candidate; break }
        }
        if ($null -eq $chosen) { throw 'No desktop point outside the target window; synthetic pointer requires an isolated desktop margin' }
        if (-not [SidebarAcceptancePointer]::SetCursorPos($chosen[0], $chosen[1])) { throw 'SetCursorPos failed' }
        [SidebarAcceptancePointer]::GetCursorPos([ref]$point) | Out-Null
        if ($point.X -ne $chosen[0] -or $point.Y -ne $chosen[1]) { throw 'Physical cursor did not reach the isolation point' }
    }
}
@{ targetProcessId = $TargetProcessId; beforeX = $beforeX; beforeY = $beforeY; x = $point.X; y = $point.Y; verified = [bool]$Verify } | ConvertTo-Json -Compress
