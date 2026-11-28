package dsh

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// These are complete, unmodified upstream packages and their production
// dependency closure. The archive contains each package's original license.
// Rebuild only with vendor_remotion.mjs and an explicitly selected source.
//
//go:embed native_remotion_vendor.zip
var remotionVendorArchive []byte

//go:embed native_remotion_vendor.json
var remotionVendorManifest []byte

func stageRemotionRuntime(adapterDir string) (string, error) {
	var manifest struct {
		ArchiveSHA256 string `json:"archiveSHA256"`
		Files         int    `json:"files"`
		UnpackedBytes int64  `json:"unpackedBytes"`
	}
	if err := json.Unmarshal(remotionVendorManifest, &manifest); err != nil {
		return "", fmt.Errorf("dsh: decode embedded Remotion manifest: %w", err)
	}
	digest := sha256.Sum256(remotionVendorArchive)
	hash := hex.EncodeToString(digest[:])
	if manifest.ArchiveSHA256 != hash || manifest.Files < 1 || manifest.Files > 4096 || manifest.UnpackedBytes > 32<<20 {
		return "", fmt.Errorf("dsh: invalid embedded Remotion distribution")
	}
	final := filepath.Join(adapterDir, "remotion-"+hash[:16])
	complete := func() bool {
		info, err := os.Lstat(final)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return false
		}
		marker := filepath.Join(final, ".complete")
		info, err = os.Lstat(marker)
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
		data, err := os.ReadFile(marker)
		return err == nil && string(data) == hash+"\n"
	}
	if complete() {
		return final, nil
	}
	if _, err := os.Lstat(final); !os.IsNotExist(err) {
		return "", fmt.Errorf("dsh: refusing incomplete or linked Remotion runtime at %s", final)
	}
	if err := os.MkdirAll(adapterDir, 0o700); err != nil {
		return "", err
	}
	temporary, err := os.MkdirTemp(adapterDir, ".remotion-stage-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temporary)
	archive, err := zip.NewReader(bytes.NewReader(remotionVendorArchive), int64(len(remotionVendorArchive)))
	if err != nil {
		return "", err
	}
	if len(archive.File) != manifest.Files {
		return "", fmt.Errorf("dsh: Remotion archive file count mismatch")
	}
	var total int64
	for _, file := range archive.File {
		name := file.Name
		if path.Clean(name) != name || !strings.HasPrefix(name, "node_modules/") || strings.ContainsAny(name, "\\:") || file.Mode()&os.ModeSymlink != 0 || file.FileInfo().IsDir() {
			return "", fmt.Errorf("dsh: unsafe Remotion archive entry %q", name)
		}
		if file.UncompressedSize64 > 16<<20 || total+int64(file.UncompressedSize64) > manifest.UnpackedBytes {
			return "", fmt.Errorf("dsh: Remotion archive exceeds bounds")
		}
		total += int64(file.UncompressedSize64)
		target := filepath.Join(temporary, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return "", err
		}
		source, err := file.Open()
		if err != nil {
			return "", err
		}
		destination, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			source.Close()
			return "", err
		}
		_, copyErr := io.Copy(destination, io.LimitReader(source, int64(file.UncompressedSize64)+1))
		closeErr := destination.Close()
		source.Close()
		if copyErr != nil {
			return "", copyErr
		}
		if closeErr != nil {
			return "", closeErr
		}
	}
	if total != manifest.UnpackedBytes {
		return "", fmt.Errorf("dsh: Remotion archive byte count mismatch")
	}
	if err := os.WriteFile(filepath.Join(temporary, ".complete"), []byte(hash+"\n"), 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(temporary, final); err != nil && !complete() {
		return "", fmt.Errorf("dsh: publish Remotion runtime: %w", err)
	}
	return final, nil
}
