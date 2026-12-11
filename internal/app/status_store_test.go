package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/polymorfa/hypermeow/types"
)

func TestStatusStorePersistsPrunesAndMarksViewed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chats.json")
	store, err := OpenChatStore(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Truncate(time.Second)
	sender := types.NewJID("628111", types.DefaultUserServer)
	status := Status{
		ID: "status-1", Sender: sender.String(), SenderName: "Rani",
		Text: "Halo dari status", Timestamp: now, MediaType: "image", MediaMIME: "image/webp",
	}
	if err := store.AddStatus(status); err != nil {
		t.Fatal(err)
	}
	if err := store.AddStatus(status); err != nil {
		t.Fatal(err)
	}
	if err := store.AddStatus(Status{ID: "expired", Sender: sender.String(), Text: "lama", Timestamp: now.Add(-25 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	statuses := store.Statuses()
	if len(statuses) != 1 || statuses[0].ID != "status-1" || statuses[0].ExpiresAt.Sub(now) != 24*time.Hour {
		t.Fatalf("unexpected statuses: %#v", statuses)
	}
	if err := store.MarkStatusViewed("status-1"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetStatusMediaPath(sender.String(), "status-1", "/private/media/status.webp", "image/webp"); err != nil {
		t.Fatal(err)
	}
	reloaded, err := OpenChatStore(path)
	if err != nil {
		t.Fatal(err)
	}
	statuses = reloaded.Statuses()
	if len(statuses) != 1 || !statuses[0].Viewed || statuses[0].MediaPath != "/private/media/status.webp" || statuses[0].SenderName != "Rani" {
		t.Fatalf("status metadata was not persisted: %#v", statuses)
	}
}
