package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/proto/waE2E"
	"github.com/polymorfa/hypermeow/types"
	"github.com/polymorfa/hypermeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestStatusFromEventKeepsSenderAndMediaOutOfChats(t *testing.T) {
	now := time.Now()
	sender := types.NewJID("628111", types.DefaultUserServer)
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: types.StatusBroadcastJID, Sender: sender},
			ID:            "status-media", Timestamp: now, PushName: "Rani",
		},
		Message: &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
			Caption: proto.String("Pagi semua"), Mimetype: proto.String("image/jpeg"),
		}},
	}
	status, ok := statusFromEvent(evt)
	if !ok {
		t.Fatal("media status was ignored")
	}
	if status.ID != "status-media" || status.Sender != sender.String() || status.SenderName != "Rani" ||
		!strings.Contains(status.Text, "Pagi semua") || status.MediaType != "image" || status.MediaMIME != "image/jpeg" ||
		len(status.RawMessage) == 0 || status.ExpiresAt.Sub(now) != statusLifetime {
		t.Fatalf("unexpected status: %#v", status)
	}
}

func TestHandleEventRoutesStatusWithoutChat(t *testing.T) {
	store, err := OpenChatStore(filepath.Join(t.TempDir(), "chats.json"))
	if err != nil {
		t.Fatal(err)
	}
	client := &WhatsAppClient{store: store}
	sender := types.NewJID("628111", types.DefaultUserServer)
	client.handleEvent(&events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: types.StatusBroadcastJID, Sender: sender},
			ID:            "status-routed", Timestamp: time.Now(), PushName: "Rani",
		},
		Message: &waE2E.Message{Conversation: proto.String("Status teks")},
	})
	if len(store.Chats()) != 0 {
		t.Fatalf("status entered normal chats: %#v", store.Chats())
	}
	statuses := store.Statuses()
	if len(statuses) != 1 || statuses[0].ID != "status-routed" || statuses[0].Text != "Status teks" {
		t.Fatalf("status event was not routed: %#v", statuses)
	}
}

func TestDownloadStatusMediaPersistsPrivateCache(t *testing.T) {
	store, err := OpenChatStore(filepath.Join(t.TempDir(), "chats.json"))
	if err != nil {
		t.Fatal(err)
	}
	sender := types.NewJID("628111", types.DefaultUserServer)
	raw, err := proto.Marshal(&waE2E.Message{ImageMessage: &waE2E.ImageMessage{
		Mimetype: proto.String("image/png"), DirectPath: proto.String("/status/path"), MediaKey: []byte("key"),
	}})
	if err != nil {
		t.Fatal(err)
	}
	status := Status{ID: "status-download", Sender: sender.String(), SenderName: "Rani", Timestamp: time.Now(), ExpiresAt: time.Now().Add(time.Hour), MediaType: "image", MediaMIME: "image/png", RawMessage: raw}
	if err := store.AddStatus(status); err != nil {
		t.Fatal(err)
	}
	data := testPNG(t)
	download := func(_ context.Context, downloadable whatsmeow.DownloadableMessage) ([]byte, error) {
		if _, ok := downloadable.(*waE2E.ImageMessage); !ok {
			t.Fatalf("wrong status downloadable: %T", downloadable)
		}
		return data, nil
	}
	path, err := downloadStatusMedia(context.Background(), store, status, download)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != filepath.Join(filepath.Dir(store.path), "media") || filepath.Ext(path) != ".png" {
		t.Fatalf("wrong status media path: %q", path)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("status media is not private: %v %v", err, info)
	}
	statuses := store.Statuses()
	if len(statuses) != 1 || statuses[0].MediaPath != path || statuses[0].MediaMIME != "image/png" {
		t.Fatalf("status media metadata not persisted: %#v", statuses)
	}
}

func TestSendStatusTextBroadcastsAndCaches(t *testing.T) {
	store, err := OpenChatStore(filepath.Join(t.TempDir(), "chats.json"))
	if err != nil {
		t.Fatal(err)
	}
	self := types.NewJID("628999", types.DefaultUserServer)
	send := func(_ context.Context, recipient types.JID, message *waE2E.Message) (whatsmeow.SendResponse, error) {
		if recipient != types.StatusBroadcastJID || message.GetConversation() != "Halo status" {
			t.Fatalf("wrong status broadcast: recipient=%s message=%#v", recipient, message)
		}
		return whatsmeow.SendResponse{ID: "status-text-1", Timestamp: time.Now()}, nil
	}
	if err := sendStatusText(context.Background(), store, self, "Halo status", send); err != nil {
		t.Fatal(err)
	}
	statuses := store.Statuses()
	if len(statuses) != 1 || statuses[0].ID != "status-text-1" || statuses[0].Sender != self.String() || statuses[0].SenderName != "Kamu" || !statuses[0].Viewed {
		t.Fatalf("sent status was not cached: %#v", statuses)
	}
	if len(store.Chats()) != 0 {
		t.Fatalf("status polluted chat list: %#v", store.Chats())
	}
}

func TestSendStatusMediaBuildsImageStatus(t *testing.T) {
	store, err := OpenChatStore(filepath.Join(t.TempDir(), "chats.json"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "status.png")
	if err := os.WriteFile(path, testPNG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	upload := func(_ context.Context, data []byte, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
		if mediaType != whatsmeow.MediaImage || len(data) == 0 {
			t.Fatalf("wrong status upload: %v %d", mediaType, len(data))
		}
		return fakeUploadResponse(), nil
	}
	send := func(_ context.Context, recipient types.JID, message *waE2E.Message) (whatsmeow.SendResponse, error) {
		if recipient != types.StatusBroadcastJID || message.GetImageMessage() == nil || message.GetImageMessage().GetCaption() != "Pagi" {
			t.Fatalf("wrong status media: recipient=%s message=%#v", recipient, message)
		}
		return whatsmeow.SendResponse{ID: "status-media-1", Timestamp: time.Now()}, nil
	}
	if err := sendStatusMedia(context.Background(), store, types.NewJID("628999", types.DefaultUserServer), path, "Pagi", upload, send); err != nil {
		t.Fatal(err)
	}
	statuses := store.Statuses()
	if len(statuses) != 1 || statuses[0].MediaType != "image" || statuses[0].MediaPath != path || !strings.Contains(statuses[0].Text, "Pagi") {
		t.Fatalf("media status was not cached: %#v", statuses)
	}
}
