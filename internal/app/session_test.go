package app

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/polymorfa/hypermeow/proto/waAdv"
	"github.com/polymorfa/hypermeow/store/sqlstore"
	"github.com/polymorfa/hypermeow/types"
)

func TestOpenSessionSharedByUIs(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private-data")
	session, err := OpenSession(dir, nil)
	if err != nil {
		t.Fatalf("OpenSession: %v", err)
	}
	if session.Client == nil || session.Client.Client == nil || session.Store == nil {
		t.Fatal("session must expose a connected-capable client and chat store")
	}
	if err := session.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	info, err := os.Stat(dir)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("private data directory = %v, %v", info, err)
	}
	for _, name := range []string{"session.db", "chats.json"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%s mode = %v, %v", name, info, err)
		}
	}
}

func TestResetDeviceReplacesLoggedOutStore(t *testing.T) {
	session, err := OpenSession(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	old := session.Client.Client.Store
	jid := types.NewJID("123456789", types.DefaultUserServer)
	old.ID = &jid
	old.Account = &waAdv.ADVSignedDeviceIdentity{
		Details:             []byte{0},
		AccountSignatureKey: make([]byte, 32),
		AccountSignature:    make([]byte, 64),
		DeviceSignature:     make([]byte, 64),
	}
	if err := old.Save(ctx); err != nil {
		t.Fatalf("save logged-out device: %v", err)
	}
	if err := session.ResetDevice(ctx); err != nil {
		t.Fatalf("ResetDevice: %v", err)
	}
	fresh := session.Client.Client.Store
	if fresh == old || fresh.Deleted || fresh.ID != nil {
		t.Fatalf("logged-out device was not replaced: old=%p fresh=%p deleted=%v id=%v", old, fresh, fresh.Deleted, fresh.ID)
	}
}

func TestOpenSessionRepairsPartiallyAppliedV19Migration(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "session.db")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath)+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	container := sqlstore.NewWithDB(db, "sqlite3", nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := container.Upgrade(ctx); err != nil {
		cancel()
		container.Close()
		t.Fatal(err)
	}
	// Recreate the partial v18 -> v19 state left by SQLite when the version
	// update fails after ALTER TABLE already committed.
	for _, query := range []string{
		"UPDATE whatsmeow_version SET version = 18, compat = 8",
		"ALTER TABLE whatsmeow_device DROP COLUMN is_hosted",
		"ALTER TABLE whatsmeow_event_buffer DROP COLUMN group_status",
		"DROP TABLE whatsmeow_kyber_state",
		"DROP TABLE whatsmeow_kyber_pre_keys",
	} {
		if _, err := db.ExecContext(ctx, query); err != nil {
			cancel()
			container.Close()
			t.Fatalf("%s: %v", query, err)
		}
	}
	container.Close()
	cancel()

	session, err := OpenSession(dir, nil)
	if err != nil {
		t.Fatalf("OpenSession on partially applied schema: %v", err)
	}
	defer session.Close()
	var version int
	if err := session.db.QueryRow("SELECT version FROM whatsmeow_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version < 22 {
		t.Fatalf("schema version after repair = %d, want >= 22", version)
	}
}

func TestDefaultDataDirectoryOverride(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "portable")
	t.Setenv("WHATSFUWA_DATA_DIR", custom)
	got, err := DefaultDataDirectory()
	if err != nil || got != custom {
		t.Fatalf("DefaultDataDirectory = %q, %v", got, err)
	}
}
