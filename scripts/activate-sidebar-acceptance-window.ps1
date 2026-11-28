param([int]$TargetProcessId, [long]$TargetWindowHandle)
$ErrorActionPreference = 'Stop'
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class SidebarAcceptanceActivation {
    [DllImport("kernel32.dll")] public static extern uint GetCurrentThreadId();
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint processId);
    [DllImport("user32.dll")] public static extern bool AttachThreadInput(uint from, uint to, bool attach);
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
    [DllImport("user32.dll")] public static extern bool BringWindowToTop(IntPtr h);
    [DllImport("user32.dll")] public static extern IntPtr SetFocus(IntPtr h);
    [DllImport("user32.dll")] public static extern bool IsIconic(IntPtr h);
    [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int command);
    [DllImport("dwmapi.dll")] public static extern int DwmFlush();
    public static bool Activate(IntPtr target) {
        uint ignored;
        uint current = GetCurrentThreadId();
        uint foreground = GetWindowThreadProcessId(GetForegroundWindow(), out ignored);
        uint targetThread = GetWindowThreadProcessId(target, out ignored);
        bool joinedForeground = foreground != 0 && foreground != current && AttachThreadInput(current, foreground, true);
        bool joinedTarget = targetThread != current && targetThread != foreground && AttachThreadInput(current, targetThread, true);
        try {
            if (IsIconic(target)) ShowWindow(target, 9);
            BringWindowToTop(target);
            SetForegroundWindow(target);
            SetFocus(target);
            DwmFlush();
            return GetForegroundWindow() == target;
        } finally {
            if (joinedTarget) AttachThreadInput(current, targetThread, false);
            if (joinedForeground) AttachThreadInput(current, foreground, false);
        }
    }
}
'@
$sidebarHandle = if ($TargetWindowHandle) { [IntPtr]::new($TargetWindowHandle) } else { (Get-Process -Id $TargetProcessId).MainWindowHandle }
$sidebarPreviousForeground = [SidebarAcceptanceActivation]::GetForegroundWindow()
if ($sidebarHandle -eq [IntPtr]::Zero) { throw 'Target process has no main window' }
$sidebarActivated = [SidebarAcceptanceActivation]::Activate($sidebarHandle)
$sidebarForeground = [SidebarAcceptanceActivation]::GetForegroundWindow()
@{ processId = $TargetProcessId; targetHwnd = $sidebarHandle.ToInt64(); foregroundHwnd = $sidebarForeground.ToInt64(); previousForegroundHwnd = $sidebarPreviousForeground.ToInt64(); activated = $sidebarActivated } | ConvertTo-Json -Compress
if (-not $sidebarActivated) { throw 'Windows did not activate the target acceptance window' }
