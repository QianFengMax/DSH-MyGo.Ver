param(
 [string]$SourceFile='',
 [string]$MakeNSIS='',
 [string]$OutputDir='',
 [switch]$CompileOnly
)
$ErrorActionPreference='Stop'
$root=Split-Path -Parent $PSScriptRoot
if(-not $SourceFile){$SourceFile=Join-Path $root 'ops/installer.nsi'}
$SourceFile=[IO.Path]::GetFullPath($SourceFile)
if(-not $MakeNSIS){$MakeNSIS=Join-Path $root '.cache/tools/Bin/makensis.exe'}
if(-not(Test-Path -LiteralPath $MakeNSIS -PathType Leaf)){throw 'Supply -MakeNSIS with NSIS 3 makensis.exe.'}
if(-not $OutputDir){$OutputDir=Join-Path $root ('.cache/nsis-guard-'+[guid]::NewGuid().ToString('N'))}
$OutputDir=[IO.Path]::GetFullPath($OutputDir)
if(Test-Path -LiteralPath $OutputDir){throw 'OutputDir must be new: test evidence is never overwritten.'}
New-Item -ItemType Directory -Path $OutputDir|Out-Null
$source=[IO.File]::ReadAllText($SourceFile)
$utf8=[Text.UTF8Encoding]::new($false)
$identity='DSH-MyGo-NSIS-Guard-'+[guid]::NewGuid().ToString('N')
$payload=Join-Path $OutputDir 'payload'
New-Item -ItemType Directory -Path (Join-Path $payload 'runtime/node_modules/@deepseek-ai/dsh/lib') -Force|Out-Null
New-Item -ItemType Directory -Path (Join-Path $payload 'runtime/node/bin') -Force|Out-Null
# Deliberately tiny fixtures: runtime contents and executable behavior are covered elsewhere.
[IO.File]::WriteAllText((Join-Path $payload 'DSH-MyGo.exe'),'NSIS guard fixture only',$utf8)
[IO.File]::WriteAllText((Join-Path $payload 'locked.dat'),'replacement contents',$utf8)
[IO.File]::WriteAllText((Join-Path $payload 'runtime/node/bin/node.exe'),'fixture only',$utf8)
[IO.File]::WriteAllText((Join-Path $payload 'runtime/node_modules/@deepseek-ai/dsh/lib/profile-boot.js'),'// fixture only',$utf8)
$ownedFilesInclude=Join-Path $OutputDir "installer-owned-files.nsh"
& (Join-Path $PSScriptRoot "generate-installer-owned-files.ps1") -PayloadDir $payload -OutputPath $ownedFilesInclude | Out-Null
$results=[Collections.Generic.List[object]]::new()
function Assert-OwnedTree([string]$path){
 $absolute=[IO.Path]::GetFullPath($path)
 if(-not $absolute.StartsWith($OutputDir+[IO.Path]::DirectorySeparatorChar,[StringComparison]::OrdinalIgnoreCase)){throw 'Cleanup target is outside this test.'}
 if(Test-Path -LiteralPath $absolute){
  $item=Get-Item -LiteralPath $absolute -Force
  $cursor=$item
  while($cursor){if(($cursor.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0){throw ('Reparse point: '+$cursor.FullName)};$cursor=$cursor.Parent}
  if($item.PSIsContainer){Get-ChildItem -LiteralPath $absolute -Recurse -Force|ForEach-Object{if(($_.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0){throw ('Reparse descendant: '+$_.FullName)}}}
 }
 return $absolute
}
function Invoke-Owned([string]$file,[string[]]$arguments){
 $watch=[Diagnostics.Stopwatch]::StartNew()
 # A native PowerShell pipeline waits for a GUI executable without ShellExecute.
 # Launching NSIS directly through Process.Start can remain pre-execution Suspended on this host.
 $launcher=Join-Path $OutputDir ('launch-'+[guid]::NewGuid().ToString('N')+'.ps1')
 $quotedArgs=@($arguments|ForEach-Object{"'"+$_.Replace("'","''")+"'"})
 $command="& '"+$file.Replace("'","''")+"' "+[string]::Join(' ',$quotedArgs)+' | Out-Null'
 [IO.File]::WriteAllText($launcher,($command+[Environment]::NewLine+'exit $LASTEXITCODE'),$utf8)
 $start=[Diagnostics.ProcessStartInfo]::new()
 $start.FileName=Join-Path $PSHOME 'powershell.exe'
 $start.Arguments='-NoProfile -ExecutionPolicy Bypass -File "'+$launcher+'"'
 $start.UseShellExecute=$false
 $proc=[Diagnostics.Process]::Start($start)
 if(-not $proc.WaitForExit(60000)){
  $ownedChildren=@(Get-CimInstance Win32_Process|Where-Object{$_.ParentProcessId -eq $proc.Id -and $_.CommandLine -like ('*'+$OutputDir+'*')})
  $window=[ordered]@{launcherPID=$proc.Id;file=$file;arguments=$arguments;children=@($ownedChildren|Select-Object ProcessId,Name,CommandLine)}
  $window|ConvertTo-Json -Depth 5|Set-Content -LiteralPath (Join-Path $OutputDir ('timeout-'+$proc.Id+'.json')) -Encoding UTF8
  foreach($child in $ownedChildren){Stop-Process -Id $child.ProcessId -Force -ErrorAction SilentlyContinue}
  Stop-Process -Id $proc.Id -Force
  throw ('Owned silent NSIS process did not exit in 60s: '+($window|ConvertTo-Json -Compress))
 }
 return [ordered]@{exitCode=$proc.ExitCode;pid=$proc.Id;elapsedMs=$watch.ElapsedMilliseconds;arguments=$arguments;launcher='PowerShell native pipeline'}
}
$cases=@('registry-denied','start-menu-directory-denied','shortcut-write-denied','uninstaller-write-denied','payload-locked','install-directory-denied','busy-application','filesystem-success')
try{
 foreach($case in $cases){
  $caseRoot=Join-Path $OutputDir $case
  New-Item -ItemType Directory -Path $caseRoot|Out-Null
  $install=Join-Path $caseRoot 'installed'
  New-Item -ItemType Directory -Path $install|Out-Null
  $sentinel=Join-Path $install 'existing-user-file.txt'
  [IO.File]::WriteAllText($sentinel,'preserve existing user files',$utf8)
  $sentinelHash=(Get-FileHash -LiteralPath $sentinel -Algorithm SHA256).Hash
  $caseIdentity=$identity+'-'+$case
  $fixture=[regex]::Replace($source,'Software\\Classes\\dsh-mygo(?=["\\])',('Software\Classes\dsh-mygo-'+$caseIdentity))
  $fixture=[regex]::Replace($fixture,'Software\\Classes\\dsh(?=["\\])',('Software\Classes\dsh-'+$caseIdentity))
  $fixture=$fixture.Replace('$SMPROGRAMS\DSH-MyGo','$INSTDIR\start-menu')
  $fixture=$fixture.Replace('Push "$SMPROGRAMS"',('Push "'+(Join-Path $caseRoot 'start-menu-root')+'"'))
  # Desktop operations must stay in this disposable fixture tree.
  $fixture=$fixture.Replace('$DESKTOP',(Join-Path $caseRoot 'desktop'))
  New-Item -ItemType Directory -Path (Join-Path $caseRoot 'desktop')|Out-Null
  $fixture=$fixture.Replace('DSH-MyGo"',$caseIdentity+'"')
  $fixture=$fixture.Replace('InstallDir "$LOCALAPPDATA\Programs\'+$caseIdentity+'"','InstallDir "'+$install+'"')
  # Other filesystem failures must remain reachable under a token denied all HKCU writes.
  # Skip registration only in these disposable fixtures; this is NOT proof of registration success.
  $bypass=$case -ne 'registry-denied'
  if($bypass){$fixture=[regex]::Replace($fixture,'(?m)^\s*WriteReg(?:Str|DWORD) HKCU[^\r\n]*',' ClearErrors ; test-only: bypass inaccessible registration prerequisite')}
  if($fixture -match '\$DESKTOP\b' -or $fixture -match '\$SMPROGRAMS\b' -or $fixture -match 'Software\\Classes\\dsh(?:-mygo)?["\\]' -or $fixture -match 'Software\\DSH-MyGo"'){throw ('Fixture still references a canonical integration path: '+(($fixture -split '\r?\n'|Where-Object{$_ -match '\$DESKTOP\b|\$SMPROGRAMS\b|Software\\Classes\\dsh(?:-mygo)?["\\]|Software\\DSH-MyGo"'}) -join '; '))}
  $setup=Join-Path $caseRoot 'guard-install.exe'
  $nsi=Join-Path $caseRoot 'fixture.nsi'
  [IO.File]::WriteAllText($nsi,$fixture,$utf8)
  & $MakeNSIS /INPUTCHARSET UTF8 /V2 '/DVERSION=guard-test' "/DPAYLOAD_DIR=$payload" "/DOUTPUT_FILE=$setup" "/DOWNED_FILES_INCLUDE=$ownedFilesInclude" $nsi 2>&1 | ForEach-Object { $_.ToString() } | Set-Content -LiteralPath (Join-Path $caseRoot 'compile.log') -Encoding UTF8
  $compileExit=$LASTEXITCODE
  Add-Content -LiteralPath (Join-Path $caseRoot 'compile.log') -Value ('makensis exit='+$compileExit) -Encoding UTF8
  if($compileExit -ne 0){throw ('NSIS compilation failed for '+$case+'; see '+$caseRoot+'/compile.log')}
  if($CompileOnly){$results.Add([ordered]@{case=$case;compileOnly=$true;passed=$true});continue}
  $lock=$null
  switch($case){
   'start-menu-directory-denied'{[IO.File]::WriteAllText((Join-Path $install 'start-menu'),'real file blocks directory creation',$utf8)}
   'shortcut-write-denied'{New-Item -ItemType Directory -Path (Join-Path $install 'start-menu/DSH-MyGo.lnk') -Force|Out-Null}
   'uninstaller-write-denied'{New-Item -ItemType Directory -Path (Join-Path $install 'Uninstall.exe')|Out-Null}
   'payload-locked'{$lock=[IO.File]::Open((Join-Path $install 'locked.dat'),[IO.FileMode]::Create,[IO.FileAccess]::ReadWrite,[IO.FileShare]::Read)}
   'busy-application'{[IO.File]::WriteAllText((Join-Path $install 'DSH-MyGo.exe'),'locked executable fixture',$utf8);$lock=[IO.File]::Open((Join-Path $install 'DSH-MyGo.exe'),[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::Read)}
   'install-directory-denied'{Remove-Item -LiteralPath $sentinel;Remove-Item -LiteralPath $install;[IO.File]::WriteAllText($install,'real file blocks installation directory',$utf8)}
  }
  try{$process=Invoke-Owned $setup @('/S')}finally{if($lock){$lock.Dispose()}}
  $expected=1
  if($case -eq 'busy-application'){$expected=2}
  if($case -eq 'filesystem-success'){$expected=0}
  $preserved=$true
  if($case -ne 'install-directory-denied'){$preserved=(Test-Path -LiteralPath $sentinel) -and (Get-FileHash -LiteralPath $sentinel -Algorithm SHA256).Hash -eq $sentinelHash}
  $record=[ordered]@{case=$case;namespace=$caseIdentity;expectedExit=$expected;actualExit=$process.exitCode;launcherPID=$process.pid;launcher=$process.launcher;elapsedMs=$process.elapsedMs;silent=$true;registrationPrerequisiteBypassed=$bypass;existingUserFilePreserved=$preserved;passed=($expected -eq $process.exitCode -and $preserved)}
  if($case -eq 'registry-denied'){
   $key=[Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Software\'+$caseIdentity)
   $record.productRegistrationPresent=$null -ne $key
   if($key){$key.Dispose()}
  }
  $results.Add($record)
  $record|ConvertTo-Json -Compress -Depth 5|Add-Content -LiteralPath (Join-Path $OutputDir 'cases.jsonl') -Encoding UTF8
  if($case -eq 'filesystem-success' -and $process.exitCode -eq 0){
   $uninstaller=Join-Path $install 'Uninstall.exe'
   $fileLock=[IO.File]::Open((Join-Path $install 'DSH-MyGo.exe'),[IO.FileMode]::Open,[IO.FileAccess]::Read,[IO.FileShare]::Read)
   try{$busy=Invoke-Owned $uninstaller @('/S',('_?='+$install))}finally{$fileLock.Dispose()}
   $results.Add([ordered]@{case='silent-uninstall-busy';expectedExit=2;actualExit=$busy.exitCode;elapsedMs=$busy.elapsedMs;passed=($busy.exitCode -eq 2 -and (Test-Path -LiteralPath (Join-Path $install 'DSH-MyGo.exe')))} )
   $nestedUserFile=Join-Path $install 'runtime/node_modules/@deepseek-ai/dsh/lib/user-extra.txt'
   [IO.File]::WriteAllText($nestedUserFile,'nested user content must survive uninstall',$utf8)
   $nestedUserHash=(Get-FileHash -LiteralPath $nestedUserFile).Hash
   $free=Invoke-Owned $uninstaller @('/S',('_?='+$install))
   $remaining=@(Get-ChildItem -LiteralPath $install -Force -ErrorAction SilentlyContinue|Select-Object -ExpandProperty Name)
   $preservedUserFiles=(Test-Path -LiteralPath $sentinel) -and (Test-Path -LiteralPath $nestedUserFile)
   if($preservedUserFiles){$preservedUserFiles=(Get-FileHash -LiteralPath $sentinel).Hash -eq $sentinelHash -and (Get-FileHash -LiteralPath $nestedUserFile).Hash -eq $nestedUserHash}
   $removedOwnedFiles=-not(Test-Path -LiteralPath (Join-Path $install 'DSH-MyGo.exe')) -and -not(Test-Path -LiteralPath (Join-Path $install 'runtime/node/bin/node.exe')) -and -not(Test-Path -LiteralPath (Join-Path $install 'runtime/node_modules/@deepseek-ai/dsh/lib/profile-boot.js'))
   $results.Add([ordered]@{case='silent-uninstall-free-preserves-user-files';expectedExit=0;actualExit=$free.exitCode;elapsedMs=$free.elapsedMs;remaining=$remaining;unknownFilesPreserved=$preservedUserFiles;ownedFilesRemoved=$removedOwnedFiles;passed=($free.exitCode -eq 0 -and $preservedUserFiles -and $removedOwnedFiles)})
  }
  # These are temporary fixture files, not a claimed successful uninstall.
  $owned=Assert-OwnedTree $install
  if(Test-Path -LiteralPath $owned){Remove-Item -LiteralPath $owned -Force -Recurse}
  $record.temporaryFixtureFilesRemoved=-not(Test-Path -LiteralPath $install)
 }
}finally{
 $passed=@($results|Where-Object{$_.passed}).Count
 $failed=@($results|Where-Object{-not $_.passed}).Count
 $report=[ordered]@{source=$SourceFile;sourceSHA256=(Get-FileHash -LiteralPath $SourceFile -Algorithm SHA256).Hash;identity=$identity;payloadBytes=(@(Get-ChildItem -LiteralPath $payload -Recurse -File|Measure-Object Length -Sum)[0].Sum);passed=$passed;failed=$failed;results=$results.ToArray();scope='real NSIS minimal filesystem payload; no runtime coverage claim; no ACL/elevation changes'}
 $report|ConvertTo-Json -Depth 8|Set-Content -LiteralPath (Join-Path $OutputDir 'results.json') -Encoding UTF8
 $report|ConvertTo-Json -Depth 8
}
$expectedCount=10
if($CompileOnly){$expectedCount=$cases.Count}
if($results.Count -ne $expectedCount -or $failed -ne 0){exit 1}
