#requires -Version 5.1
[CmdletBinding()]
param(
 [string]$SourceFile='',
 [string]$MakeNSIS='',
 [string]$OutputDir=''
)
$ErrorActionPreference='Stop'
Set-StrictMode -Version 2.0
$root=Split-Path -Parent $PSScriptRoot
if(-not $SourceFile){$SourceFile=Join-Path $root 'ops/installer.nsi'}
if(-not $MakeNSIS){$MakeNSIS=Join-Path $root '.cache/tools/Bin/makensis.exe'}
if(-not(Test-Path -LiteralPath $MakeNSIS -PathType Leaf)){throw 'Supply -MakeNSIS with NSIS 3 makensis.exe.'}
if(-not $OutputDir){$OutputDir=Join-Path $root ('.cache/nsis-shortcuts-'+[guid]::NewGuid().ToString('N'))}
$OutputDir=[IO.Path]::GetFullPath($OutputDir)
if($OutputDir -match '["$\r\n]'){throw 'OutputDir contains an NSIS metacharacter.'}
if(Test-Path -LiteralPath $OutputDir){throw 'OutputDir must be new: evidence is never overwritten.'}
New-Item -ItemType Directory -Path $OutputDir|Out-Null
$utf8=New-Object Text.UTF8Encoding($false)
$source=[IO.File]::ReadAllText($SourceFile)
$results=New-Object 'System.Collections.Generic.List[object]'
function Assert-Case([string]$name,[bool]$passed){
 $record=[ordered]@{case=$name;passed=$passed}
 $results.Add($record)
 $record|ConvertTo-Json -Compress|Add-Content -LiteralPath (Join-Path $OutputDir 'cases.jsonl') -Encoding UTF8
 if(-not $passed){throw ('Regression failed: '+$name)}
}
function Write-Utf8([string]$path,[string]$text){[IO.File]::WriteAllText($path,$text,$utf8)}
function Assert-FixturePath([string]$path){
 $absolute=[IO.Path]::GetFullPath($path)
 if(-not $absolute.StartsWith($OutputDir+'\',[StringComparison]::OrdinalIgnoreCase)){throw ('Outside fixture tree: '+$path)}
 return $absolute
}
function Compile-Fixture([string]$nsi,[string]$exe,[string]$log){
 & $MakeNSIS /INPUTCHARSET UTF8 /V2 '/DVERSION=shortcut-fixture' "/DPAYLOAD_DIR=$payload" "/DOUTPUT_FILE=$exe" "/DOWNED_FILES_INCLUDE=$ownedFilesInclude" $nsi 2>&1|ForEach-Object{$_.ToString()}|Set-Content -LiteralPath $log -Encoding UTF8
 $compileExit=$LASTEXITCODE
 Add-Content -LiteralPath $log -Value ('makensis exit='+$compileExit+'; source='+$nsi+'; output='+$exe) -Encoding UTF8
 if($compileExit -ne 0){throw ('NSIS compilation failed; see '+$log)}
}
function New-Case([string]$name){
 $caseRoot=Join-Path $OutputDir $name
 New-Item -ItemType Directory -Path (Join-Path $caseRoot 'desktop'),(Join-Path $caseRoot 'installed') -Force|Out-Null
 return [pscustomobject]@{root=$caseRoot;install=(Join-Path $caseRoot 'installed');desktop=(Join-Path $caseRoot 'desktop');link=(Join-Path $caseRoot 'desktop/DSH-MyGo.lnk');state=(Join-Path $caseRoot 'state.ini')}
}
function Invoke-Fixture([string]$exe,[string[]]$arguments){
 $exe=Assert-FixturePath $exe
 $launcher=Join-Path $OutputDir ('launch-'+[guid]::NewGuid().ToString('N')+'.ps1')
 $quotedArgs=@($arguments|ForEach-Object{"'"+$_.Replace("'","''")+"'"})
 $command="& '"+$exe.Replace("'","''")+"' "+[string]::Join(' ',$quotedArgs)+' | Out-Null'
 Write-Utf8 $launcher ($command+[Environment]::NewLine+'exit $LASTEXITCODE')
 $start=New-Object Diagnostics.ProcessStartInfo
 $start.FileName=Join-Path $env:WINDIR 'System32/WindowsPowerShell/v1.0/powershell.exe'
 $start.Arguments='-NoProfile -ExecutionPolicy Bypass -File "'+$launcher+'"'
 $start.UseShellExecute=$false
 $process=[Diagnostics.Process]::Start($start)
 if(-not $process.WaitForExit(20000)){
  # WMI is not required (it is unavailable in some confined test tokens).
  $ownedProcesses=@(Get-Process -Name 'isolated-shortcuts','Uninstall' -ErrorAction SilentlyContinue|Where-Object{$_.Path -and $_.Path.StartsWith($OutputDir+'\',[StringComparison]::OrdinalIgnoreCase)})
  foreach($ownedProcess in $ownedProcesses){Stop-Process -Id $ownedProcess.Id -Force -ErrorAction SilentlyContinue}
  Stop-Process -Id $process.Id -Force -ErrorAction SilentlyContinue
  throw ('Isolated NSIS fixture timed out after 20 seconds; launcher PID '+$process.Id)
 }
 [ordered]@{file=$exe;arguments=$arguments;exitCode=$process.ExitCode}|ConvertTo-Json -Compress|Add-Content -LiteralPath (Join-Path $OutputDir 'processes.jsonl') -Encoding UTF8
 return $process.ExitCode
}
function Install-Fixture($case,[string[]]$options=@()){
 return Invoke-Fixture $fixtureExe (@('/S')+$options+@('/D='+$case.install))
}
function Uninstall-Fixture($case){
 # Like NSIS's normal temporary copy, run outside the owned installation tree.
 # An explicit local copy and _? keep both execution and waiting in this fixture.
 $runner=Join-Path $case.root 'fixture-uninstall.exe'
 Copy-Item -LiteralPath (Assert-FixturePath (Join-Path $case.install 'Uninstall.exe')) -Destination (Assert-FixturePath $runner)
 return Invoke-Fixture $runner @('/S',('_?='+$case.install))
}
function New-Link([string]$path,[string]$target){
 $shell=New-Object -ComObject WScript.Shell
 try{$shortcut=$shell.CreateShortcut((Assert-FixturePath $path));try{$shortcut.TargetPath=$target;$shortcut.Save()}finally{[Runtime.InteropServices.Marshal]::FinalReleaseComObject($shortcut)|Out-Null}}finally{[Runtime.InteropServices.Marshal]::FinalReleaseComObject($shell)|Out-Null}
}
function Test-LinkTarget([string]$path,[string]$target){
 if(-not(Test-Path -LiteralPath $path -PathType Leaf)){return $false}
 $shell=New-Object -ComObject WScript.Shell
 try{$shortcut=$shell.CreateShortcut($path);try{return [string]::Equals([IO.Path]::GetFullPath($shortcut.TargetPath),[IO.Path]::GetFullPath($target),[StringComparison]::OrdinalIgnoreCase)}finally{[Runtime.InteropServices.Marshal]::FinalReleaseComObject($shortcut)|Out-Null}}finally{[Runtime.InteropServices.Marshal]::FinalReleaseComObject($shell)|Out-Null}
}
function Set-LegacyState($case){
 New-Item -ItemType Directory -Path $case.install -Force|Out-Null
 Write-Utf8 (Join-Path $case.install 'DSH-MyGo.exe') 'legacy fixture, never executed'
 Write-Utf8 $case.state ("[Software\DSH-MyGo]"+([Environment]::NewLine)+"InstallDir="+$case.install+([Environment]::NewLine))
}
try{
 # Structural checks protect the public wizard and command-line surface. The
 # behavior below runs the actual NSIS functions, not a PowerShell reimplementation.
 Assert-Case 'wizard-page-before-installation' ($source -match '(?s)MUI_PAGE_DIRECTORY\s+Page custom DesktopShortcutPageCreate DesktopShortcutPageLeave\s+!insertmacro MUI_PAGE_INSTFILES')
 Assert-Case 'native-checkbox-retains-navigation-choice' ($source -match '\$\{NSD_CreateCheckBox\}' -and $source -match '\$\{NSD_SetState\}\s+\$DesktopShortcutCheckbox\s+\$CreateDesktopShortcut' -and $source -match '\$\{NSD_OnClick\}\s+\$DesktopShortcutCheckbox\s+DesktopShortcutChanged' -and $source -match '(?s)Function DesktopShortcutPageLeave\s+\$\{NSD_GetState\}\s+\$DesktopShortcutCheckbox\s+\$CreateDesktopShortcut\s+FunctionEnd')
 $payload=Join-Path $OutputDir 'payload'
 New-Item -ItemType Directory -Path (Join-Path $payload 'runtime/node/bin') -Force|Out-Null
 New-Item -ItemType Directory -Path (Join-Path $payload 'runtime/node_modules/@deepseek-ai/dsh/lib') -Force|Out-Null
 Write-Utf8 (Join-Path $payload 'DSH-MyGo.exe') 'minimal shortcut fixture; not a product executable'
 Write-Utf8 (Join-Path $payload 'runtime/node/bin/node.exe') 'not executable'
 Write-Utf8 (Join-Path $payload 'runtime/node_modules/@deepseek-ai/dsh/lib/profile-boot.js') '// fixture only'
 $ownedFilesInclude=Join-Path $OutputDir 'installer-owned-files.nsh'
 & (Join-Path $PSScriptRoot 'generate-installer-owned-files.ps1') -PayloadDir $payload -OutputPath $ownedFilesInclude|Out-Null
 # Compile the exact production source with only a tiny payload. NEVER execute
 # this guard: it intentionally retains the real product integration paths.
 $guardExe=Join-Path $OutputDir 'source-compile-guard.exe'
 Compile-Fixture $SourceFile $guardExe (Join-Path $OutputDir 'source-compile.log')
 Assert-Case 'exact-installer-source-compile-guard' (Test-Path -LiteralPath $guardExe -PathType Leaf)

 # A disposable, fully redirected fixture uses file-backed registration. All
 # registry opcodes are removed before compiling; no user's HKCU is accessed.
 $fixture=[regex]::Replace($source,'(?m)^InstallDirRegKey[^\r\n]*','; fixture: no registry-backed default directory')
 $fixture=$fixture.Replace('InstallDir "$LOCALAPPDATA\Programs\DSH-MyGo"','InstallDir "$EXEDIR\unused-default"')
 $fixture=$fixture.Replace('$DESKTOP','$INSTDIR\..\desktop').Replace('$SMPROGRAMS\DSH-MyGo','$INSTDIR\start-menu')
 # Keep the protected-path check pointed at a sibling, not the install parent.
 $fixture=$fixture.Replace('Push "$SMPROGRAMS"','Push "$INSTDIR\..\start-menu-root"')
 $fixture=[regex]::Replace($fixture,'(?m)^(\s*)ReadReg(?:Str|DWORD) (\$\w+) HKCU "([^"]*)" "([^"]*)"[^\r\n]*','$1ReadINIStr $2 "$INSTDIR\..\state.ini" "$3" "$4"')
 $fixture=[regex]::Replace($fixture,'(?m)^(\s*)WriteReg(?:Str|DWORD) HKCU "([^"]*)" "([^"]*)" ([^\r\n]*)','$1WriteINIStr "$INSTDIR\..\state.ini" "$2" "$3" $4')
 $fixture=[regex]::Replace($fixture,'(?m)^(\s*)DeleteRegKey HKCU "([^"]*)"[^\r\n]*','$1DeleteINISec "$INSTDIR\..\state.ini" "$2"')
 $fixture=[regex]::Replace($fixture,'(?m)^(\s*)DeleteRegValue HKCU "([^"]*)" "([^"]*)"[^\r\n]*','$1DeleteINIStr "$INSTDIR\..\state.ini" "$2" "$3"')
 Assert-Case 'fixture-has-no-registry-or-real-desktop-opcodes' ($fixture -notmatch '(?im)^\s*(?:InstallDirRegKey|ReadReg\w*|WriteReg\w*|DeleteReg\w*|EnumReg\w*)\b' -and $fixture -notmatch '\$(?:DESKTOP|SMPROGRAMS)\b')
 # Keep failure diagnostics in this fixture tree, including silent failures.
 $trace=' FileOpen $9 "$EXEDIR\fixture-errors.log" a'+[Environment]::NewLine+' FileWrite $9 "$InstallStep: $INSTDIR; 0=$0; 1=$1; 2=$2; 3=$3; 4=$4; 5=$5$\r$\n"'+[Environment]::NewLine+' FileClose $9'+[Environment]::NewLine
 $fixture=$fixture.Replace(' invalid_directory:',' invalid_directory:'+([Environment]::NewLine)+$trace)
 $fixture=$fixture.Replace(' install_failed:',' install_failed:'+([Environment]::NewLine)+$trace)
 $fixtureNsi=Join-Path $OutputDir 'isolated-shortcuts.nsi'
 $fixtureExe=Join-Path $OutputDir 'isolated-shortcuts.exe'
 Write-Utf8 $fixtureNsi $fixture
 Compile-Fixture $fixtureNsi $fixtureExe (Join-Path $OutputDir 'fixture-compile.log')
 Assert-Case 'isolated-fixture-compile' (Test-Path -LiteralPath $fixtureExe -PathType Leaf)

 $fresh=New-Case 'fresh-default'
 Assert-Case 'fresh-default-creates-current-user-desktop-link' ((Install-Fixture $fresh) -eq 0 -and (Test-LinkTarget $fresh.link (Join-Path $fresh.install 'DSH-MyGo.exe')))
 Assert-Case 'selected-choice-is-persisted' (([IO.File]::ReadAllText($fresh.state)) -match '(?m)^CreateDesktopShortcut=1\s*$')
 Assert-Case 'reinstall-retains-selected-choice' ((Install-Fixture $fresh) -eq 0 -and (Test-LinkTarget $fresh.link (Join-Path $fresh.install 'DSH-MyGo.exe')))
 Assert-Case 'explicit-zero-removes-owned-existing-link' ((Install-Fixture $fresh @('/CREATE_DESKTOP_SHORTCUT=0')) -eq 0 -and -not(Test-Path -LiteralPath $fresh.link))
 Assert-Case 'reinstall-retains-opt-out' ((Install-Fixture $fresh) -eq 0 -and -not(Test-Path -LiteralPath $fresh.link))
 Assert-Case 'explicit-one-overrides-saved-opt-out' ((Install-Fixture $fresh @('/CREATE_DESKTOP_SHORTCUT=1')) -eq 0 -and (Test-LinkTarget $fresh.link (Join-Path $fresh.install 'DSH-MyGo.exe')))
 $sentinel=Join-Path $fresh.install 'user-owned.txt'
 Write-Utf8 $sentinel 'uninstall must retain this unknown file'
 Assert-Case 'uninstall-removes-only-owned-desktop-link' ((Uninstall-Fixture $fresh) -eq 0 -and -not(Test-Path -LiteralPath $fresh.link) -and -not(Test-Path -LiteralPath (Join-Path $fresh.install 'DSH-MyGo.exe')) -and (Test-Path -LiteralPath $sentinel))

 $optOut=New-Case 'fresh-explicit-zero'
 Assert-Case 'fresh-explicit-zero-skips-link' ((Install-Fixture $optOut @('/CREATE_DESKTOP_SHORTCUT=0')) -eq 0 -and -not(Test-Path -LiteralPath $optOut.link))
 Assert-Case 'unselected-choice-is-persisted' (([IO.File]::ReadAllText($optOut.state)) -match '(?m)^CreateDesktopShortcut=0\s*$')
 $legacyLink=New-Case 'legacy-with-link'
 Set-LegacyState $legacyLink
 New-Link $legacyLink.link (Join-Path $legacyLink.install 'DSH-MyGo.exe')
 Assert-Case 'legacy-reinstall-retains-owned-link' ((Install-Fixture $legacyLink) -eq 0 -and (Test-LinkTarget $legacyLink.link (Join-Path $legacyLink.install 'DSH-MyGo.exe')))
 $legacyNone=New-Case 'legacy-without-link'
 Set-LegacyState $legacyNone
 Assert-Case 'legacy-reinstall-preserves-absent-link' ((Install-Fixture $legacyNone) -eq 0 -and -not(Test-Path -LiteralPath $legacyNone.link))

 foreach($value in @('2','yes','')){
  $invalid=New-Case ('invalid-'+$(if($value){$value}else{'empty'}))
  Assert-Case ('invalid-argument-'+$value+'-fails-before-writing') ((Install-Fixture $invalid @('/CREATE_DESKTOP_SHORTCUT='+$value)) -eq 4 -and -not(Test-Path -LiteralPath (Join-Path $invalid.install 'DSH-MyGo.exe')) -and -not(Test-Path -LiteralPath $invalid.state))
 }
 $foreign=New-Case 'foreign-link'
 Assert-Case 'prepare-foreign-link-fixture' ((Install-Fixture $foreign @('/CREATE_DESKTOP_SHORTCUT=0')) -eq 0)
 $otherExe=Join-Path $foreign.root 'another-install/DSH-MyGo.exe'
 New-Item -ItemType Directory -Path (Split-Path -Parent $otherExe)|Out-Null
 Write-Utf8 $otherExe 'different application or installation'
 New-Link $foreign.link $otherExe
 $foreignHash=(Get-FileHash -LiteralPath $foreign.link).Hash
 Assert-Case 'opt-out-preserves-foreign-same-name-link' ((Install-Fixture $foreign @('/CREATE_DESKTOP_SHORTCUT=0')) -eq 0 -and (Test-Path -LiteralPath $foreign.link -PathType Leaf) -and (Get-FileHash -LiteralPath $foreign.link).Hash -eq $foreignHash)
 Assert-Case 'opt-in-refuses-to-overwrite-foreign-link' ((Install-Fixture $foreign @('/CREATE_DESKTOP_SHORTCUT=1')) -eq 1 -and (Test-Path -LiteralPath $foreign.link -PathType Leaf) -and (Get-FileHash -LiteralPath $foreign.link).Hash -eq $foreignHash)
 Assert-Case 'uninstall-preserves-foreign-same-name-and-basename-link' ((Uninstall-Fixture $foreign) -eq 0 -and (Test-Path -LiteralPath $foreign.link -PathType Leaf) -and (Get-FileHash -LiteralPath $foreign.link).Hash -eq $foreignHash -and (Test-Path -LiteralPath $otherExe))

 $corrupt=New-Case 'corrupt-link'
 Assert-Case 'prepare-corrupt-link-fixture' ((Install-Fixture $corrupt @('/CREATE_DESKTOP_SHORTCUT=0')) -eq 0)
 Write-Utf8 $corrupt.link 'user file with a .lnk extension'
 $corruptHash=(Get-FileHash -LiteralPath $corrupt.link).Hash
 Assert-Case 'uninstall-preserves-unreadable-link' ((Uninstall-Fixture $corrupt) -eq 0 -and (Test-Path -LiteralPath $corrupt.link -PathType Leaf) -and (Get-FileHash -LiteralPath $corrupt.link).Hash -eq $corruptHash)
 $directory=New-Case 'directory-link'
 Assert-Case 'prepare-directory-link-fixture' ((Install-Fixture $directory @('/CREATE_DESKTOP_SHORTCUT=0')) -eq 0)
 New-Item -ItemType Directory -Path $directory.link|Out-Null
 Write-Utf8 (Join-Path $directory.link 'user-file') 'preserve directory contents'
 Assert-Case 'uninstall-preserves-directory-named-like-link' ((Uninstall-Fixture $directory) -eq 0 -and (Test-Path -LiteralPath (Join-Path $directory.link 'user-file')))
}finally{
 $report=[ordered]@{source=[IO.Path]::GetFullPath($SourceFile);sourceSHA256=(Get-FileHash -LiteralPath $SourceFile -Algorithm SHA256).Hash;payloadBytes=$null;passed=@($results|Where-Object{$_.passed}).Count;failed=@($results|Where-Object{-not $_.passed}).Count;results=$results.ToArray();scope='tiny NSIS fixtures only; exact production source compiled but NEVER executed; fixture registration redirected to INI and desktop/start-menu to owned temporary paths; no product build, real HKCU, or real desktop interaction'}
 if(Test-Path -LiteralPath (Join-Path $OutputDir 'payload')){$report.payloadBytes=(Get-ChildItem -LiteralPath (Join-Path $OutputDir 'payload') -Recurse -File|Measure-Object Length -Sum).Sum}
 $report|ConvertTo-Json -Depth 6|Set-Content -LiteralPath (Join-Path $OutputDir 'results.json') -Encoding UTF8
 $report|ConvertTo-Json -Depth 6
}
