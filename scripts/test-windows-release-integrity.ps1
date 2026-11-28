param(
 [Parameter(Mandatory=$true)] [string] $LowIntegrityFile,
 [Parameter(Mandatory=$true)] [string] $OutputDir
)
$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot 'windows-release-integrity.ps1')
$LowIntegrityFile=(Get-Item -LiteralPath $LowIntegrityFile -ErrorAction Stop).FullName
$OutputDir=[IO.Path]::GetFullPath($OutputDir)
if (Test-Path -LiteralPath $OutputDir) { throw 'OutputDir must be new; test receipts are not overwritten.' }
$parent=Split-Path -Parent $OutputDir
Assert-WindowsReleaseIntegrity -Path $parent
if ((Get-WindowsReleaseProcessIntegrityRid) -lt 8192) { throw 'Run from a normal Medium-integrity shell.' }
New-Item -ItemType Directory -Path $OutputDir | Out-Null
$cases=[Collections.Generic.List[object]]::new()
$trustedHash=(Get-FileHash -LiteralPath $LowIntegrityFile -Algorithm SHA256).Hash
$expectedCases=9
try {
 $rid=Get-WindowsReleaseIntegrityRid -Path $LowIntegrityFile
 if ($rid -ge 8192) { throw 'The regression input must reproduce the original low-integrity release.' }
 $rejected=$false
 try { Assert-WindowsReleaseIntegrity -Path $LowIntegrityFile } catch {
  if ($_.Exception.Message -notlike '*Low-integrity path*') { throw }
  $rejected=$true
 }
 if (-not $rejected) { throw 'The original defective release passed the gate.' }
 $cases.Add([ordered]@{name='reject-original-low-release';passed=$true;integrityRid=$rid})
 $dest=Join-Path $OutputDir ([IO.Path]::GetFileName($LowIntegrityFile))
 $export=Export-WindowsReleaseFile -Source $LowIntegrityFile -ExpectedSHA256 $trustedHash -Destination $dest
 Assert-WindowsReleaseIntegrity -Path $dest
 if ($export.IntegrityRid -lt 8192 -or (Get-FileHash -LiteralPath $dest).Hash -ne (Get-FileHash -LiteralPath $LowIntegrityFile).Hash) {
  throw 'Export did not preserve the exact bytes at normal integrity.'
 }
 $cases.Add([ordered]@{name='export-identical-bytes-at-normal-integrity';passed=$true;export=$export})
 $rejected=$false
 try { Export-WindowsReleaseFile -Source $LowIntegrityFile -ExpectedSHA256 $trustedHash -Destination $dest | Out-Null } catch {
  if ($_.Exception.Message -notlike '*destination already exists*') { throw }
  $rejected=$true
 }
 if (-not $rejected -or (Get-FileHash -LiteralPath $dest).Hash.ToLowerInvariant() -ne $export.Sha256) {
  throw 'An existing release was overwritten.'
 }
 $cases.Add([ordered]@{name='preserve-existing-release';passed=$true})
 $badDest=Join-Path (Split-Path -Parent $LowIntegrityFile) ('must-not-export-'+[guid]::NewGuid().ToString('N')+'.exe')
 $rejected=$false
 try { Export-WindowsReleaseFile -Source $LowIntegrityFile -ExpectedSHA256 $trustedHash -Destination $badDest | Out-Null } catch {
  if ($_.Exception.Message -notlike '*Low-integrity path*') { throw }
  $rejected=$true
 }
 if (-not $rejected -or (Test-Path -LiteralPath $badDest)) { throw 'Export created a new defective release in the sandbox directory.' }
 $cases.Add([ordered]@{name='reject-low-output-before-writing';passed=$true})
 $wrongDest=Join-Path $OutputDir 'wrong-expected-must-not-create.exe'
 $rejected=$false
 try { Export-WindowsReleaseFile -Source $LowIntegrityFile -ExpectedSHA256 ('0'*64) -Destination $wrongDest | Out-Null } catch {
  if ($_.Exception.Message -notmatch '(?i)hash|sha256') { throw }
  $rejected=$true
 }
 if (-not $rejected -or (Test-Path -LiteralPath $wrongDest)) { throw 'Copy accepted an unexpected source hash.' }
 $cases.Add([ordered]@{name='reject-wrong-expected-hash-before-creation';passed=$true})
 $cli=Join-Path $PSScriptRoot 'export-windows-release.ps1'
 $cliDir=Join-Path $OutputDir 'cli-success'
 $cliOutput=& $cli -Source @($LowIntegrityFile) -ExpectedSHA256 @($trustedHash) -DestinationDir $cliDir
 $cliResult=$cliOutput|ConvertFrom-Json
 $cliFile=Join-Path $cliDir ([IO.Path]::GetFileName($LowIntegrityFile))
 if ($cliResult.files.Count -ne 1 -or (Get-FileHash -LiteralPath $cliFile).Hash -ne $trustedHash -or (Get-WindowsReleaseIntegrityRid -Path $cliFile) -lt 8192) { throw 'The actual export CLI did not produce the trusted normal-integrity artifact.' }
 $cases.Add([ordered]@{name='actual-cli-exports-trusted-file';passed=$true})
 $badCliDir=Join-Path $OutputDir 'cli-wrong-hash-must-not-create'
 $rejected=$false
 try { & $cli -Source @($LowIntegrityFile) -ExpectedSHA256 @(('0'*64)) -DestinationDir $badCliDir | Out-Null } catch {
  if ($_.Exception.Message -notlike '*trusted artifact*') { throw }
  $rejected=$true
 }
 if (-not $rejected -or (Test-Path -LiteralPath $badCliDir)) { throw 'The actual CLI did not stop an untrusted hash before writing.' }
 $cases.Add([ordered]@{name='actual-cli-rejects-wrong-hash';passed=$true})
 $replaceSource=Join-Path $OutputDir 'replacement-source.txt'
 [IO.File]::WriteAllText($replaceSource,'trusted fixture content')
 $replaceHash=(Get-FileHash -LiteralPath $replaceSource).Hash
 [IO.File]::WriteAllText($replaceSource,'replaced fixture content')
 $replaceDest=Join-Path $OutputDir 'replacement-must-not-publish.txt'
 $rejected=$false
 try { Export-WindowsReleaseFile -Source $replaceSource -ExpectedSHA256 $replaceHash -Destination $replaceDest | Out-Null } catch {
  if ($_.Exception.Message -notmatch '(?i)hash|sha256') { throw }
  $rejected=$true
 }
 if (-not $rejected -or (Test-Path -LiteralPath $replaceDest)) { throw 'A replaced source was published.' }
 $cases.Add([ordered]@{name='reject-replaced-source-before-creation';passed=$true})
 $raceSource=Join-Path $OutputDir 'cli-race-source.txt'
 [IO.File]::WriteAllText($raceSource,'trusted CLI race fixture')
 $raceHash=(Get-FileHash -LiteralPath $raceSource).Hash
 $raceDir=Join-Path $OutputDir 'cli-race-output'
 $raceState=@{changed=$false;rejected=$false}
 & {
  param($CliPath,$RaceSourcePath,$TrustedHash,$DestinationDirectory,$State)
  # Inject a replacement after the real CLI's path-based precheck returns its trusted hash.
  function Get-FileHash {
   param([string]$LiteralPath,[string]$Algorithm='SHA256')
   $value=Microsoft.PowerShell.Utility\Get-FileHash -LiteralPath $LiteralPath -Algorithm $Algorithm
   if ($LiteralPath -eq $RaceSourcePath -and -not $State.changed) {
    [IO.File]::WriteAllText($RaceSourcePath,'replaced after CLI precheck')
    $State.changed=$true
   }
   return $value
  }
  try { & $CliPath -Source @($RaceSourcePath) -ExpectedSHA256 @($TrustedHash) -DestinationDir $DestinationDirectory | Out-Null } catch {
   if ($_.Exception.Message -notmatch '(?i)hash|sha256') { throw }
   $State.rejected=$true
  }
 } $cli $raceSource $raceHash $raceDir $raceState
 if (-not $raceState.changed -or -not $raceState.rejected -or (Test-Path -LiteralPath (Join-Path $raceDir ([IO.Path]::GetFileName($raceSource))))) { throw 'The actual CLI published a source replaced after precheck.' }
 $cases.Add([ordered]@{name='actual-cli-rejects-post-precheck-replacement';passed=$true;replacementInjected=$raceState.changed})
} finally {
 $result=[ordered]@{recordedAt=[DateTime]::UtcNow.ToString('o');source=$LowIntegrityFile;passed=$cases.Count;expected=$expectedCases;complete=($cases.Count -eq $expectedCases);cases=$cases.ToArray()}
 $result | ConvertTo-Json -Depth 7 | Set-Content -LiteralPath (Join-Path $OutputDir 'results.json') -Encoding UTF8
 $result | ConvertTo-Json -Depth 7
}
