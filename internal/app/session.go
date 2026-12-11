package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/polymorfa/hypermeow/store/sqlstore"
	waLog "github.com/polymorfa/hypermeow/util/log"
	_ "modernc.org/sqlite"
)

// Session owns the shared WhatsApp client, encrypted-login database, and chat
// cache. Both the terminal and desktop frontends use this exact lifecycle.
type Session struct {
	Client    *WhatsAppClient
	Store     *ChatStore
	db        *sql.DB
	container *sqlstore.Container
	closeOnce sync.Once
	closeErr  error
}

func DefaultDataDirectory() (string, error) {
	if dir := os.Getenv("WHATSFUWA_DATA_DIR"); dir != "" {
		return dir, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("menemukan folder konfigurasi: %w", err)
	}
	return filepath.Join(base, "whatsfuwa"), nil
}

func OpenSession(dataDir string, logger waLog.Logger) (*Session, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("buat folder data: %w", err)
	}
	if err := os.Chmod(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("mengamankan folder data: %w", err)
	}
	dbPath := filepath.Join(dataDir, "session.db")
	// modernc.org/sqlite registers the pure-Go driver as "sqlite". whatsmeow
	// still receives its own SQLite dialect name ("sqlite3") for SQL generation.
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath)+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("buka database sesi: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	container := sqlstore.NewWithDB(db, "sqlite3", nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := repairPartialSchemaUpgrades(ctx, db); err != nil {
		db.Close()
		container.Close()
		return nil, fmt.Errorf("memperbaiki database sesi: %w", err)
	}
	if err := container.Upgrade(ctx); err != nil {
		db.Close()
		container.Close()
		return nil, fmt.Errorf("inisialisasi database sesi: %w", err)
	}
	if err := os.Chmod(dbPath, 0o600); err != nil {
		container.Close()
		db.Close()
		return nil, fmt.Errorf("mengamankan database sesi: %w", err)
	}
	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		container.Close()
		db.Close()
		return nil, fmt.Errorf("memuat sesi WhatsApp: %w", err)
	}
	chatStore, err := OpenChatStore(filepath.Join(dataDir, "chats.json"))
	if err != nil {
		container.Close()
		db.Close()
		return nil, fmt.Errorf("membuka cache chat: %w", err)
	}
	if err := chatStore.Save(); err != nil {
		container.Close()
		db.Close()
		return nil, fmt.Errorf("menyiapkan cache chat: %w", err)
	}
	if logger == nil {
		logger = waLog.Noop
	}
	client := NewWhatsAppClient(device, logger, chatStore)
	client.Client.EnableAutoReconnect = true
	client.Client.InitialAutoReconnect = true
	// Jangan unduh arsip penuh saat login; media dimuat atas permintaan pengguna.
	client.Client.ManualHistorySyncDownload = true
	client.Client.AutomaticMessageRerequestFromPhone = true
	return &Session{Client: client, Store: chatStore, db: db, container: container}, nil
}

func (s *Session) Close() error {
	if s == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		if s.Client != nil {
			s.Client.Disconnect()
		}
		if s.Store != nil {
			s.closeErr = errors.Join(s.closeErr, s.Store.Save())
		}
		if s.container != nil {
			s.container.Close()
		}
		if s.db != nil {
			s.closeErr = errors.Join(s.closeErr, s.db.Close())
		}
	})
	return s.closeErr
}

// ResetDevice removes a logged-out companion registration and replaces the
// client's device store with a blank one so QR pairing can start again.
func (s *Session) ResetDevice(ctx context.Context) error {
	if s == nil || s.Client == nil || s.Client.Client == nil || s.container == nil {
		return fmt.Errorf("sesi WhatsApp belum siap")
	}
	old := s.Client.Client.Store
	if old == nil {
		return fmt.Errorf("device store tidak tersedia")
	}
	if !old.Deleted && old.ID != nil {
		if err := old.Delete(ctx); err != nil {
			return fmt.Errorf("menghapus sesi lama: %w", err)
		}
	}
	fresh, err := s.container.GetFirstDevice(ctx)
	if err != nil {
		return fmt.Errorf("menyiapkan perangkat baru: %w", err)
	}
	s.Client.Client.Store = fresh
	return nil
}
