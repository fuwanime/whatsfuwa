package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	whatsmeow "github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/types"
)

const (
	avatarCacheVersion = 1
	avatarPreviewTTL   = 6 * time.Hour
	avatarMissingTTL   = time.Hour
	avatarMaxBytes     = 4 << 20
)

type avatarFetcher func(context.Context, types.JID, string) (*types.ProfilePictureInfo, error)
type avatarDownloader func(context.Context, string) ([]byte, string, error)

type avatarEntry struct {
	ID        string    `json:"id,omitempty"`
	File      string    `json:"file,omitempty"`
	MIME      string    `json:"mime,omitempty"`
	FetchedAt time.Time `json:"fetched_at"`
}

type avatarCacheFile struct {
	Version int                    `json:"version"`
	Avatars map[string]avatarEntry `json:"avatars"`
}

type avatarStore struct {
	mu      sync.Mutex
	path    string
	dir     string
	entries map[string]avatarEntry
}

func openAvatarStore(dataDir string) (*avatarStore, error) {
	store := &avatarStore{
		path: filepath.Join(dataDir, "avatars.json"), dir: filepath.Join(dataDir, "avatars"),
		entries: make(map[string]avatarEntry),
	}
	if err := os.MkdirAll(store.dir, 0o700); err != nil {
		return nil, err
	}
	_ = os.Chmod(store.dir, 0o700)
	data, err := os.ReadFile(store.path)
	if err != nil {
		if os.IsNotExist(err) {
			return store, nil
		}
		return nil, err
	}
	var saved avatarCacheFile
	if err := json.Unmarshal(data, &saved); err != nil {
		return nil, fmt.Errorf("membaca cache avatar: %w", err)
	}
	for jid, entry := range saved.Avatars {
		store.entries[jid] = entry
	}
	return store, nil
}

func (s *avatarStore) resolve(ctx context.Context, jid types.JID, fetch avatarFetcher, download avatarDownloader) (string, error) {
	key := jid.String()
	s.mu.Lock()
	entry, found := s.entries[key]
	s.mu.Unlock()

	if found && avatarFresh(entry, time.Now()) {
		if entry.File == "" {
			return "", nil
		}
		if dataURL, err := s.read(entry); err == nil {
			return dataURL, nil
		}
	}

	var stale string
	if found && entry.File != "" {
		stale, _ = s.read(entry)
	}
	info, err := fetch(ctx, jid, entry.ID)
	if err != nil {
		if errors.Is(err, whatsmeow.ErrProfilePictureNotSet) || errors.Is(err, whatsmeow.ErrProfilePictureUnauthorized) {
			if err := s.markMissing(key, entry); err != nil {
				return stale, err
			}
			return "", nil
		}
		if stale != "" {
			return stale, nil
		}
		return "", err
	}
	if info == nil {
		if found {
			entry.FetchedAt = time.Now()
			if err := s.update(key, entry); err != nil {
				return stale, err
			}
		}
		return stale, nil
	}
	if info.URL == "" {
		return stale, fmt.Errorf("URL avatar tidak tersedia")
	}
	data, mimeType, err := download(ctx, info.URL)
	if err != nil {
		if stale != "" {
			return stale, nil
		}
		return "", err
	}
	return s.save(key, info.ID, mimeType, data, stale)
}

func avatarFresh(entry avatarEntry, now time.Time) bool {
	ttl := avatarPreviewTTL
	if entry.File == "" {
		ttl = avatarMissingTTL
	}
	return now.Sub(entry.FetchedAt) < ttl
}

func (s *avatarStore) read(entry avatarEntry) (string, error) {
	if entry.File == "" || filepath.Base(entry.File) != entry.File {
		return "", fmt.Errorf("file avatar tidak valid")
	}
	path := filepath.Join(s.dir, entry.File)
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > avatarMaxBytes {
		return "", fmt.Errorf("ukuran avatar tidak valid")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	mimeType := entry.MIME
	if !strings.HasPrefix(mimeType, "image/") {
		mimeType = "image/jpeg"
	}
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func (s *avatarStore) save(key, id, mimeType string, data []byte, fallback string) (string, error) {
	if len(data) == 0 || len(data) > avatarMaxBytes {
		if fallback != "" {
			return fallback, nil
		}
		return "", fmt.Errorf("ukuran avatar tidak valid")
	}
	mediaType, _, err := mime.ParseMediaType(mimeType)
	if err != nil || !strings.HasPrefix(mediaType, "image/") {
		if fallback != "" {
			return fallback, nil
		}
		return "", fmt.Errorf("tipe avatar tidak didukung")
	}
	digest := sha256.Sum256([]byte(key + "\x00" + id))
	file := hex.EncodeToString(digest[:16]) + avatarExtension(mediaType)
	path := filepath.Join(s.dir, file)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fallback, err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fallback, err
	}
	entry := avatarEntry{ID: id, File: file, MIME: mediaType, FetchedAt: time.Now()}
	if err := s.update(key, entry); err != nil {
		_ = os.Remove(path)
		return fallback, err
	}
	return "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func downloadAvatar(ctx context.Context, url string) ([]byte, string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	response, err := (&http.Client{Timeout: 20 * time.Second}).Do(request)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("unduh avatar: HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, avatarMaxBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > avatarMaxBytes {
		return nil, "", fmt.Errorf("avatar terlalu besar; batas %d MiB", avatarMaxBytes>>20)
	}
	mimeType := http.DetectContentType(data)
	if !strings.HasPrefix(mimeType, "image/") {
		return nil, "", fmt.Errorf("payload avatar bukan gambar")
	}
	return data, mimeType, nil
}

func avatarExtension(mimeType string) string {
	switch mimeType {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ".jpg"
	}
}

func (s *avatarStore) invalidate(key string) error {
	s.mu.Lock()
	previous, found := s.entries[key]
	if found {
		delete(s.entries, key)
		if err := s.saveMetadataLocked(); err != nil {
			s.entries[key] = previous
			s.mu.Unlock()
			return err
		}
	}
	s.mu.Unlock()
	if previous.File != "" && filepath.Base(previous.File) == previous.File {
		_ = os.Remove(filepath.Join(s.dir, previous.File))
	}
	return nil
}

func (s *avatarStore) markMissing(key string, previous avatarEntry) error {
	entry := avatarEntry{FetchedAt: time.Now()}
	if err := s.update(key, entry); err != nil {
		return err
	}
	if previous.File != "" && filepath.Base(previous.File) == previous.File {
		_ = os.Remove(filepath.Join(s.dir, previous.File))
	}
	return nil
}

func (s *avatarStore) update(key string, entry avatarEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	previous, found := s.entries[key]
	s.entries[key] = entry
	if err := s.saveMetadataLocked(); err != nil {
		if found {
			s.entries[key] = previous
		} else {
			delete(s.entries, key)
		}
		return err
	}
	return nil
}

func (s *avatarStore) saveMetadataLocked() error {
	data, err := json.MarshalIndent(avatarCacheFile{Version: avatarCacheVersion, Avatars: s.entries}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
