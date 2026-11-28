param(
 [Parameter(Mandatory=$true)] [string[]] $Source,
 [Parameter(Mandatory=$true)] [string[]] $ExpectedSHA256,
 [Parameter(Mandatory=$true)] [string] $DestinationDir
)
$ErrorActionPreference='Stop'
. (Join-Path $PSScriptRoot 'windows-release-integrity.ps1')
if ((Get-WindowsReleaseProcessIntegrityRid) -lt 8192) {
 throw 'Export releases from a normal Windows user process (Medium integrity or higher).'
}
$DestinationDir=[IO.Path]::GetFullPath($DestinationDir)
$ancestor=$DestinationDir
while (-not (Test-Path -LiteralPath $ancestor)) {
 $ancestor=Split-Path -Parent $ancestor
 if (-not $ancestor) { throw 'No existing release destination ancestor.' }
}
Assert-WindowsReleaseIntegrity -Path $ancestor | Out-Null
if ($ExpectedSHA256.Count -ne $Source.Count) { throw 'Provide one previously verified SHA256 for every release source, in the same order.' }
$names=@{}
for ($index=0; $index -lt $Source.Count; $index++) {
 $item=$Source[$index]
 if ($ExpectedSHA256[$index] -notmatch '^[0-9a-fA-F]{64}$') { throw 'ExpectedSHA256 must contain trusted, previously verified SHA256 values.' }
 if ((Get-FileHash -LiteralPath $item -Algorithm SHA256).Hash -ne $ExpectedSHA256[$index]) { throw "Release source hash does not match the trusted artifact: $item" }
 if (-not (Test-Path -LiteralPath $item -PathType Leaf)) { throw "Release source file does not exist: $item" }
 $name=[IO.Path]::GetFileName($item)
 if ($names.ContainsKey($name)) { throw "Duplicate release filename: $name" }
 $names[$name]=$true
 if (Test-Path -LiteralPath (Join-Path $DestinationDir $name)) { throw "Refusing to overwrite a release: $name" }
}
New-Item -ItemType Directory -Path $DestinationDir -Force | Out-Null
Assert-WindowsReleaseIntegrity -Path $DestinationDir | Out-Null
$results=@(for ($index=0; $index -lt $Source.Count; $index++) {
 $item=$Source[$index]
 Export-WindowsReleaseFile -Source $item -ExpectedSHA256 $ExpectedSHA256[$index] -Destination (Join-Path $DestinationDir ([IO.Path]::GetFileName($item)))
})
[ordered]@{exportedAt=[DateTime]::UtcNow.ToString('o');files=$results} | ConvertTo-Json -Depth 5
