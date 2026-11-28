if ($null -eq ('WindowsReleaseIntegrity.NativeMethods' -as [type])) {
    Add-Type -ErrorAction Stop -TypeDefinition @'
using System;
using System.ComponentModel;
using System.Runtime.InteropServices;

namespace WindowsReleaseIntegrity
{
    public static class NativeMethods
    {
        private const uint LabelSecurityInformation = 0x00000010;
        private const byte SystemMandatoryLabelAceType = 0x11;
        private const uint MediumIntegrityRid = 8192;
        private const uint TokenQuery = 0x0008;
        private const int TokenIntegrityLevel = 25;
        private const int ErrorInsufficientBuffer = 122;

        [StructLayout(LayoutKind.Sequential)]
        private struct AclSizeInformation
        {
            public uint AceCount;
            public uint AclBytesInUse;
            public uint AclBytesFree;
        }

        [DllImport("advapi32.dll", EntryPoint = "GetNamedSecurityInfoW",
            CharSet = CharSet.Unicode, ExactSpelling = true)]
        private static extern uint GetNamedSecurityInfo(
            string name, int objectType, uint securityInformation,
            out IntPtr owner, out IntPtr group, out IntPtr dacl,
            out IntPtr sacl, out IntPtr securityDescriptor);

        [DllImport("advapi32.dll", SetLastError = true)]
        [return: MarshalAs(UnmanagedType.Bool)]
        private static extern bool GetAclInformation(
            IntPtr acl, out AclSizeInformation information,
            uint informationLength, int informationClass);

        [DllImport("advapi32.dll", SetLastError = true)]
        [return: MarshalAs(UnmanagedType.Bool)]
        private static extern bool GetAce(IntPtr acl, uint index, out IntPtr ace);

        [DllImport("advapi32.dll")]
        [return: MarshalAs(UnmanagedType.Bool)]
        private static extern bool IsValidSid(IntPtr sid);

        [DllImport("advapi32.dll")]
        private static extern IntPtr GetSidSubAuthorityCount(IntPtr sid);

        [DllImport("advapi32.dll")]
        private static extern IntPtr GetSidSubAuthority(IntPtr sid, uint index);

        [DllImport("advapi32.dll", SetLastError = true)]
        [return: MarshalAs(UnmanagedType.Bool)]
        private static extern bool OpenProcessToken(
            IntPtr process, uint desiredAccess, out IntPtr token);

        [DllImport("advapi32.dll", SetLastError = true)]
        [return: MarshalAs(UnmanagedType.Bool)]
        private static extern bool GetTokenInformation(
            IntPtr token, int informationClass, IntPtr information,
            uint informationLength, out uint returnLength);

        [DllImport("kernel32.dll")]
        private static extern IntPtr GetCurrentProcess();

        [DllImport("kernel32.dll", SetLastError = true)]
        [return: MarshalAs(UnmanagedType.Bool)]
        private static extern bool CloseHandle(IntPtr handle);

        [DllImport("kernel32.dll")]
        private static extern IntPtr LocalFree(IntPtr memory);

        private static uint ReadIntegrityRid(IntPtr sid)
        {
            if (sid == IntPtr.Zero || !IsValidSid(sid))
                throw new InvalidOperationException("The integrity label contains an invalid SID.");

            byte count = Marshal.ReadByte(GetSidSubAuthorityCount(sid));
            if (count == 0)
                throw new InvalidOperationException("The integrity label SID has no RID.");

            return unchecked((uint)Marshal.ReadInt32(GetSidSubAuthority(sid, (uint)(count - 1))));
        }

        public static uint GetPathIntegrityRid(string path)
        {
            IntPtr owner, group, dacl, sacl;
            IntPtr descriptor = IntPtr.Zero;
            try
            {
                // SE_FILE_OBJECT = 1. LABEL_SECURITY_INFORMATION includes inherited labels.
                uint error = GetNamedSecurityInfo(path, 1, LabelSecurityInformation,
                    out owner, out group, out dacl, out sacl, out descriptor);
                if (error != 0)
                    throw new Win32Exception(unchecked((int)error),
                        "Cannot read the mandatory integrity label for '" + path + "'.");

                if (sacl == IntPtr.Zero)
                    return MediumIntegrityRid;

                AclSizeInformation information;
                if (!GetAclInformation(sacl, out information,
                    (uint)Marshal.SizeOf(typeof(AclSizeInformation)), 2))
                    throw new Win32Exception(Marshal.GetLastWin32Error(),
                        "Cannot read the integrity-label ACL for '" + path + "'.");

                bool found = false;
                uint lowestRid = UInt32.MaxValue;
                for (uint index = 0; index < information.AceCount; index++)
                {
                    IntPtr ace;
                    if (!GetAce(sacl, index, out ace))
                        throw new Win32Exception(Marshal.GetLastWin32Error(),
                            "Cannot read an integrity-label ACE for '" + path + "'.");

                    if (Marshal.ReadByte(ace) != SystemMandatoryLabelAceType)
                        continue;

                    int aceSize = unchecked((ushort)Marshal.ReadInt16(ace, 2));
                    // An ACE header and access mask occupy eight bytes, followed by the SID.
                    if (aceSize < 16)
                        throw new InvalidOperationException("The mandatory label ACE is truncated.");
                    IntPtr sid = IntPtr.Add(ace, 8);
                    int sidLength = 8 + 4 * Marshal.ReadByte(sid, 1);
                    if (sidLength > aceSize - 8)
                        throw new InvalidOperationException("The mandatory label SID is truncated.");

                    uint rid = ReadIntegrityRid(sid);
                    if (!found || rid < lowestRid)
                        lowestRid = rid;
                    found = true;
                }

                return found ? lowestRid : MediumIntegrityRid;
            }
            finally
            {
                if (descriptor != IntPtr.Zero)
                    LocalFree(descriptor);
            }
        }

        public static uint GetProcessIntegrityRid()
        {
            IntPtr token = IntPtr.Zero;
            IntPtr information = IntPtr.Zero;
            try
            {
                if (!OpenProcessToken(GetCurrentProcess(), TokenQuery, out token))
                    throw new Win32Exception(Marshal.GetLastWin32Error(),
                        "Cannot open the current process token for integrity inspection.");

                uint required;
                bool sized = GetTokenInformation(token, TokenIntegrityLevel,
                    IntPtr.Zero, 0, out required);
                int error = Marshal.GetLastWin32Error();
                if (!sized && error != ErrorInsufficientBuffer)
                    throw new Win32Exception(error, "Cannot size the process integrity label.");
                if (required < (uint)(IntPtr.Size + sizeof(uint)) || required > Int32.MaxValue)
                    throw new InvalidOperationException("The process integrity label has an invalid size.");

                information = Marshal.AllocHGlobal((int)required);
                uint returned;
                if (!GetTokenInformation(token, TokenIntegrityLevel,
                    information, required, out returned))
                    throw new Win32Exception(Marshal.GetLastWin32Error(),
                        "Cannot read the current process integrity label.");

                // TOKEN_MANDATORY_LABEL begins with SID_AND_ATTRIBUTES.Sid.
                return ReadIntegrityRid(Marshal.ReadIntPtr(information));
            }
            finally
            {
                if (information != IntPtr.Zero)
                    Marshal.FreeHGlobal(information);
                if (token != IntPtr.Zero)
                    CloseHandle(token);
            }
        }
    }
}
'@
}

function Get-WindowsReleaseIntegrityRid {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory = $true)]
        [ValidateNotNullOrEmpty()]
        [string] $Path
    )

    $item = Get-Item -LiteralPath $Path -Force -ErrorAction Stop
    if ($item.PSProvider.Name -ne 'FileSystem' -or
        ($item -isnot [System.IO.FileInfo] -and $item -isnot [System.IO.DirectoryInfo])) {
        throw "The integrity path must be an existing filesystem file or directory: '$Path'."
    }

    return [WindowsReleaseIntegrity.NativeMethods]::GetPathIntegrityRid($item.FullName)
}

function Get-WindowsReleaseProcessIntegrityRid {
    [CmdletBinding()]
    param()

    return [WindowsReleaseIntegrity.NativeMethods]::GetProcessIntegrityRid()
}

function Assert-WindowsReleaseIntegrity {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory = $true)]
        [ValidateNotNullOrEmpty()]
        [string] $Path
    )

    $rid = Get-WindowsReleaseIntegrityRid -Path $Path
    if ($rid -lt 8192) {
        throw (("Low-integrity path '{0}' (integrity RID {1}; Medium is 8192) cannot be published as a Windows release. " +
            "Use a normal Medium-integrity or higher output directory, or export the file with Export-WindowsReleaseFile from a Medium-integrity shell. " +
            "This is an integrity-label issue, not an administrator-privilege problem.") -f $Path, $rid)
    }
}

function Export-WindowsReleaseFile {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory = $true)]
        [ValidateNotNullOrEmpty()]
        [string] $Source,

        [Parameter(Mandatory = $true)]
        [ValidateNotNullOrEmpty()]
        [string] $Destination,

        [Parameter(Mandatory = $true)]
        [ValidatePattern('^[a-fA-F0-9]{64}$')]
        [string] $ExpectedSHA256
    )

    $processRid = Get-WindowsReleaseProcessIntegrityRid
    if ($processRid -lt 8192) {
        throw (("The current process has low integrity (RID {0}; Medium is 8192) and cannot export a Windows release. " +
            "Use a Medium-integrity shell and a normal output directory. This is an integrity-label issue, not an administrator-privilege problem.") -f $processRid)
    }

    $sourceItem = Get-Item -LiteralPath $Source -Force -ErrorAction Stop
    if ($sourceItem.PSProvider.Name -ne 'FileSystem' -or $sourceItem -isnot [System.IO.FileInfo]) {
        throw "The export source must be an existing filesystem file: '$Source'."
    }
    $sourcePath = $sourceItem.FullName

    $provider = $null
    $drive = $null
    $destinationPath = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath(
        $Destination, [ref] $provider, [ref] $drive)
    if ($provider.Name -ne 'FileSystem') {
        throw "The export destination must be a filesystem file: '$Destination'."
    }
    $destinationName = [System.IO.Path]::GetFileName($destinationPath)
    if ([string]::IsNullOrEmpty($destinationName) -or
        $destinationPath.IndexOf(':', [System.IO.Path]::GetPathRoot($destinationPath).Length) -ge 0 -or
        $destinationName.IndexOfAny([System.IO.Path]::GetInvalidFileNameChars()) -ge 0) {
        throw "The export destination must name a new regular file, not an alternate data stream: '$Destination'."
    }
    $destinationParent = [System.IO.Path]::GetDirectoryName($destinationPath)
    if ([string]::IsNullOrEmpty($destinationParent)) {
        throw "The export destination must have an existing parent directory: '$Destination'."
    }
    $parentItem = Get-Item -LiteralPath $destinationParent -Force -ErrorAction Stop
    if ($parentItem -isnot [System.IO.DirectoryInfo]) {
        throw "The export destination parent must be an existing directory: '$destinationParent'."
    }
    Assert-WindowsReleaseIntegrity -Path $parentItem.FullName

    if (Test-Path -LiteralPath $destinationPath -ErrorAction Stop) {
        throw "The export destination already exists; only a new file is allowed: '$destinationPath'."
    }

    $sourceStream = $null
    $destinationStream = $null
    $sha256 = $null
    $created = $false
    $completed = $false
    try {
        # Open only byte streams: the destination receives its normal inherited security.
        $sourceStream = [System.IO.File]::Open($sourcePath,
            [System.IO.FileMode]::Open, [System.IO.FileAccess]::Read, [System.IO.FileShare]::Read)
        $sha256 = [System.Security.Cryptography.SHA256]::Create()
        $sourceHash = [System.BitConverter]::ToString($sha256.ComputeHash($sourceStream)).Replace('-', '').ToLowerInvariant()
        if (-not [System.String]::Equals($sourceHash, $ExpectedSHA256, [System.StringComparison]::OrdinalIgnoreCase)) {
            throw "Source SHA256 '$sourceHash' does not match ExpectedSHA256 '$ExpectedSHA256'; no destination file was created for '$sourcePath'."
        }

        $sourceStream.Position = 0
        $destinationStream = [System.IO.File]::Open($destinationPath,
            [System.IO.FileMode]::CreateNew, [System.IO.FileAccess]::ReadWrite, [System.IO.FileShare]::None)
        $created = $true
        $sourceStream.CopyTo($destinationStream)
        $destinationStream.Flush($true)
        $bytes = $destinationStream.Length

        $destinationStream.Position = 0
        $destinationHash = [System.BitConverter]::ToString($sha256.ComputeHash($destinationStream)).Replace('-', '').ToLowerInvariant()
        if (-not [System.String]::Equals($destinationHash, $ExpectedSHA256, [System.StringComparison]::OrdinalIgnoreCase) -or
            -not [System.String]::Equals($destinationHash, $sourceHash, [System.StringComparison]::OrdinalIgnoreCase) -or
            $bytes -ne $sourceStream.Length) {
            throw "SHA256 or byte-count verification failed for the exported file: '$destinationPath'."
        }

        $integrityRid = Get-WindowsReleaseIntegrityRid -Path $destinationPath
        if ($integrityRid -lt 8192) {
            throw (("The new export still has low integrity (RID {0}) and cannot be published. " +
                "Choose a normal Medium-integrity or higher output directory; this is not an administrator-privilege problem.") -f $integrityRid)
        }
        $completed = $true
    }
    finally {
        if ($null -ne $sha256) { $sha256.Dispose() }
        if ($null -ne $destinationStream) { $destinationStream.Dispose() }
        if ($null -ne $sourceStream) { $sourceStream.Dispose() }
        if ($created -and -not $completed) {
            # Remove only the new, incomplete file created by this invocation.
            [System.IO.File]::Delete($destinationPath)
        }
    }

    return [pscustomobject][ordered]@{
        SourcePath = $sourcePath
        DestinationPath = $destinationPath
        Sha256 = $sourceHash
        Bytes = $bytes
        IntegrityRid = $integrityRid
    }
}
