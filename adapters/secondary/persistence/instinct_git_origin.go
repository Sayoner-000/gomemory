package persistence

import (
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// InstinctGitCommonDir is deliberately stricter than FindProjectRoot: it
// verifies Git provenance for learning without changing local project identity.
func InstinctGitCommonDir(root string) (string, bool) {
	gitPath := filepath.Join(root, ".git")
	info, err := os.Stat(gitPath)
	if err != nil {
		return "", false
	}
	gitDir := gitPath
	if !info.IsDir() {
		text, ok := readGitMetadata(gitPath)
		path, found := strings.CutPrefix(text, "gitdir:")
		path = strings.TrimSpace(path)
		if !ok || !found || path == "" {
			return "", false
		}
		gitDir = resolveGitMetadataPath(root, path)
	}
	if !validGitHead(filepath.Join(gitDir, "HEAD")) {
		return "", false
	}
	common := gitDir
	commonFile := filepath.Join(gitDir, "commondir")
	if _, err := os.Lstat(commonFile); err == nil {
		path, ok := readGitMetadata(commonFile)
		if !ok || path == "" {
			return "", false
		}
		common = resolveGitMetadataPath(gitDir, path)
	} else if !os.IsNotExist(err) {
		return "", false
	}
	if !gitMetadataDir(filepath.Join(common, "objects")) ||
		(!gitMetadataDir(filepath.Join(common, "refs")) && !gitMetadataDir(filepath.Join(common, "reftable"))) {
		return "", false
	}
	abs, err := filepath.Abs(common)
	if err != nil {
		return "", false
	}
	physical, err := filepath.EvalSymlinks(abs)
	return physical, err == nil
}

func gitMetadataDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func resolveGitMetadataPath(dir, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(dir, path)
}

func validGitHead(path string) bool {
	text, ok := readGitMetadata(path)
	if !ok {
		return false
	}
	if ref, found := strings.CutPrefix(text, "ref: refs/"); found {
		return ref != "" && !strings.ContainsAny(ref, " \t\\") && !strings.Contains(ref, "..")
	}
	if len(text) != 40 && len(text) != 64 {
		return false
	}
	_, err := hex.DecodeString(text)
	return err == nil
}

func readGitMetadata(path string) (string, bool) {
	const maxGitMetadata = 4096
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxGitMetadata {
		return "", false
	}
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxGitMetadata+1))
	text := strings.TrimRight(string(data), "\r\n")
	return text, err == nil && len(data) <= maxGitMetadata && !strings.ContainsAny(text, "\x00\r\n")
}
