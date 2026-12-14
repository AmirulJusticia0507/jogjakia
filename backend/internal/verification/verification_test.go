package verification

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNormalizeNIK(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		ok    bool
	}{
		{name: "plain", input: "3404123456789012", want: "3404123456789012", ok: true},
		{name: "separators", input: "3404 1234-5678.9012", want: "3404123456789012", ok: true},
		{name: "too short", input: "340412345678901", ok: false},
		{name: "too long", input: "34041234567890123", ok: false},
		{name: "letters", input: "34041234567890AB", ok: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := NormalizeNIK(test.input)
			if ok != test.ok || got != test.want {
				t.Fatalf("NormalizeNIK(%q) = (%q, %v), want (%q, %v)", test.input, got, ok, test.want, test.ok)
			}
		})
	}
}

func TestNormalizePhone(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		ok    bool
	}{
		{name: "local", input: "0812-3456-7890", want: "+6281234567890", ok: true},
		{name: "country", input: "62 812 3456 7890", want: "+6281234567890", ok: true},
		{name: "plus country", input: "+62 (812) 3456-7890", want: "+6281234567890", ok: true},
		{name: "too short", input: "081234", ok: false},
		{name: "wrong prefix", input: "1234567890", ok: false},
		{name: "not mobile", input: "021234567890", ok: false},
		{name: "letters", input: "0812abc7890", ok: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := NormalizePhone(test.input)
			if ok != test.ok || got != test.want {
				t.Fatalf("NormalizePhone(%q) = (%q, %v), want (%q, %v)", test.input, got, ok, test.want, test.ok)
			}
		})
	}
}

func TestDeriveStatus(t *testing.T) {
	tests := []struct {
		registered bool
		resident   bool
		want       string
	}{
		{true, true, StatusRegisteredResident},
		{false, true, StatusUnregisteredResident},
		{true, false, StatusRegisteredNonResident},
		{false, false, StatusUnregisteredNonResident},
	}
	for _, test := range tests {
		if got := DeriveStatus(test.registered, test.resident); got != test.want {
			t.Fatalf("DeriveStatus(%v, %v) = %q, want %q", test.registered, test.resident, got, test.want)
		}
	}
}

func TestDetectDocument(t *testing.T) {
	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0, 0, 0}
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10, 'J', 'F', 'I', 'F', 0, 1, 1, 0, 0, 1, 0, 1, 0, 0}
	pdf := []byte("%PDF-1.7\n")
	tests := []struct {
		name      string
		data      []byte
		mediaType string
		extension string
	}{
		{name: "png", data: png, mediaType: mediaPNG, extension: ".png"},
		{name: "jpeg", data: jpeg, mediaType: mediaJPEG, extension: ".jpg"},
		{name: "pdf", data: pdf, mediaType: mediaPDF, extension: ".pdf"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mediaType, extension, err := DetectDocument(test.data)
			if err != nil {
				t.Fatalf("DetectDocument returned error: %v", err)
			}
			if mediaType != test.mediaType || extension != test.extension {
				t.Fatalf("DetectDocument = (%q, %q), want (%q, %q)", mediaType, extension, test.mediaType, test.extension)
			}
		})
	}

	if _, _, err := DetectDocument(nil); !errors.Is(err, ErrUnsupportedDocument) {
		t.Fatalf("empty document error = %v, want ErrUnsupportedDocument", err)
	}
	if _, _, err := DetectDocument([]byte("plain text")); !errors.Is(err, ErrUnsupportedDocument) {
		t.Fatalf("text document error = %v, want ErrUnsupportedDocument", err)
	}
	if _, _, err := DetectDocument(make([]byte, MaxDocumentBytes+1)); !errors.Is(err, ErrDocumentTooLarge) {
		t.Fatalf("large document error = %v, want ErrDocumentTooLarge", err)
	}
}

func TestLocalStoreRoundTrip(t *testing.T) {
	root := t.TempDir()
	store, err := NewLocalStore(root)
	if err != nil {
		t.Fatalf("NewLocalStore: %v", err)
	}
	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0, 0, 0}
	key, mediaType, size, err := store.Save(context.Background(), png)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if mediaType != mediaPNG || size != int64(len(png)) {
		t.Fatalf("Save = (%q, %d), want (%q, %d)", mediaType, size, mediaPNG, len(png))
	}
	if !strings.HasPrefix(key, "submissions/") || !strings.HasSuffix(key, ".png") {
		t.Fatalf("generated key %q is not a submissions key", key)
	}
	if strings.Contains(key, "ktp") || strings.Contains(key, "..") {
		t.Fatalf("generated key %q leaks user input", key)
	}
	reader, storedMediaType, err := store.Open(context.Background(), key)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	data, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		t.Fatalf("read stored document: %v", err)
	}
	if string(data) != string(png) || storedMediaType != mediaPNG {
		t.Fatalf("stored document does not round trip")
	}
	if err := store.Delete(context.Background(), key); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, _, err := store.Open(context.Background(), key); !errors.Is(err, ErrInvalidDocumentKey) {
		t.Fatalf("Open deleted document error = %v, want ErrInvalidDocumentKey", err)
	}
}

func TestLocalStoreRejectsTraversalKeys(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStore: %v", err)
	}
	for _, key := range []string{"../secret", "submissions/../../secret", "/etc/passwd", ".", ".."} {
		if _, _, err := store.Open(context.Background(), key); !errors.Is(err, ErrInvalidDocumentKey) {
			t.Fatalf("Open(%q) error = %v, want ErrInvalidDocumentKey", key, err)
		}
	}
}

func TestLocalStoreKeepsModePrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose POSIX file permissions")
	}
	root := t.TempDir()
	store, err := NewLocalStore(root)
	if err != nil {
		t.Fatalf("NewLocalStore: %v", err)
	}
	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0, 0, 0}
	key, _, _, err := store.Save(context.Background(), png)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	info, err := os.Stat(filepath.Join(root, filepath.FromSlash(key)))
	if err != nil {
		t.Fatalf("stat stored document: %v", err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("stored document mode %v permits group or other access", info.Mode().Perm())
	}
}
