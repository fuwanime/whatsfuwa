package app

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/proto/waE2E"
	"github.com/polymorfa/hypermeow/types"
	"golang.org/x/image/webp"
	"google.golang.org/protobuf/proto"
)

const maxStickerBytes = 1 << 20

func (w *WhatsAppClient) SendSticker(ctx context.Context, jid types.JID, path string, reply *ChatMessage) (bool, error) {
	if !w.Client.IsConnected() {
		return false, fmt.Errorf("WhatsFuwa belum terhubung ke WhatsApp")
	}
	return sendSticker(ctx, w.store, jid, path, reply, w.Client.Upload, func(ctx context.Context, jid types.JID, message *waE2E.Message) (whatsmeow.SendResponse, error) {
		return w.Client.SendMessage(ctx, jid, message)
	})
}

func sendSticker(ctx context.Context, store *ChatStore, jid types.JID, path string, reply *ChatMessage, upload mediaUploader, send sendMessageFunc) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("stiker harus berupa file biasa")
	}
	if info.Size() == 0 {
		return false, fmt.Errorf("stiker tidak boleh kosong")
	}
	if info.Size() > maxStickerBytes {
		return false, fmt.Errorf("stiker terlalu besar; batas %d KiB", maxStickerBytes>>10)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	if http.DetectContentType(data) != "image/webp" {
		return false, fmt.Errorf("stiker harus berupa file WebP")
	}
	config, err := webp.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return false, fmt.Errorf("membaca stiker WebP: %w", err)
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > 512 || config.Height > 512 {
		return false, fmt.Errorf("dimensi stiker harus antara 1×1 dan 512×512 piksel")
	}
	if upload == nil {
		return false, fmt.Errorf("pengunggah media tidak tersedia")
	}
	uploaded, err := upload(ctx, data, whatsmeow.MediaImage)
	if err != nil {
		return false, err
	}
	fileLength := uploaded.FileLength
	if fileLength == 0 {
		fileLength = uint64(len(data))
	}
	contextInfo, replyID, replyPreview := attachmentReplyContext(jid, reply)
	message := &waE2E.Message{StickerMessage: &waE2E.StickerMessage{
		URL: proto.String(uploaded.URL), DirectPath: proto.String(uploaded.DirectPath), MediaKey: uploaded.MediaKey,
		FileSHA256: uploaded.FileSHA256, FileEncSHA256: uploaded.FileEncSHA256, FileLength: proto.Uint64(fileLength),
		Mimetype: proto.String("image/webp"), Width: proto.Uint32(uint32(config.Width)), Height: proto.Uint32(uint32(config.Height)),
		IsAnimated: proto.Bool(bytes.Contains(data, []byte("ANIM"))), IsAvatar: proto.Bool(false), IsLottie: proto.Bool(false),
		AccessibilityLabel: proto.String("Stiker"), ContextInfo: contextInfo,
	}}
	if strings.TrimSpace(jid.String()) == "" {
		return false, fmt.Errorf("tujuan stiker tidak valid")
	}
	return deliverOutgoing(ctx, store, jid, outgoingMessage{
		message: message, text: "Stiker", mediaType: "sticker", mediaMIME: "image/webp", mediaPath: path,
		replyID: replyID, replyPreview: replyPreview,
	}, send)
}
