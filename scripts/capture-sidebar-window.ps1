param([int]$TargetProcessId, [string]$Output)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class SidebarScreenCapture {
    [StructLayout(LayoutKind.Sequential)]
    public struct Rect { public int Left, Top, Right, Bottom; }
    [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
    [StructLayout(LayoutKind.Sequential)] public struct Point { public int X, Y; }
    [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr h, out Rect r);
    [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr h, ref Point p);
    [DllImport("user32.dll")] public static extern bool IsIconic(IntPtr h);
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
}
'@
[void][SidebarScreenCapture]::SetProcessDPIAware()
$target = Get-Process -Id $TargetProcessId
$handle = $target.MainWindowHandle
if ($handle -eq [IntPtr]::Zero) { throw 'Target has no native window' }
if ([SidebarScreenCapture]::IsIconic($handle)) { throw 'Target window is minimized' }
$rect = New-Object SidebarScreenCapture+Rect
if (-not [SidebarScreenCapture]::GetClientRect($handle, [ref]$rect)) { throw 'GetClientRect failed' }
$point = New-Object SidebarScreenCapture+Point
if (-not [SidebarScreenCapture]::ClientToScreen($handle, [ref]$point)) { throw 'ClientToScreen failed' }
$width = $rect.Right - $rect.Left
$height = $rect.Bottom - $rect.Top
if ($width -le 0 -or $height -le 0) { throw 'Target window has empty bounds' }
$bitmap = [System.Drawing.Bitmap]::new($width, $height)
$graphics = [System.Drawing.Graphics]::FromImage($bitmap)
try {
    . (Join-Path $PSScriptRoot 'activate-sidebar-acceptance-window.ps1') -TargetProcessId $TargetProcessId
    $foreground = [SidebarScreenCapture]::GetForegroundWindow()
    if ($foreground -ne $handle) {
        [uint32]$foregroundProcess = 0
        [void][SidebarScreenCapture]::GetWindowThreadProcessId($foreground, [ref]$foregroundProcess)
        throw "Target window is not in the foreground; expected PID $TargetProcessId HWND $handle, actual PID $foregroundProcess HWND $foreground; refusing desktop capture"
    }
    $graphics.CopyFromScreen($point.X, $point.Y, 0, 0, $bitmap.Size, [System.Drawing.CopyPixelOperation]::SourceCopy)
    if ([SidebarScreenCapture]::GetForegroundWindow() -ne $handle) { throw 'Foreground changed during capture; refusing to save' }
    $bitmap.Save($Output, [System.Drawing.Imaging.ImageFormat]::Png)
    @{ processId = $TargetProcessId; x = $point.X; y = $point.Y; width = $width; height = $height; output = $Output } | ConvertTo-Json -Compress
} finally {
    $graphics.Dispose()
    $bitmap.Dispose()
}
