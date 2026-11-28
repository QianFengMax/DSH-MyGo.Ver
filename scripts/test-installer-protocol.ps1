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
$SourceFile=[IO.Path]::GetFullPath($SourceFile)
if(-not $MakeNSIS){$MakeNSIS=Join-Path $root '.cache/tools/Bin/makensis.exe'}
if(-not(Test-Path -LiteralPath $MakeNSIS -PathType Leaf)){throw 'Supply -MakeNSIS with NSIS 3 makensis.exe.'}
if(-not $OutputDir){$OutputDir=Join-Path $root ('.cache/nsis-protocol-'+[guid]::NewGuid().ToString('N'))}
$OutputDir=[IO.Path]::GetFullPath($OutputDir)
if(Test-Path -LiteralPath $OutputDir){throw 'OutputDir must be new: evidence is never overwritten.'}
New-Item -ItemType Directory -Path $OutputDir|Out-Null
$utf8=[Text.UTF8Encoding]::new($false)
$source=[IO.File]::ReadAllText($SourceFile)
$runId='ProtocolFix-'+[guid]::NewGuid().ToString('N')
$officialCommand='"C:\Program Files\Official DSH\deepseek-harness-desktop.exe" "%1"'
$secondCommand='"D:\Legacy\deepseek-harness-desktop.exe" "%1"'
$results=[Collections.Generic.List[object]]::new()
$cases=[Collections.Generic.List[object]]::new()
function Assert-Case([string]$name,[bool]$passed,[string]$detail=''){
 $results.Add([ordered]@{case=$name;passed=$passed;detail=$detail})
 if(-not $passed){throw ('Protocol regression failed: '+$name+' '+$detail)}
}
function Get-KeyValue([string]$key,[string]$name){
 $k=[Microsoft.Win32.Registry]::CurrentUser.OpenSubKey($key)
 if(-not $k){return $null}
 try{$value=$k.GetValue($name,$null);if($null -eq $value){return $null};return [string]$value}finally{$k.Dispose()}
}
function Set-KeyValue([string]$key,[string]$name,[string]$value){
 $k=[Microsoft.Win32.Registry]::CurrentUser.CreateSubKey($key)
 try{$k.SetValue($name,$value,[Microsoft.Win32.RegistryValueKind]::String)}finally{$k.Dispose()}
}
function Test-Key([string]$key){
 $k=[Microsoft.Win32.Registry]::CurrentUser.OpenSubKey($key)
 if(-not $k){return $false}
 $k.Dispose()
 return $true
}
function Remove-KeyTree([string]$key){
 try{[Microsoft.Win32.Registry]::CurrentUser.DeleteSubKeyTree($key,$false)}catch{}
}
function Invoke-Fixture([string]$file,[string[]]$arguments){
 $launcher=Join-Path $OutputDir ('launch-'+[guid]::NewGuid().ToString('N')+'.ps1')
 $quoted=@($arguments|ForEach-Object{"'"+$_.Replace("'","''")+"'"})
 $command="& '"+$file.Replace("'","''")+"' "+[string]::Join(' ',$quoted)+' | Out-Null'
 [IO.File]::WriteAllText($launcher,($command+[Environment]::NewLine+'exit $LASTEXITCODE'),$utf8)
 $start=[Diagnostics.ProcessStartInfo]::new()
 $start.FileName=Join-Path $env:WINDIR 'System32/WindowsPowerShell/v1.0/powershell.exe'
 $start.Arguments='-NoProfile -ExecutionPolicy Bypass -File "'+$launcher+'"'
 $start.UseShellExecute=$false
 $process=[Diagnostics.Process]::Start($start)
 if(-not $process.WaitForExit(60000)){Stop-Process -Id $process.Id -Force -ErrorAction SilentlyContinue;throw ('Fixture timed out: '+$file)}
 return $process.ExitCode
}
function New-Case([string]$name){
 $caseRoot=Join-Path $OutputDir $name
 $install=Join-Path $caseRoot 'installed'
 New-Item -ItemType Directory -Path $install,(Join-Path $caseRoot 'desktop'),(Join-Path $caseRoot 'start-menu-root') -Force|Out-Null
 $id=$runId+'-'+$name
 $case=[pscustomobject]@{name=$name;root=$caseRoot;install=$install;desktop=(Join-Path $caseRoot 'desktop');startMenu=(Join-Path $caseRoot 'start-menu-root');setup=(Join-Path $caseRoot 'setup.exe')
  dshKey='Software\Classes\dsh-'+$id
  ownKey='Software\Classes\dsh-mygo-'+$id
  productKey='Software\DSH-MyGo-'+$id
  uninstallKey='Software\Microsoft\Windows\CurrentVersion\Uninstall\'+$id}
 $cases.Add($case)
 return $case
}
function Compile-Case($case){
 $fixture=$source
 $fixture=$fixture.Replace('Software\Microsoft\Windows\CurrentVersion\Uninstall\DSH-MyGo',$case.uninstallKey)
 $fixture=[regex]::Replace($fixture,'Software\\Classes\\dsh-mygo(?=["\\])',$case.ownKey)
 $fixture=[regex]::Replace($fixture,'Software\\Classes\\dsh(?=["\\])',$case.dshKey)
 $fixture=[regex]::Replace($fixture,'Software\\DSH-MyGo(?=["\\])',$case.productKey)
 $fixture=$fixture.Replace('$SMPROGRAMS\DSH-MyGo','$INSTDIR\start-menu')
 $fixture=$fixture.Replace('Push "$SMPROGRAMS"',('Push "'+$case.startMenu+'"'))
 $fixture=$fixture.Replace('$DESKTOP',$case.desktop)
 $fixture=$fixture.Replace('InstallDir "$LOCALAPPDATA\Programs\DSH-MyGo"',('InstallDir "'+$case.install+'"'))
 $offenders=@($fixture -split '\r?\n' | Where-Object { $_ -match 'Software\\Classes\\dsh(?:-mygo)?["\\]' -or $_ -match 'Software\\DSH-MyGo"' -or $_ -match '\$DESKTOP\b' -or $_ -match '\$SMPROGRAMS\b' } | Select-Object -First 3)
 if($offenders.Count -gt 0){throw ('Fixture still references a canonical integration path: '+$case.name+' :: '+($offenders -join ' | '))}
 $nsi=Join-Path $case.root 'fixture.nsi'
 [IO.File]::WriteAllText($nsi,$fixture,$utf8)
 & $MakeNSIS /INPUTCHARSET UTF8 /V2 '/DVERSION=protocol-fixture' "/DPAYLOAD_DIR=$payload" "/DOUTPUT_FILE=$($case.setup)" "/DOWNED_FILES_INCLUDE=$ownedFilesInclude" $nsi 2>&1|ForEach-Object{$_.ToString()}|Set-Content -LiteralPath (Join-Path $case.root 'compile.log') -Encoding UTF8
 if($LASTEXITCODE -ne 0){throw ('NSIS compilation failed: '+$case.name)}
 return (Test-Path -LiteralPath $case.setup -PathType Leaf)
}
function Install-Case($case){return Invoke-Fixture $case.setup @('/S')}
function Uninstall-Case($case){
 $runner=Join-Path $case.root 'fixture-uninstall.exe'
 Copy-Item -LiteralPath (Join-Path $case.install 'Uninstall.exe') -Destination $runner
 return Invoke-Fixture $runner @('/S',('_?='+$case.install))
}
function Get-RealDshState{
 return [ordered]@{command=(Get-KeyValue 'Software\Classes\dsh\shell\open\command' '');productInstall=(Get-KeyValue 'Software\DSH-MyGo' 'InstallDir')}
}
try{
 Assert-Case 'never-claims-the-official-scheme' (-not ($source -match 'WriteRegStr\s+HKCU\s+"Software\\Classes\\dsh"\s')) 'installer still writes the dsh default value'
 Assert-Case 'never-writes-an-executable-into-the-official-scheme' (-not ($source -match 'WriteRegStr\s+HKCU\s+"Software\\Classes\\dsh\\shell\\open\\command"\s+""\s+[^\r\n]*DSH-MyGo\.exe')) 'dsh command writes a literal DSH-MyGo path'
 Assert-Case 'registers-its-own-scheme' ($source -match 'Software\\Classes\\dsh-mygo\\shell\\open\\command') 'dsh-mygo registration is missing'
 Assert-Case 'repairs-a-legacy-registration' ($source -match 'RepairLegacyDshScheme') 'legacy repair is missing'
 Assert-Case 'releases-the-legacy-handler-on-uninstall' ($source -match 'Call un\.RepairLegacyDshScheme') 'uninstaller never repairs'
 $realBefore=Get-RealDshState

 $payload=Join-Path $OutputDir 'payload'
 New-Item -ItemType Directory -Path (Join-Path $payload 'runtime/node_modules/@deepseek-ai/dsh/lib'),(Join-Path $payload 'runtime/node/bin') -Force|Out-Null
 [IO.File]::WriteAllText((Join-Path $payload 'DSH-MyGo.exe'),'protocol fixture only',$utf8)
 [IO.File]::WriteAllText((Join-Path $payload 'runtime/node/bin/node.exe'),'fixture only',$utf8)
 [IO.File]::WriteAllText((Join-Path $payload 'runtime/node_modules/@deepseek-ai/dsh/lib/profile-boot.js'),'// fixture only',$utf8)
 $ownedFilesInclude=Join-Path $OutputDir 'installer-owned-files.nsh'
 & (Join-Path $PSScriptRoot 'generate-installer-owned-files.ps1') -PayloadDir $payload -OutputPath $ownedFilesInclude | Out-Null

 $clean=New-Case 'clean-install'
 Assert-Case 'fixture-compiles' (Compile-Case $clean)
 Assert-Case 'clean-install-succeeds' ((Install-Case $clean) -eq 0) 'installer exit code'
 Assert-Case 'clean-install-leaves-official-scheme-absent' (-not (Test-Key $clean.dshKey)) 'install created a dsh key'
 Assert-Case 'clean-install-registers-only-its-own-scheme' ((Get-KeyValue ($clean.ownKey+'\shell\open\command') '') -eq ('"'+$clean.install+'\DSH-MyGo.exe" "%1"')) ('value='+(Get-KeyValue ($clean.ownKey+'\shell\open\command') ''))
 Assert-Case 'clean-install-retains-product-registration' ((Get-KeyValue $clean.productKey 'InstallDir') -eq $clean.install) ('value='+(Get-KeyValue $clean.productKey 'InstallDir'))
 Assert-Case 'clean-uninstall-succeeds' ((Uninstall-Case $clean) -eq 0) 'uninstaller exit code'
 Assert-Case 'clean-uninstall-removes-own-scheme' (-not (Test-Key $clean.ownKey)) 'dsh-mygo key survived'
 Assert-Case 'clean-uninstall-leaves-official-scheme-absent' (-not (Test-Key $clean.dshKey)) 'uninstall created a dsh key'

 $foreign=New-Case 'foreign-handler'
 Assert-Case 'foreign-fixture-compiles' (Compile-Case $foreign)
 Set-KeyValue $foreign.dshKey '' 'URL:Official DSH Protocol'
 Set-KeyValue $foreign.dshKey 'URL Protocol' ''
 Set-KeyValue ($foreign.dshKey+'\shell\open\command') '' $officialCommand
 Assert-Case 'install-next-to-a-foreign-handler-succeeds' ((Install-Case $foreign) -eq 0) 'installer exit code'
 Assert-Case 'install-preserves-a-foreign-handler' ((Get-KeyValue ($foreign.dshKey+'\shell\open\command') '') -eq $officialCommand) ('value='+(Get-KeyValue ($foreign.dshKey+'\shell\open\command') ''))
 Assert-Case 'install-preserves-a-foreign-friendly-name' ((Get-KeyValue $foreign.dshKey '') -eq 'URL:Official DSH Protocol') 'default value'
 Assert-Case 'install-still-registers-its-own-scheme' (Test-Key $foreign.ownKey) 'missing dsh-mygo'
 Assert-Case 'uninstall-next-to-a-foreign-handler-succeeds' ((Uninstall-Case $foreign) -eq 0) 'uninstaller exit code'
 Assert-Case 'uninstall-preserves-a-foreign-handler' ((Get-KeyValue ($foreign.dshKey+'\shell\open\command') '') -eq $officialCommand) ('value='+(Get-KeyValue ($foreign.dshKey+'\shell\open\command') ''))

 $legacy=New-Case 'legacy-hijack'
 Assert-Case 'legacy-fixture-compiles' (Compile-Case $legacy)
 Set-KeyValue $legacy.dshKey '' 'URL:DSH-MyGo Protocol'
 Set-KeyValue $legacy.dshKey 'URL Protocol' ''
 Set-KeyValue ($legacy.dshKey+'\shell\open\command') '' ('"'+$legacy.install+'\DSH-MyGo.exe" "%1"')
 Set-KeyValue $legacy.productKey 'InstallDir' $legacy.install
 Set-KeyValue $legacy.productKey 'PreviousDSHCommand' $officialCommand
 Set-KeyValue $legacy.productKey 'ProtocolRegistered' '1'
 Assert-Case 'install-over-a-legacy-hijack-succeeds' ((Install-Case $legacy) -eq 0) 'installer exit code'
 Assert-Case 'install-restores-the-official-handler' ((Get-KeyValue ($legacy.dshKey+'\shell\open\command') '') -eq $officialCommand) ('value='+(Get-KeyValue ($legacy.dshKey+'\shell\open\command') ''))
 Assert-Case 'install-drops-the-legacy-bookkeeping' (($null -eq (Get-KeyValue $legacy.productKey 'PreviousDSHCommand')) -and ($null -eq (Get-KeyValue $legacy.productKey 'ProtocolRegistered'))) 'stale values survived'
 Assert-Case 'install-removes-the-legacy-friendly-name' ($null -eq (Get-KeyValue $legacy.dshKey '')) ('value='+(Get-KeyValue $legacy.dshKey ''))

 $bare=New-Case 'legacy-without-record'
 Assert-Case 'bare-fixture-compiles' (Compile-Case $bare)
 Set-KeyValue $bare.dshKey '' 'URL:DSH-MyGo Protocol'
 Set-KeyValue $bare.dshKey 'URL Protocol' ''
 Set-KeyValue ($bare.dshKey+'\shell\open\command') '' ('"'+$bare.install+'\DSH-MyGo.exe" "%1"')
 Assert-Case 'install-over-an-unrecorded-legacy-hijack-succeeds' ((Install-Case $bare) -eq 0) 'installer exit code'
 Assert-Case 'install-deletes-an-unrecorded-legacy-key' (-not (Test-Key $bare.dshKey)) 'dsh key survived'

 $reclaimed=New-Case 'reclaimed-scheme'
 Assert-Case 'reclaimed-fixture-compiles' (Compile-Case $reclaimed)
 Set-KeyValue $reclaimed.dshKey '' 'URL:Official DSH Protocol'
 Set-KeyValue $reclaimed.dshKey 'URL Protocol' ''
 Set-KeyValue ($reclaimed.dshKey+'\shell\open\command') '' $officialCommand
 Set-KeyValue $reclaimed.productKey 'InstallDir' $reclaimed.install
 Set-KeyValue $reclaimed.productKey 'PreviousDSHCommand' $secondCommand
 Set-KeyValue $reclaimed.productKey 'ProtocolRegistered' '1'
 Assert-Case 'install-with-a-reclaimed-scheme-succeeds' ((Install-Case $reclaimed) -eq 0) 'installer exit code'
 Assert-Case 'install-never-reclaims-a-reclaimed-scheme' ((Get-KeyValue ($reclaimed.dshKey+'\shell\open\command') '') -eq $officialCommand) ('value='+(Get-KeyValue ($reclaimed.dshKey+'\shell\open\command') ''))
 Assert-Case 'install-clears-stale-bookkeeping-only' (($null -eq (Get-KeyValue $reclaimed.productKey 'PreviousDSHCommand')) -and ($null -eq (Get-KeyValue $reclaimed.productKey 'ProtocolRegistered'))) 'stale values survived'

 $release=New-Case 'uninstall-releases'
 Assert-Case 'release-fixture-compiles' (Compile-Case $release)
 Assert-Case 'prepare-uninstall-fixture' ((Install-Case $release) -eq 0) 'installer exit code'
 Set-KeyValue $release.dshKey '' 'URL:DSH-MyGo Protocol'
 Set-KeyValue $release.dshKey 'URL Protocol' ''
 Set-KeyValue ($release.dshKey+'\shell\open\command') '' ('"'+$release.install+'\DSH-MyGo.exe" "%1"')
 Set-KeyValue $release.productKey 'PreviousDSHCommand' $officialCommand
 Set-KeyValue $release.productKey 'ProtocolRegistered' '1'
 Assert-Case 'uninstall-of-a-hijacked-installation-succeeds' ((Uninstall-Case $release) -eq 0) 'uninstaller exit code'
 Assert-Case 'uninstall-restores-the-official-handler' ((Get-KeyValue ($release.dshKey+'\shell\open\command') '') -eq $officialCommand) ('value='+(Get-KeyValue ($release.dshKey+'\shell\open\command') ''))
 Assert-Case 'uninstall-removes-the-product-registration' (-not (Test-Key $release.productKey)) 'product key survived'

 $realAfter=Get-RealDshState
 Assert-Case 'test-never-touches-the-live-handler' ($realAfter.command -eq $realBefore.command -and $realAfter.productInstall -eq $realBefore.productInstall) ('before='+($realBefore|ConvertTo-Json -Compress)+' after='+($realAfter|ConvertTo-Json -Compress))
}finally{
 foreach($case in $cases){ foreach($key in @($case.productKey,$case.dshKey,$case.ownKey,$case.uninstallKey)){Remove-KeyTree $key} }
 $passed=@($results|Where-Object{$_.passed}).Count
 $failed=@($results|Where-Object{-not $_.passed}).Count
 $report=[ordered]@{source=$SourceFile;sourceSHA256=(Get-FileHash -LiteralPath $SourceFile -Algorithm SHA256).Hash;runId=$runId;passed=$passed;failed=$failed;results=$results.ToArray();scope='real NSIS installer from ops/installer.nsi compiled per case against a tiny fixture payload; every registry path redirected into a per-run namespace; the live dsh handler is asserted unchanged'}
 $report|ConvertTo-Json -Depth 6|Set-Content -LiteralPath (Join-Path $OutputDir 'results.json') -Encoding UTF8
 $report|ConvertTo-Json -Depth 6
}
if($failed -ne 0){exit 1}
