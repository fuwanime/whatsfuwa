package app

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/proto/waE2E"
	"github.com/polymorfa/hypermeow/types"
)

func testWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRhwAAABXRUJQVlA4TA8AAAAvAUAAAAcQ/Y/+ByKi/wEA")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSendStickerBuildsMessageAndCachesFile(t *testing.T) {
	store, err := OpenChatStore(filepath.Join(t.TempDir(), "chats.json"))
	if err != nil {
		t.Fatal(err)
	}
	jid := types.NewJID("628123456789", types.DefaultUserServer)
	path := filepath.Join(t.TempDir(), "sticker.webp")
	data := testWebP(t)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	uploaded := false
	upload := func(_ context.Context, got []byte, mediaType whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
		uploaded = true
		if mediaType != whatsmeow.MediaImage || string(got) != string(data) {
			t.Fatalf("wrong sticker upload: type=%v bytes=%d", mediaType, len(got))
		}
		return fakeUploadResponse(), nil
	}
	send := func(_ context.Context, recipient types.JID, message *waE2E.Message) (whatsmeow.SendResponse, error) {
		if recipient != jid {
			t.Fatalf("sticker recipient = %s", recipient)
		}
		sticker := message.GetStickerMessage()
		if sticker == nil || sticker.GetMimetype() != "image/webp" || sticker.GetWidth() != 2 || sticker.GetHeight() != 2 || sticker.GetIsAnimated() {
			t.Fatalf("wrong sticker message: %#v", sticker)
		}
		if sticker.GetURL() != fakeUploadResponse().URL {
			t.Fatalf("upload data missing from sticker: %#v", sticker)
		}
		return whatsmeow.SendResponse{ID: "sticker-1", Timestamp: time.Now()}, nil
	}
	sent, err := sendSticker(context.Background(), store, jid, path, nil, upload, send)
	if !sent || err != nil || !uploaded {
		t.Fatalf("sticker send failed: sent=%v uploaded=%v err=%v", sent, uploaded, err)
	}
	messages := store.Chats()[0].Messages
	if len(messages) != 1 || messages[0].MediaType != "sticker" || messages[0].MediaPath != path || messages[0].MediaMIME != "image/webp" || len(messages[0].RawMessage) == 0 {
		t.Fatalf("sticker was not cached: %#v", messages)
	}
}

func TestSendStickerRejectsNonWebPBeforeUpload(t *testing.T) {
	store, err := OpenChatStore(filepath.Join(t.TempDir(), "chats.json"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "fake.webp")
	if err := os.WriteFile(path, testPNG(t), 0o600); err != nil {
		t.Fatal(err)
	}
	called := false
	upload := func(context.Context, []byte, whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
		called = true
		return fakeUploadResponse(), nil
	}
	sent, err := sendSticker(context.Background(), store, types.NewJID("6281", types.DefaultUserServer), path, nil, upload, nil)
	if sent || err == nil || !strings.Contains(strings.ToLower(err.Error()), "webp") || called {
		t.Fatalf("invalid sticker accepted: sent=%v called=%v err=%v", sent, called, err)
	}
}
