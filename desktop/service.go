package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	core "github.com/fuwanime/whatsfuwa/internal/app"
	whatsmeow "github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/types"
	"github.com/polymorfa/hypermeow/types/events"
	"github.com/skip2/go-qrcode"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sync/singleflight"
)

type DesktopStatus struct {
	State  string `json:"state"`
	Detail string `json:"detail"`
	QR     string `json:"qr"`
	Paired bool   `json:"paired"`
}

type DesktopChat struct {
	JID       string `json:"jid"`
	Title     string `json:"title"`
	Preview   string `json:"preview"`
	Unread    int    `json:"unread"`
	Timestamp int64  `json:"timestamp"`
}

type DesktopMessage struct {
	ID           string            `json:"id"`
	Sender       string            `json:"sender"`
	SenderJID    string            `json:"senderJid"`
	Text         string            `json:"text"`
	Timestamp    int64             `json:"timestamp"`
	FromMe       bool              `json:"fromMe"`
	ReplyToID    string            `json:"replyToId"`
	ReplyPreview string            `json:"replyPreview"`
	Edited       bool              `json:"edited"`
	Deleted      bool              `json:"deleted"`
	MediaType    string            `json:"mediaType"`
	MediaMIME    string            `json:"mediaMime"`
	MediaPath    string            `json:"mediaPath"`
	Reactions    map[string]string `json:"reactions"`
	Delivery     string            `json:"delivery"`
	Unread       bool              `json:"unread"`
}

type DesktopStatusPost struct {
	ID         string `json:"id"`
	Sender     string `json:"sender"`
	SenderName string `json:"senderName"`
	Text       string `json:"text"`
	Timestamp  int64  `json:"timestamp"`
	ExpiresAt  int64  `json:"expiresAt"`
	Viewed     bool   `json:"viewed"`
	MediaType  string `json:"mediaType"`
	MediaMIME  string `json:"mediaMime"`
}

type DesktopSendResult struct {
	Queued   bool   `json:"queued"`
	Delivery string `json:"delivery"`
	Warning  string `json:"warning"`
}

type DesktopOutboxItem struct {
	ID        string `json:"id"`
	JID       string `json:"jid"`
	Text      string `json:"text"`
	Timestamp int64  `json:"timestamp"`
	Attempts  int    `json:"attempts"`
	LastError string `json:"lastError"`
}

type DesktopRetryResult struct {
	Sent  int    `json:"sent"`
	Left  int    `json:"left"`
	Error string `json:"error"`
}

type DesktopMediaPreview struct {
	DataURL   string `json:"dataUrl"`
	Path      string `json:"path"`
	MIME      string `json:"mime"`
	MediaType string `json:"mediaType"`
	Size      int64  `json:"size"`
}

type DesktopService struct {
	mu            sync.RWMutex
	app           *application.App
	session       *core.Session
	avatars       *avatarStore
	avatarFetches singleflight.Group
	cancel        context.CancelFunc
	status        DesktopStatus
}

func (s *DesktopService) Start(wailsApp *application.App) error {
	s.mu.Lock()
	if s.session != nil {
		s.mu.Unlock()
		return nil
	}
	s.app = wailsApp
	s.mu.Unlock()
	dataDir, err := core.DefaultDataDirectory()
	if err != nil {
		s.setStatus(DesktopStatus{State: "error", Detail: err.Error()})
		return err
	}
	session, err := core.OpenSession(dataDir, nil)
	if err != nil {
		s.setStatus(DesktopStatus{State: "error", Detail: err.Error()})
		return err
	}
	avatars, err := openAvatarStore(dataDir)
	if err != nil {
		_ = session.Close()
		s.setStatus(DesktopStatus{State: "error", Detail: err.Error()})
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	s.session = session
	s.avatars = avatars
	s.cancel = cancel
	s.status = DesktopStatus{State: "connecting", Detail: "Menghubungkan WhatsApp…", Paired: session.Client.Client.Store.ID != nil}
	s.mu.Unlock()
	session.Client.Client.AddEventHandler(s.handleEvent)
	s.startConnect(ctx, session)
	return nil
}

func (s *DesktopService) startConnect(ctx context.Context, session *core.Session) {
	go func() {
		err := session.Client.ConnectWithQR(ctx, s.receiveQR)
		if err != nil && ctx.Err() == nil {
			s.setStatus(DesktopStatus{State: "error", Detail: err.Error(), Paired: session.Client.Client.Store.ID != nil})
			return
		}
		if ctx.Err() == nil && session.Client.IsConnected() {
			s.setStatus(DesktopStatus{State: "online", Detail: "WhatsApp tersambung", Paired: true})
		}
	}()
}

// PairAgain discards a logged-out companion registration and starts a fresh QR
// flow without requiring the user to close and reopen the application.
func (s *DesktopService) PairAgain() error {
	s.mu.RLock()
	session := s.session
	previousCancel := s.cancel
	s.mu.RUnlock()
	if session == nil {
		return fmt.Errorf("sesi WhatsApp belum siap")
	}
	if previousCancel != nil {
		previousCancel()
	}
	session.Client.Disconnect()
	resetCtx, resetCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer resetCancel()
	if err := session.ResetDevice(resetCtx); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()
	s.setStatus(DesktopStatus{State: "connecting", Detail: "Menyiapkan QR pairing baru…", Paired: false})
	s.startConnect(ctx, session)
	return nil
}

func (s *DesktopService) Close() error {
	s.mu.Lock()
	cancel := s.cancel
	session := s.session
	s.cancel = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if session != nil {
		return session.Close()
	}
	return nil
}

func (s *DesktopService) setStatus(status DesktopStatus) {
	s.mu.Lock()
	s.status = status
	app := s.app
	s.mu.Unlock()
	if app != nil {
		app.Event.Emit("desktop:status", status)
	}
}

func (s *DesktopService) receiveQR(code string) {
	dataURL, err := desktopQRCode(code)
	if err != nil {
		s.setStatus(DesktopStatus{State: "error", Detail: "membuat QR: " + err.Error()})
		return
	}
	s.setStatus(DesktopStatus{State: "pairing", Detail: "WhatsApp → Perangkat tertaut → Tautkan perangkat", QR: dataURL})
}

func desktopQRCode(code string) (string, error) {
	png, err := qrcode.Encode(code, qrcode.Medium, 320)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png), nil
}

func (s *DesktopService) handleEvent(event interface{}) {
	switch event.(type) {
	case *events.Connected:
		s.setStatus(DesktopStatus{State: "online", Detail: "WhatsApp tersambung", Paired: true})
	case *events.Disconnected:
		s.setStatus(DesktopStatus{State: "connecting", Detail: "Koneksi terputus; mencoba kembali…", Paired: true})
	case *events.LoggedOut:
		s.setStatus(DesktopStatus{State: "logged_out", Detail: "Sesi dikeluarkan oleh WhatsApp. Tautkan ulang perangkat.", Paired: false})
	}
	switch evt := event.(type) {
	case *events.Message:
		if evt.Info.Chat == types.StatusBroadcastJID {
			s.emitStatusesChanged()
			return
		}
		s.emitChatsChanged()
	case *events.HistorySync, *events.Receipt:
		s.emitChatsChanged()
	case *events.Picture:
		s.mu.RLock()
		avatars := s.avatars
		app := s.app
		s.mu.RUnlock()
		jid := evt.JID.String()
		if avatars != nil {
			_ = avatars.invalidate(jid)
		}
		if app != nil {
			app.Event.Emit("avatars:changed", jid)
		}
	case *events.GroupInfo:
		if evt.Name != nil && evt.Name.Name != "" {
			if store, err := s.currentStore(); err == nil {
				_ = store.SetTitle(evt.JID.String(), evt.Name.Name)
			}
		}
		s.emitChatsChanged()
		s.emitGroupsChanged()
	case *events.JoinedGroup:
		if evt.GroupName.Name != "" {
			if store, err := s.currentStore(); err == nil {
				_ = store.AddChat(evt.JID.String(), evt.GroupName.Name)
			}
		}
		s.emitChatsChanged()
		s.emitGroupsChanged()
	}
}

func (s *DesktopService) emitStatusesChanged() {
	s.mu.RLock()
	app := s.app
	s.mu.RUnlock()
	if app != nil {
		app.Event.Emit("statuses:changed")
	}
}

func (s *DesktopService) emitGroupsChanged() {
	s.mu.RLock()
	app := s.app
	s.mu.RUnlock()
	if app != nil {
		app.Event.Emit("groups:changed")
	}
}

func (s *DesktopService) emitChatsChanged() {
	s.mu.RLock()
	app := s.app
	s.mu.RUnlock()
	if app != nil {
		app.Event.Emit("chats:changed")
	}
}

func (s *DesktopService) GetStatus() DesktopStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.status.State == "" {
		return DesktopStatus{State: "starting", Detail: "Menyiapkan WhatsFuwa…"}
	}
	return s.status
}

func (s *DesktopService) currentStore() (*core.ChatStore, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.session == nil || s.session.Store == nil {
		return nil, fmt.Errorf("cache chat belum siap")
	}
	return s.session.Store, nil
}

func (s *DesktopService) currentSession() (*core.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.session == nil || s.session.Client == nil || s.session.Store == nil {
		return nil, fmt.Errorf("WhatsFuwa masih menyiapkan sesi")
	}
	return s.session, nil
}

func (s *DesktopService) Chats() []DesktopChat {
	store, err := s.currentStore()
	if err != nil {
		return []DesktopChat{}
	}
	chats := store.Chats()
	result := make([]DesktopChat, 0, len(chats))
	for _, chat := range chats {
		title := chat.Title
		if title == "" {
			title = chat.JID
		}
		result = append(result, DesktopChat{
			JID: chat.JID, Title: title, Preview: chat.LastMessage,
			Unread: chat.Unread, Timestamp: chat.UpdatedAt.Unix(),
		})
	}
	return result
}

func desktopStoreChat(store *core.ChatStore, jid string) (core.Chat, bool) {
	chatJID, err := types.ParseJID(jid)
	if err != nil {
		return core.Chat{}, false
	}
	for _, chat := range store.Chats() {
		if chat.JID == chatJID.String() {
			return chat, true
		}
	}
	return core.Chat{}, false
}

func (s *DesktopService) Messages(jid string) []DesktopMessage {
	store, err := s.currentStore()
	if err != nil {
		return []DesktopMessage{}
	}
	chat, ok := desktopStoreChat(store, jid)
	if !ok {
		return []DesktopMessage{}
	}
	result := make([]DesktopMessage, 0, len(chat.Messages))
	for _, message := range chat.Messages {
		reactions := make(map[string]string, len(message.Reactions))
		for sender, reaction := range message.Reactions {
			reactions[sender] = reaction
		}
		result = append(result, DesktopMessage{
			ID: message.ID, Sender: message.Sender, SenderJID: message.SenderJID,
			Text: message.Text, Timestamp: message.Timestamp.Unix(), FromMe: message.FromMe,
			ReplyToID: message.ReplyToID, ReplyPreview: message.ReplyPreview,
			Edited: message.Edited, Deleted: message.Deleted, MediaType: message.MediaType,
			MediaMIME: message.MediaMIME, MediaPath: message.MediaPath,
			Reactions: reactions, Delivery: desktopDelivery(message.Delivery), Unread: message.Unread,
		})
	}
	return result
}

func desktopDelivery(delivery core.DeliveryStatus) string {
	switch delivery {
	case core.DeliverySent:
		return "sent"
	case core.DeliveryDelivered:
		return "delivered"
	case core.DeliveryRead:
		return "read"
	case core.DeliveryPlayed:
		return "played"
	default:
		return ""
	}
}

func (s *DesktopService) NewChat(phone, title string) (string, error) {
	jid := desktopPhoneJID(phone)
	if jid == "" {
		return "", fmt.Errorf("nomor telepon harus 8–15 digit dan menyertakan kode negara")
	}
	store, err := s.currentStore()
	if err != nil {
		return "", err
	}
	if err := store.AddChat(jid, strings.TrimSpace(title)); err != nil {
		return "", err
	}
	s.emitChatsChanged()
	return jid, nil
}

func desktopPhoneJID(phone string) string {
	phone = strings.TrimSpace(phone)
	var digits strings.Builder
	for index, r := range phone {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case r == ' ' || r == '-' || r == '(' || r == ')':
			continue
		case r == '+' && index == 0:
			continue
		default:
			return ""
		}
	}
	if digits.Len() < 8 || digits.Len() > 15 {
		return ""
	}
	return digits.String() + "@s.whatsapp.net"
}

func parseDesktopChat(jid string) (types.JID, error) {
	chatJID, err := types.ParseJID(strings.TrimSpace(jid))
	if err != nil {
		return types.JID{}, fmt.Errorf("chat tidak valid: %w", err)
	}
	return chatJID, nil
}

func desktopTextResult(sent bool, err error) (DesktopSendResult, error) {
	if errors.Is(err, core.ErrOutboxQueued) {
		return DesktopSendResult{Queued: true, Delivery: "queued"}, nil
	}
	if err != nil {
		if sent {
			return DesktopSendResult{Delivery: "sent", Warning: err.Error()}, nil
		}
		return DesktopSendResult{}, err
	}
	if sent {
		return DesktopSendResult{Delivery: "sent"}, nil
	}
	return DesktopSendResult{}, nil
}

func (s *DesktopService) SendText(jid, text string) (DesktopSendResult, error) {
	session, err := s.currentSession()
	if err != nil {
		return DesktopSendResult{}, err
	}
	chatJID, err := parseDesktopChat(jid)
	if err != nil {
		return DesktopSendResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	sent, err := session.Client.SendText(ctx, chatJID, text, nil)
	return desktopTextResult(sent, err)
}

func (s *DesktopService) Reply(jid, messageID, text string) (DesktopSendResult, error) {
	session, err := s.currentSession()
	if err != nil {
		return DesktopSendResult{}, err
	}
	chatJID, err := parseDesktopChat(jid)
	if err != nil {
		return DesktopSendResult{}, err
	}
	message, err := s.message(jid, messageID)
	if err != nil {
		return DesktopSendResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	sent, err := session.Client.SendText(ctx, chatJID, text, &message)
	return desktopTextResult(sent, err)
}

func (s *DesktopService) SendAttachment(jid, path, caption string) (DesktopSendResult, error) {
	session, err := s.currentSession()
	if err != nil {
		return DesktopSendResult{}, err
	}
	chatJID, err := parseDesktopChat(jid)
	if err != nil {
		return DesktopSendResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	sent, err := session.Client.SendAttachment(ctx, chatJID, path, caption, nil)
	return desktopTextResult(sent, err)
}

func (s *DesktopService) ChooseAttachment() (string, error) {
	s.mu.RLock()
	app := s.app
	s.mu.RUnlock()
	if app == nil {
		return "", fmt.Errorf("jendela belum siap")
	}
	return app.Dialog.OpenFile().SetTitle("Pilih lampiran").PromptForSingleSelection()
}

func (s *DesktopService) Avatar(jid string) (string, error) {
	chatJID, err := parseDesktopChat(jid)
	if err != nil {
		return "", err
	}
	session, err := s.currentSession()
	if err != nil {
		return "", err
	}
	s.mu.RLock()
	avatars := s.avatars
	s.mu.RUnlock()
	if avatars == nil {
		return "", fmt.Errorf("cache avatar belum siap")
	}
	value, err, _ := s.avatarFetches.Do(chatJID.String(), func() (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		fetch := func(ctx context.Context, jid types.JID, existingID string) (*types.ProfilePictureInfo, error) {
			return session.Client.Client.GetProfilePictureInfo(ctx, jid, &whatsmeow.GetProfilePictureParams{Preview: true, ExistingID: existingID})
		}
		return avatars.resolve(ctx, chatJID, fetch, downloadAvatar)
	})
	if err != nil {
		return "", err
	}
	dataURL, _ := value.(string)
	return dataURL, nil
}

func (s *DesktopService) Statuses() []DesktopStatusPost {
	store, err := s.currentStore()
	if err != nil {
		return []DesktopStatusPost{}
	}
	statuses := store.Statuses()
	result := make([]DesktopStatusPost, 0, len(statuses))
	for _, status := range statuses {
		result = append(result, DesktopStatusPost{
			ID: status.ID, Sender: status.Sender, SenderName: status.SenderName, Text: status.Text,
			Timestamp: status.Timestamp.Unix(), ExpiresAt: status.ExpiresAt.Unix(), Viewed: status.Viewed,
			MediaType: status.MediaType, MediaMIME: status.MediaMIME,
		})
	}
	return result
}

func (s *DesktopService) MarkStatusViewed(id string) error {
	store, err := s.currentStore()
	if err != nil {
		return err
	}
	if err := store.MarkStatusViewed(id); err != nil {
		return err
	}
	s.emitStatusesChanged()
	return nil
}

func (s *DesktopService) PreviewStatusMedia(sender, id string) (DesktopMediaPreview, error) {
	store, err := s.currentStore()
	if err != nil {
		return DesktopMediaPreview{}, err
	}
	status, err := findStatus(store, sender, id)
	if err != nil {
		return DesktopMediaPreview{}, err
	}
	session, err := s.currentSession()
	if err != nil {
		return DesktopMediaPreview{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	path, err := session.Client.DownloadStatusMedia(ctx, status)
	if err != nil {
		return DesktopMediaPreview{}, err
	}
	return encodeMediaPreview(path, status.MediaMIME, status.MediaType, 32<<20)
}

func findStatus(store *core.ChatStore, sender, id string) (core.Status, error) {
	for _, status := range store.Statuses() {
		if status.ID == id && (sender == "" || status.Sender == sender) {
			return status, nil
		}
	}
	return core.Status{}, fmt.Errorf("status tidak ditemukan atau sudah kedaluwarsa")
}

func (s *DesktopService) SendStatusText(text string) error {
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("teks status tidak boleh kosong")
	}
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := session.Client.SendStatusText(ctx, text); err != nil {
		return err
	}
	s.emitStatusesChanged()
	return nil
}

func (s *DesktopService) SendStatusMedia(path, caption string) error {
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("pilih foto atau video status terlebih dahulu")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := session.Client.SendStatusMedia(ctx, path, caption); err != nil {
		return err
	}
	s.emitStatusesChanged()
	return nil
}

func (s *DesktopService) ChooseStatusMedia() (string, error) {
	s.mu.RLock()
	app := s.app
	s.mu.RUnlock()
	if app == nil {
		return "", fmt.Errorf("jendela belum siap")
	}
	return app.Dialog.OpenFile().SetTitle("Pilih foto atau video status").
		AddFilter("Foto", "*.jpg;*.jpeg;*.png;*.webp").
		AddFilter("Video", "*.mp4;*.mov;*.webm").
		PromptForSingleSelection()
}

func (s *DesktopService) ChooseSticker() (string, error) {
	s.mu.RLock()
	app := s.app
	s.mu.RUnlock()
	if app == nil {
		return "", fmt.Errorf("jendela belum siap")
	}
	return app.Dialog.OpenFile().SetTitle("Pilih stiker WebP").
		AddFilter("Stiker WebP", "*.webp").PromptForSingleSelection()
}

func (s *DesktopService) SendSticker(jid, path string) (DesktopSendResult, error) {
	session, err := s.currentSession()
	if err != nil {
		return DesktopSendResult{}, err
	}
	chatJID, err := parseDesktopChat(jid)
	if err != nil {
		return DesktopSendResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	sent, err := session.Client.SendSticker(ctx, chatJID, path, nil)
	return desktopTextResult(sent, err)
}

func (s *DesktopService) RequestHistory(jid string) error {
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	chatJID, err := parseDesktopChat(jid)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return session.Client.RequestHistory(ctx, chatJID)
}

func (s *DesktopService) MarkRead(jid string) error {
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	chatJID, err := parseDesktopChat(jid)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return session.Client.MarkChatRead(ctx, chatJID)
}

func (s *DesktopService) Outbox() ([]DesktopOutboxItem, error) {
	store, err := s.currentStore()
	if err != nil {
		return nil, err
	}
	items := store.Outbox()
	result := make([]DesktopOutboxItem, 0, len(items))
	for _, item := range items {
		result = append(result, DesktopOutboxItem{
			ID: item.ID, JID: item.ChatJID, Text: item.Text, Timestamp: item.CreatedAt.Unix(),
			Attempts: item.Attempts, LastError: item.LastError,
		})
	}
	return result, nil
}

func desktopRetryResult(sent, left int, err error) DesktopRetryResult {
	result := DesktopRetryResult{Sent: sent, Left: left}
	if err != nil {
		result.Error = err.Error()
	}
	return result
}

func (s *DesktopService) RetryOutbox() (DesktopRetryResult, error) {
	session, err := s.currentSession()
	if err != nil {
		return DesktopRetryResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	sent, retryErr := session.Client.RetryOutbox(ctx)
	return desktopRetryResult(sent, len(session.Store.Outbox()), retryErr), nil
}

func (s *DesktopService) message(jid, messageID string) (core.ChatMessage, error) {
	store, err := s.currentStore()
	if err != nil {
		return core.ChatMessage{}, err
	}
	chat, ok := desktopStoreChat(store, jid)
	if !ok {
		return core.ChatMessage{}, fmt.Errorf("chat tidak ditemukan")
	}
	for _, message := range chat.Messages {
		if message.ID == messageID {
			return message, nil
		}
	}
	return core.ChatMessage{}, fmt.Errorf("pesan tidak ditemukan")
}

func (s *DesktopService) DownloadMedia(jid, messageID string) (string, error) {
	message, err := s.message(jid, messageID)
	if err != nil {
		return "", err
	}
	session, err := s.currentSession()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return session.Client.DownloadMedia(ctx, message)
}

func (s *DesktopService) PreviewMedia(jid, messageID string) (DesktopMediaPreview, error) {
	message, err := s.message(jid, messageID)
	if err != nil {
		return DesktopMediaPreview{}, err
	}
	path, err := s.DownloadMedia(jid, messageID)
	if err != nil {
		return DesktopMediaPreview{}, err
	}
	return encodeMediaPreview(path, message.MediaMIME, message.MediaType, 32<<20)
}

func encodeMediaPreview(path, declaredMIME, mediaType string, maxBytes int64) (DesktopMediaPreview, error) {
	info, err := os.Stat(path)
	if err != nil {
		return DesktopMediaPreview{}, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return DesktopMediaPreview{}, fmt.Errorf("media tidak valid")
	}
	if info.Size() > maxBytes {
		return DesktopMediaPreview{}, fmt.Errorf("media terlalu besar untuk ditampilkan langsung; gunakan Buka File")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return DesktopMediaPreview{}, err
	}
	mimeType := declaredMIME
	if parsed, _, parseErr := mime.ParseMediaType(mimeType); parseErr == nil {
		mimeType = parsed
	}
	if mimeType == "" {
		mimeType = mime.TypeByExtension(filepath.Ext(path))
	}
	if mimeType == "" {
		mimeType = http.DetectContentType(data)
	}
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		if mediaType == "" {
			mediaType = "image"
		}
	case strings.HasPrefix(mimeType, "video/"):
		mediaType = "video"
	case strings.HasPrefix(mimeType, "audio/"):
		mediaType = "audio"
	default:
		return DesktopMediaPreview{}, fmt.Errorf("tipe media %s belum mendukung preview langsung", mimeType)
	}
	return DesktopMediaPreview{
		DataURL: "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data),
		Path:    path, MIME: mimeType, MediaType: mediaType, Size: info.Size(),
	}, nil
}

func (s *DesktopService) OpenMedia(jid, messageID string) error {
	path, err := s.DownloadMedia(jid, messageID)
	if err != nil {
		return err
	}
	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	case "darwin":
		command = exec.Command("open", path)
	default:
		command = exec.Command("xdg-open", path)
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("membuka media: %w", err)
	}
	return command.Process.Release()
}
