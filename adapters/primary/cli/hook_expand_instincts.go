package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"time"

	"mem/adapters/secondary/persistence"
	"mem/domain"
)

const instinctReceiptPrefix = ".expand-instinct-"

// The receipt is scoped to a single invocation in a real host conversation.
// It contains only the canonical command label, not command arguments or IDs.
func instinctReceiptPath(root, agent, session, invocation string) string {
	if session == "" || invocation == "" {
		return ""
	}
	h := sha256.New()
	for _, part := range []string{agent, session, invocation} {
		// A digest per field makes the tuple unambiguous, even for opaque IDs.
		digest := sha256.Sum256([]byte(part))
		_, _ = h.Write(digest[:])
	}
	return filepath.Join(root, persistence.MemDir, instinctReceiptPrefix+hex.EncodeToString(h.Sum(nil)))
}

func saveInstinctReceipt(path, command string) {
	_, label := domain.CommandInstinctPattern(command)
	if label == "" || os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return
	}
	_, writeErr := io.WriteString(f, label)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path)
	}
}

func takeInstinctReceipt(path string, now time.Time) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	info, statErr := f.Stat()
	if statErr != nil || !info.Mode().IsRegular() || info.Size() > 80 || now.Sub(info.ModTime()) > expandMarkerTTL {
		_ = f.Close()
		return ""
	}
	data, readErr := io.ReadAll(io.LimitReader(f, 81))
	closeErr := f.Close()
	// Unlink claims the receipt. Only one competing PostTool may observe it.
	if readErr != nil || closeErr != nil || os.Remove(path) != nil {
		return ""
	}
	label := string(data)
	key, canonical := domain.CommandInstinctPattern(label)
	if key == "" || label != canonical {
		return ""
	}
	return label
}
