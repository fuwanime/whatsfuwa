package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	whatsmeow "github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/types"
)

func avatarTestPNG(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAIAAAACCAYAAABytg0kAAAAFElEQVR42mP8z8Dwn4GBgYGJAQoAHgQCAZ7f1WQAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestAvatarCacheNegativeCachesHiddenPicture(t *testing.T) {
	dataDir := t.TempDir()
	store, err := openAvatarStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	jid := types.NewJID("628123456789", types.DefaultUserServer)
	fetches, downloads := 0, 0
	fetch := func(context.Context, types.JID, string) (*types.ProfilePictureInfo, error) {
		fetches++
		return nil, whatsmeow.ErrProfilePictureNotSet
	}
	download := func(context.Context, string) ([]byte, string, error) {
		downloads++
		return nil, "", nil
	}
	for attempt := 0; attempt < 2; attempt++ {
		dataURL, err := store.resolve(context.Background(), jid, fetch, download)
		if err != nil || dataURL != "" {
			t.Fatalf("hidden avatar attempt %d: data=%q err=%v", attempt, dataURL, err)
		}
	}
	if fetches != 1 || downloads != 0 {
		t.Fatalf("hidden avatar was not negatively cached: fetches=%d downloads=%d", fetches, downloads)
	}
	entry, ok := store.entries[jid.String()]
	if !ok || entry.File != "" || entry.FetchedAt.IsZero() {
		t.Fatalf("missing negative cache metadata: %#v", entry)
	}
}

func TestAvatarInvalidateForcesRefetchAndRemovesFile(t *testing.T) {
	dataDir := t.TempDir()
	store, err := openAvatarStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	jid := types.NewJID("628123456789", types.DefaultUserServer)
	image := avatarTestPNG(t)
	fetches := 0
	fetch := func(context.Context, types.JID, string) (*types.ProfilePictureInfo, error) {
		fetches++
		return &types.ProfilePictureInfo{ID: fmt.Sprintf("picture-%d", fetches), URL: "https://example.test/avatar"}, nil
	}
	download := func(context.Context, string) ([]byte, string, error) {
		return image, "image/png", nil
	}
	if _, err := store.resolve(context.Background(), jid, fetch, download); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dataDir, "avatars", "*"))
	if len(files) != 1 {
		t.Fatalf("expected cached avatar file, got %v", files)
	}
	if err := store.invalidate(jid.String()); err != nil {
		t.Fatal(err)
	}
	if files, _ = filepath.Glob(filepath.Join(dataDir, "avatars", "*")); len(files) != 0 {
		t.Fatalf("invalidated avatar file was not removed: %v", files)
	}
	if _, err := store.resolve(context.Background(), jid, fetch, download); err != nil {
		t.Fatal(err)
	}
	if fetches != 2 {
		t.Fatalf("invalidated avatar was not refetched: %d", fetches)
	}
}

func TestAvatarDownloadValidatesTypeAndSize(t *testing.T) {
	image := avatarTestPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(image)
		case "/fake":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("<html>not an image</html>"))
		case "/large":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(make([]byte, avatarMaxBytes+1))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	data, mimeType, err := downloadAvatar(context.Background(), server.URL+"/ok")
	if err != nil || string(data) != string(image) || mimeType != "image/png" {
		t.Fatalf("valid avatar download failed: mime=%q bytes=%d err=%v", mimeType, len(data), err)
	}
	if _, _, err := downloadAvatar(context.Background(), server.URL+"/fake"); err == nil {
		t.Fatal("non-image avatar payload was accepted")
	}
	if _, _, err := downloadAvatar(context.Background(), server.URL+"/large"); err == nil || !strings.Contains(err.Error(), "terlalu besar") {
		t.Fatalf("oversized avatar was accepted: %v", err)
	}
}

func TestAvatarCacheFetchesPreviewAndPersists(t *testing.T) {
	dataDir := t.TempDir()
	store, err := openAvatarStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	jid := types.NewJID("628123456789", types.DefaultUserServer)
	image := avatarTestPNG(t)
	fetches, downloads := 0, 0
	fetch := func(_ context.Context, gotJID types.JID, existingID string) (*types.ProfilePictureInfo, error) {
		fetches++
		if gotJID != jid || existingID != "" {
			t.Fatalf("wrong profile request: jid=%s existing=%q", gotJID, existingID)
		}
		return &types.ProfilePictureInfo{ID: "picture-1", URL: "https://example.test/avatar"}, nil
	}
	download := func(_ context.Context, url string) ([]byte, string, error) {
		downloads++
		if url != "https://example.test/avatar" {
			t.Fatalf("wrong avatar URL: %q", url)
		}
		return image, "image/png", nil
	}
	dataURL, err := store.resolve(context.Background(), jid, fetch, download)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(dataURL, "data:image/png;base64,") {
		t.Fatalf("wrong avatar data URL: %.40q", dataURL)
	}
	if fetches != 1 || downloads != 1 {
		t.Fatalf("expected one fetch/download, got %d/%d", fetches, downloads)
	}
	files, err := filepath.Glob(filepath.Join(dataDir, "avatars", "*"))
	if err != nil || len(files) != 1 {
		t.Fatalf("avatar file missing: %v %v", files, err)
	}
	info, err := os.Stat(files[0])
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("avatar file is not private: %v %v", err, info)
	}
	meta, err := os.Stat(filepath.Join(dataDir, "avatars.json"))
	if err != nil || meta.Mode().Perm() != 0o600 {
		t.Fatalf("avatar metadata is not private: %v %v", err, meta)
	}

	reopened, err := openAvatarStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	cached, err := reopened.resolve(context.Background(), jid, fetch, download)
	if err != nil {
		t.Fatal(err)
	}
	if cached != dataURL || fetches != 1 || downloads != 1 {
		t.Fatalf("cache was not reused after restart: fetches=%d downloads=%d", fetches, downloads)
	}
}
