#requires -Version 5.1
[CmdletBinding()]
param(
 [Parameter(Mandatory=$true)][string] $PayloadDir,
 [Parameter(Mandatory=$true)][string] $OutputPath
)
$ErrorActionPreference='Stop'
Set-StrictMode -Version 2.0

# Match installer.nsi's File /r /x build-audit.json exactly. Never follow a
# staged junction/symlink: its contents are not a stable, owned payload.
$payload=(Get-Item -LiteralPath $PayloadDir -Force).FullName
if (-not [IO.Directory]::Exists($payload)) { throw 'PayloadDir must be a directory.' }
$payload=$payload.TrimEnd('\')
# IsPathRooted alone also accepts drive-relative C:foo and root-relative \foo.
if ($OutputPath -notmatch '^(?:[A-Za-z]:[\\/]|\\\\[^\\]+\\[^\\]+\\)') {
 throw 'OutputPath must be absolute.'
}
$output=[IO.Path]::GetFullPath($OutputPath)
if ($output.StartsWith($payload+'\',[StringComparison]::OrdinalIgnoreCase)) {
 throw 'OutputPath must be outside PayloadDir so the include cannot enter the payload.'
}
if (([IO.File]::GetAttributes($payload) -band [IO.FileAttributes]::ReparsePoint) -ne 0) {
 throw 'PayloadDir must not be a reparse point.'
}
$files=New-Object 'System.Collections.Generic.List[string]'
$directories=New-Object 'System.Collections.Generic.List[string]'
$pending=New-Object 'System.Collections.Generic.Stack[string]'
$pending.Push($payload)
while ($pending.Count -gt 0) {
 $directory=$pending.Pop()
 foreach ($entry in [IO.Directory]::EnumerateFileSystemEntries($directory)) {
  $name=[IO.Path]::GetFileName($entry)
  if ($name.Equals('build-audit.json',[StringComparison]::OrdinalIgnoreCase)) { continue }
  # Forbid Win32 aliases, wildcards, alternate streams and script line breaks.
  if ($name -eq '.' -or $name -eq '..' -or $name -match '[<>:"/\\|?*\x00-\x1f]' -or $name -match '[. ]$') {
   throw "Unsafe payload path component: $entry"
  }
  if ($name -match '^(?i:CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(?:\.|$)') {
   throw "Reserved Win32 payload path: $entry"
  }
  $attributes=[IO.File]::GetAttributes($entry)
  if (($attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) {
   throw "Reparse points are not supported in the staged payload: $entry"
  }
  $relative=$entry.Substring($payload.Length+1)
  if (($attributes -band [IO.FileAttributes]::Directory) -ne 0) {
   $directories.Add($relative)
   $pending.Push($entry)
  } else {
   if ($relative.Equals('Uninstall.exe',[StringComparison]::OrdinalIgnoreCase)) {
    throw 'The staged payload must not contain the generated Uninstall.exe.'
   }
   $files.Add($relative)
  }
 }
}
$files.Sort([StringComparer]::OrdinalIgnoreCase)
# A runtime register avoids BOTH runtime $variable expansion and compile-time
# ${define}/$%environment% expansion (doubling $ alone does not protect the
# latter on all NSIS versions). Register names R0..R9 have a fixed length.
function ConvertTo-NsisOwnedPath([string] $RelativePath) {
 return $RelativePath.Replace('$','$R9').Replace('"','$\"')
}
$lines=New-Object 'System.Collections.Generic.List[string]'
$lines.Add('; Generated from the staged PAYLOAD_DIR; do not edit.')
$lines.Add('; Only exact owned files are deleted; RMDir never recurses.')
$lines.Add('!macro UninstallOwnedFiles')
$lines.Add(' Push $R8')
$lines.Add(' Push $R9')
$lines.Add(' IntFmt $R9 "%c" 36')
# Group direct children so every Delete is guarded against a user replacing
# any containing directory with a junction after installation.
$ownedFiles=@($files.ToArray())+@('Uninstall.exe')
$groupId=0
foreach ($group in @($ownedFiles | Group-Object { [IO.Path]::GetDirectoryName($_) })) {
 $base='$INSTDIR'
 if ($group.Name) { $base+='\'+(ConvertTo-NsisOwnedPath $group.Name) }
 $lines.Add(' Push "'+$base+'"')
 $lines.Add(' Call un.IsOwnedDirectorySafe')
 $lines.Add(' Pop $R8')
 $lines.Add(' StrCmp $R8 "1" 0 owned_files_done_'+$groupId)
 $lines.Add(' ClearErrors')
 foreach ($relative in $group.Group) {
  $escaped=ConvertTo-NsisOwnedPath $relative
  $lines.Add(' Delete "$INSTDIR\'+$escaped+'"')
 }
 $lines.Add(' IfErrors 0 +3')
 $lines.Add(' DetailPrint "Could not remove owned files. Stage: $InstallStep. Directory: '+$base+'"')
 $lines.Add(' SetErrorLevel 1')
 $lines.Add(' owned_files_done_'+$groupId+':')
 $groupId++
}
# Depth first, including empty directories from File /r. Failed RMDir is
# expected when any unknown file remains. Never recurse or follow a junction.
$orderedDirectories=@($directories | Sort-Object @{Expression={($_ -split '\\').Count};Descending=$true}, @{Expression={$_};Descending=$true})
foreach ($relative in @($orderedDirectories)+@('')) {
 $base='$INSTDIR'
 if ($relative) { $base+='\'+(ConvertTo-NsisOwnedPath $relative) }
 $lines.Add(' Push "'+$base+'"')
 $lines.Add(' Call un.IsOwnedDirectorySafe')
 $lines.Add(' Pop $R8')
 $lines.Add(' StrCmp $R8 "1" 0 +2')
 $lines.Add(' RMDir "'+$base+'"')
}
$lines.Add(' Pop $R9')
$lines.Add(' Pop $R8')
$lines.Add('!macroend')
# BOM lets NSIS identify Unicode names even when the caller omits INPUTCHARSET.
[IO.File]::WriteAllLines($output,$lines,(New-Object Text.UTF8Encoding($true)))
[pscustomobject]@{Include=$output;Payload=$payload;OwnedFiles=$files.Count+1;OwnedDirectories=$directories.Count+1}
