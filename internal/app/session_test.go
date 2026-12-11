package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/polymorfa/hypermeow/proto/waAdv"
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

func TestDefaultDataDirectoryOverride(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "portable")
	t.Setenv("WHATSFUWA_DATA_DIR", custom)
	got, err := DefaultDataDirectory()
	if err != nil || got != custom {
		t.Fatalf("DefaultDataDirectory = %q, %v", got, err)
	}
}
