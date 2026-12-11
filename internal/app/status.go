package app

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/proto/waE2E"
	"github.com/polymorfa/hypermeow/types"
	"github.com/polymorfa/hypermeow/types/events"
	"google.golang.org/protobuf/proto"
)

func statusFromEvent(evt *events.Message) (Status, bool) {
	if evt == nil || evt.Message == nil || evt.Info.Chat != types.StatusBroadcastJID {
		return Status{}, false
	}
	_, mediaType, mediaMIME := mediaContent(evt.Message)
	text := messageText(evt.Message)
	if label := mediaLabel(mediaType); label != "" {
		if text == "" {
			text = label
		} else {
			text = label + " · " + text
		}
	}
	if text == "" {
		return Status{}, false
	}
	senderName := evt.Info.PushName
	if evt.Info.IsFromMe {
		senderName = "Kamu"
	}
	if senderName == "" {
		senderName = evt.Info.Sender.String()
	}
	var rawMessage []byte
	if mediaType != "" {
		rawMessage, _ = proto.Marshal(evt.Message)
	}
	timestamp := evt.Info.Timestamp
	if timestamp.IsZero() {
		timestamp = time.Now()
	}
	return Status{
		ID: string(evt.Info.ID), Sender: evt.Info.Sender.String(), SenderName: senderName,
		Text: text, Timestamp: timestamp, ExpiresAt: timestamp.Add(statusLifetime),
		Viewed: evt.Info.IsFromMe, MediaType: mediaType, MediaMIME: mediaMIME, RawMessage: rawMessage,
	}, true
}

func (w *WhatsAppClient) SendStatusText(ctx context.Context, text string) error {
	if !w.Client.IsConnected() {
		return fmt.Errorf("WhatsFuwa belum terhubung ke WhatsApp")
	}
	self := types.EmptyJID
	if w.Client.Store != nil && w.Client.Store.ID != nil {
		self = *w.Client.Store.ID
	}
	return sendStatusText(ctx, w.store, self, text, func(ctx context.Context, jid types.JID, message *waE2E.Message) (whatsmeow.SendResponse, error) {
		return w.Client.SendMessage(ctx, jid, message)
	})
}

func (w *WhatsAppClient) SendStatusMedia(ctx context.Context, path, caption string) error {
	if !w.Client.IsConnected() {
		return fmt.Errorf("WhatsFuwa belum terhubung ke WhatsApp")
	}
	self := types.EmptyJID
	if w.Client.Store != nil && w.Client.Store.ID != nil {
		self = *w.Client.Store.ID
	}
	return sendStatusMedia(ctx, w.store, self, path, caption, w.Client.Upload, func(ctx context.Context, jid types.JID, message *waE2E.Message) (whatsmeow.SendResponse, error) {
		return w.Client.SendMessage(ctx, jid, message)
	})
}

func sendStatusText(ctx context.Context, store *ChatStore, self types.JID, text string, send sendMessageFunc) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return fmt.Errorf("teks status tidak boleh kosong")
	}
	return deliverStatus(ctx, store, self, Status{Text: text}, &waE2E.Message{Conversation: proto.String(text)}, send)
}

func sendStatusMedia(ctx context.Context, store *ChatStore, self types.JID, path, caption string, upload mediaUploader, send sendMessageFunc) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("media status harus berupa file biasa yang tidak kosong")
	}
	if info.Size() > maxMediaBytes {
		return fmt.Errorf("media status terlalu besar; batas %d MiB", maxMediaBytes>>20)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	mimeType := mime.TypeByExtension(filepath.Ext(path))
	if mimeType == "" {
		mimeType = http.DetectContentType(data)
	}
	caption = strings.TrimSpace(caption)
	if upload == nil {
		return fmt.Errorf("pengunggah media tidak tersedia")
	}
	var mediaType string
	var uploadType whatsmeow.MediaType
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		mediaType, uploadType = "image", whatsmeow.MediaImage
	case strings.HasPrefix(mimeType, "video/"):
		mediaType, uploadType = "video", whatsmeow.MediaVideo
	default:
		return fmt.Errorf("status hanya mendukung foto atau video")
	}
	uploaded, err := upload(ctx, data, uploadType)
	if err != nil {
		return err
	}
	fileLength := uploaded.FileLength
	if fileLength == 0 {
		fileLength = uint64(len(data))
	}
	var message *waE2E.Message
	switch mediaType {
	case "image":
		message = &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
			Caption: optionalString(caption), Mimetype: proto.String(mimeType), URL: proto.String(uploaded.URL),
			DirectPath: proto.String(uploaded.DirectPath), MediaKey: uploaded.MediaKey,
			FileSHA256: uploaded.FileSHA256, FileEncSHA256: uploaded.FileEncSHA256, FileLength: proto.Uint64(fileLength),
		}}
	case "video":
		message = &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
			Caption: optionalString(caption), Mimetype: proto.String(mimeType), URL: proto.String(uploaded.URL),
			DirectPath: proto.String(uploaded.DirectPath), MediaKey: uploaded.MediaKey,
			FileSHA256: uploaded.FileSHA256, FileEncSHA256: uploaded.FileEncSHA256, FileLength: proto.Uint64(fileLength),
		}}
	}
	text := mediaLabel(mediaType)
	if caption != "" {
		text += " · " + caption
	}
	return deliverStatus(ctx, store, self, Status{
		Text: text, MediaType: mediaType, MediaMIME: mimeType, MediaPath: path,
	}, message, send)
}

func deliverStatus(ctx context.Context, store *ChatStore, self types.JID, status Status, message *waE2E.Message, send sendMessageFunc) error {
	if send == nil {
		return fmt.Errorf("pengirim status tidak tersedia")
	}
	if self.IsEmpty() {
		return fmt.Errorf("identitas akun belum tersedia")
	}
	response, err := send(ctx, types.StatusBroadcastJID, message)
	if err != nil {
		return err
	}
	status.ID = string(response.ID)
	status.Sender = self.String()
	status.SenderName = "Kamu"
	status.Timestamp = response.Timestamp
	if status.Timestamp.IsZero() {
		status.Timestamp = time.Now()
	}
	status.ExpiresAt = status.Timestamp.Add(statusLifetime)
	status.Viewed = true
	if status.MediaType != "" {
		status.RawMessage, _ = proto.Marshal(message)
	}
	return store.AddStatus(status)
}
