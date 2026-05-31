package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const cacheFileName = "hermes-last-commit-message.json"

type Entry struct {
	Message     string    `json:"message"`
	Files       []string  `json:"files"`
	Fingerprint string    `json:"fingerprint"`
	CreatedAt   time.Time `json:"created_at"`
}

func Path() string {
	return filepath.Join(os.TempDir(), cacheFileName)
}

func NewEntry(message string, files []string, diff string) Entry {
	normalizedFiles := normalizeFiles(files)
	return Entry{
		Message:     message,
		Files:       normalizedFiles,
		Fingerprint: Fingerprint(normalizedFiles, diff),
		CreatedAt:   time.Now(),
	}
}

func LoadMatching(files []string, diff string) (Entry, bool, error) {
	content, err := os.ReadFile(Path())
	if err != nil {
		if os.IsNotExist(err) {
			return Entry{}, false, nil
		}
		return Entry{}, false, err
	}

	var entry Entry
	if err := json.Unmarshal(content, &entry); err != nil {
		return Entry{}, false, err
	}

	normalizedFiles := normalizeFiles(files)
	if entry.Fingerprint != Fingerprint(normalizedFiles, diff) {
		return Entry{}, false, nil
	}

	return entry, true, nil
}

func Save(entry Entry) error {
	content, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(Path(), content, 0o600)
}

func Clear() error {
	err := os.Remove(Path())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func Fingerprint(files []string, diff string) string {
	hash := sha256.New()
	hash.Write([]byte(strings.Join(normalizeFiles(files), "\n")))
	hash.Write([]byte("\n---diff---\n"))
	hash.Write([]byte(diff))
	return hex.EncodeToString(hash.Sum(nil))
}

func normalizeFiles(files []string) []string {
	normalized := append([]string(nil), files...)
	sort.Strings(normalized)
	return normalized
}
