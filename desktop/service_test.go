package main

import (
	"encoding/base64"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	core "github.com/fuwanime/whatsfuwa/internal/app"
	"github.com/polymorfa/hypermeow/types"
)

func TestDesktopChatsAndMessagesPreserveWorkflowData(t *testing.T) {
	store, err := core.OpenChatStore(t.TempDir() + "/chats.json")
	if err != nil {
		t.Fatal(err)
	}
	jid := types.NewJID("12345", types.GroupServer)
	store.AddChat(jid.String(), "Kelas")
	store.AddMessage(core.ChatMessage{
		ID: "m1", ChatJID: jid.String(), Text: "Foto kelas", Timestamp: time.Unix(100, 0), Unread: true,
		MediaType: "image", Reactions: map[string]string{"6281@s.whatsapp.net": "❤️"},
	}, jid.String())
	service := &DesktopService{session: &core.Session{Store: store}}
	chats := service.Chats()
	if len(chats) != 1 || chats[0].JID != jid.String() || chats[0].Unread != 1 || chats[0].Preview != "Foto kelas" {
		t.Fatalf("unexpected desktop chats: %#v", chats)
	}
	messages := service.Messages(jid.String())
	if len(messages) != 1 || messages[0].MediaType != "image" || messages[0].Reactions["6281@s.whatsapp.net"] != "❤️" {
		t.Fatalf("unexpected desktop messages: %#v", messages)
	}
}

func TestDesktopStatusesExposeExpiryAndViewed(t *testing.T) {
	store, err := core.OpenChatStore(t.TempDir() + "/chats.json")
	if err != nil {
		t.Fatal(err)
	}
	jid := types.NewJID("628111", types.DefaultUserServer)
	if err := store.AddStatus(core.Status{
		ID: "status-1", Sender: jid.String(), SenderName: "Rani", Text: "Pagi", Timestamp: time.Now(),
		MediaType: "image", MediaMIME: "image/jpeg",
	}); err != nil {
		t.Fatal(err)
	}
	service := &DesktopService{session: &core.Session{Store: store}}
	statuses := service.Statuses()
	if len(statuses) != 1 || statuses[0].SenderName != "Rani" || statuses[0].MediaType != "image" || statuses[0].ExpiresAt == 0 || statuses[0].Viewed {
		t.Fatalf("unexpected desktop statuses: %#v", statuses)
	}
	if err := service.MarkStatusViewed("status-1"); err != nil {
		t.Fatal(err)
	}
	if !service.Statuses()[0].Viewed {
		t.Fatal("status viewed state was not updated")
	}
}

func TestInlineMediaDataURLSupportsVideo(t *testing.T) {
	path := t.TempDir() + "/clip.mp4"
	if err := os.WriteFile(path, []byte("fake-mp4"), 0o600); err != nil {
		t.Fatal(err)
	}
	preview, err := encodeMediaPreview(path, "video/mp4", "video", 1024)
	if err != nil {
		t.Fatal(err)
	}
	if preview.MediaType != "video" || preview.MIME != "video/mp4" || !strings.HasPrefix(preview.DataURL, "data:video/mp4;base64,") || preview.Path != path {
		t.Fatalf("unexpected video preview: %#v", preview)
	}
}

func TestInlineMediaRejectsOversizeBeforeEncoding(t *testing.T) {
	path := t.TempDir() + "/large.png"
	if err := os.WriteFile(path, make([]byte, 32), 0o600); err != nil {
		t.Fatal(err)
	}
	if preview, err := encodeMediaPreview(path, "image/png", "image", 31); err == nil || preview.DataURL != "" || !strings.Contains(err.Error(), "terlalu besar") {
		t.Fatalf("oversize inline media accepted: %#v %v", preview, err)
	}
}

func TestDesktopQRCodeIsPNG(t *testing.T) {
	dataURL, err := desktopQRCode("payload")
	if err != nil {
		t.Fatal(err)
	}
	encoded, ok := strings.CutPrefix(dataURL, "data:image/png;base64,")
	if !ok {
		t.Fatalf("unexpected QR data URL: %q", dataURL)
	}
	png, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(png) < 8 || string(png[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("invalid QR PNG: %v, %x", err, png)
	}
}

func TestDesktopPhoneJIDValidation(t *testing.T) {
	if got := desktopPhoneJID("+62 812-3456"); got != "628123456@s.whatsapp.net" {
		t.Fatalf("phone JID = %q", got)
	}
	for _, input := range []string{"62-abc", "abc628123456789", "62+8123456789"} {
		if got := desktopPhoneJID(input); got != "" {
			t.Errorf("invalid phone %q accepted: %q", input, got)
		}
	}
}

func TestDesktopAcceptedSendKeepsCacheWarning(t *testing.T) {
	cacheErr := errors.New("cache read-only")
	result, err := desktopTextResult(true, cacheErr)
	if err != nil {
		t.Fatalf("accepted send became a failure: %v", err)
	}
	if result.Delivery != "sent" || !strings.Contains(result.Warning, cacheErr.Error()) {
		t.Fatalf("accepted result lost its cache warning: %#v", result)
	}
}

func TestDesktopRetryResultPreservesPartialProgress(t *testing.T) {
	result := desktopRetryResult(2, 1, errors.New("network timeout"))
	if result.Sent != 2 || result.Left != 1 || result.Error == "" {
		t.Fatalf("partial retry result was lost: %#v", result)
	}
}
