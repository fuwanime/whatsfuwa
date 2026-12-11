package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	core "github.com/fuwanime/whatsfuwa/internal/app"
	whatsmeow "github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/types"
)

func (s *DesktopService) ContactProfile(jid string) (DesktopContactProfile, error) {
	contactJID, err := parseDesktopChat(jid)
	if err != nil {
		return DesktopContactProfile{}, err
	}
	if contactJID.Server != types.DefaultUserServer && contactJID.Server != types.HiddenUserServer {
		return DesktopContactProfile{}, fmt.Errorf("chat bukan kontak WhatsApp")
	}
	contactJID = contactJID.ToNonAD()
	session, err := s.currentSession()
	if err != nil {
		return DesktopContactProfile{}, err
	}
	profile := DesktopContactProfile{JID: contactJID.String(), Phone: contactJID.User}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	contact, contactErr := session.Client.Client.Store.Contacts.GetContact(ctx, contactJID)
	if contactErr == nil && contact.Found {
		profile.Name = contact.FullName
		if profile.Name == "" {
			profile.Name = contact.PushName
		}
		if profile.Name == "" {
			profile.Name = contact.BusinessName
		}
		profile.PushName = contact.PushName
		profile.Username = contact.Username
		profile.Business = contact.BusinessName
	}
	if session.Client.IsConnected() {
		if info, infoErr := session.Client.Client.GetUserInfo(ctx, []types.JID{contactJID}); infoErr == nil {
			if user, ok := info[contactJID]; ok {
				profile.About = user.Status
				if profile.Username == "" {
					profile.Username = user.Username
				}
			}
		}
	}
	if profile.Name == "" {
		profile.Name = profile.Phone
	}
	return profile, nil
}

func (s *DesktopService) Profile() (DesktopOwnProfile, error) {
	session, err := s.currentSession()
	if err != nil {
		return DesktopOwnProfile{}, err
	}
	device := session.Client.Client.Store
	profile := DesktopOwnProfile{Platform: device.Platform, Business: device.BusinessName, PushName: device.PushName}
	if device.ID != nil {
		profile.JID = device.ID.String()
		profile.Phone = device.ID.User
		profile.Paired = true
	} else if !device.LID.IsEmpty() {
		profile.JID = device.LID.String()
		profile.Paired = true
	}
	if !profile.Paired || !session.Client.IsConnected() {
		return profile, nil
	}
	ownJID := device.GetJID().ToNonAD()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	info, err := session.Client.Client.GetUserInfo(ctx, []types.JID{ownJID})
	if err == nil {
		if user, ok := info[ownJID]; ok {
			profile.About = user.Status
		} else {
			for _, user := range info {
				profile.About = user.Status
				break
			}
		}
	}
	return profile, nil
}

func (s *DesktopService) SetAbout(text string) error {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > 139 {
		return fmt.Errorf("status/about maksimal 139 karakter")
	}
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return session.Client.Client.SetStatusMessage(ctx, types.SetStatusInput{Text: &text})
}

func (s *DesktopService) ContactQRLink(revoke bool) (string, error) {
	session, err := s.currentSession()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return session.Client.Client.GetContactQRLink(ctx, revoke)
}

func (s *DesktopService) PrivacySettings() (DesktopPrivacySettings, error) {
	session, err := s.currentSession()
	if err != nil {
		return DesktopPrivacySettings{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	settings, err := session.Client.Client.TryFetchPrivacySettings(ctx, true)
	if err != nil {
		return DesktopPrivacySettings{}, err
	}
	return desktopPrivacySettings(*settings), nil
}

func (s *DesktopService) UpdatePrivacySetting(name, value string) (DesktopPrivacySettings, error) {
	settingType, settingValue, err := parsePrivacySetting(name, value)
	if err != nil {
		return DesktopPrivacySettings{}, err
	}
	session, err := s.currentSession()
	if err != nil {
		return DesktopPrivacySettings{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	settings, err := session.Client.Client.SetPrivacySetting(ctx, settingType, settingValue)
	if err != nil {
		return DesktopPrivacySettings{}, err
	}
	return desktopPrivacySettings(settings), nil
}

func (s *DesktopService) Groups() ([]DesktopGroup, error) {
	session, err := s.currentSession()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	infos, err := session.Client.Client.GetJoinedGroups(ctx)
	if err != nil {
		return nil, err
	}
	ownPN, ownLID := ownGroupJIDs(session)
	groups := make([]DesktopGroup, 0, len(infos))
	for _, info := range infos {
		groups = append(groups, desktopGroupInfo(info, ownPN, ownLID).DesktopGroup)
	}
	sort.Slice(groups, func(i, j int) bool {
		return strings.ToLower(groups[i].Name) < strings.ToLower(groups[j].Name)
	})
	return groups, nil
}

func (s *DesktopService) Communities() ([]DesktopCommunity, error) {
	session, err := s.currentSession()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	infos, err := session.Client.Client.GetJoinedGroups(ctx)
	if err != nil {
		return nil, err
	}
	ownPN, ownLID := ownGroupJIDs(session)
	var communities []DesktopCommunity
	for _, info := range infos {
		if !info.IsParent {
			continue
		}
		community := DesktopCommunity{DesktopGroup: desktopGroupInfo(info, ownPN, ownLID).DesktopGroup}
		targets, subErr := session.Client.Client.GetSubGroups(ctx, info.JID)
		if subErr != nil {
			community.Warning = subErr.Error()
		} else {
			for _, target := range targets {
				community.Groups = append(community.Groups, DesktopGroup{
					JID: target.JID.String(), Name: target.Name, ParentJID: info.JID.String(),
					IsCommunityAnnounce: target.IsDefaultSubGroup,
				})
			}
			sort.Slice(community.Groups, func(i, j int) bool {
				return strings.ToLower(community.Groups[i].Name) < strings.ToLower(community.Groups[j].Name)
			})
		}
		communities = append(communities, community)
	}
	sort.Slice(communities, func(i, j int) bool {
		return strings.ToLower(communities[i].Name) < strings.ToLower(communities[j].Name)
	})
	return communities, nil
}

func (s *DesktopService) GroupDetails(jid string) (DesktopGroupInfo, error) {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return DesktopGroupInfo{}, err
	}
	session, err := s.currentSession()
	if err != nil {
		return DesktopGroupInfo{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	info, err := session.Client.Client.GetGroupInfo(ctx, groupJID)
	if err != nil {
		return DesktopGroupInfo{}, err
	}
	ownPN, ownLID := ownGroupJIDs(session)
	return desktopGroupInfo(info, ownPN, ownLID), nil
}

func (s *DesktopService) UpdateGroupName(jid, name string) error {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 25 {
		return fmt.Errorf("nama grup wajib 1–25 karakter")
	}
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return session.Client.Client.SetGroupName(ctx, groupJID, name)
}

func (s *DesktopService) UpdateGroupDescription(jid, description string) error {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(description) > 1024 {
		return fmt.Errorf("deskripsi grup maksimal 1024 karakter")
	}
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return session.Client.Client.SetGroupDescription(ctx, groupJID, strings.TrimSpace(description))
}

func (s *DesktopService) UpdateGroupSetting(jid, setting string, enabled bool) error {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return err
	}
	switch setting {
	case "locked", "announce", "join_approval", "member_add":
	default:
		return fmt.Errorf("pengaturan grup %q tidak dikenal", setting)
	}
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	switch setting {
	case "locked":
		return session.Client.Client.SetGroupLocked(ctx, groupJID, enabled)
	case "announce":
		return session.Client.Client.SetGroupAnnounce(ctx, groupJID, enabled)
	case "join_approval":
		return session.Client.Client.SetGroupJoinApprovalMode(ctx, groupJID, enabled)
	case "member_add":
		mode := types.GroupMemberAddModeAdmin
		if enabled {
			mode = types.GroupMemberAddModeAllMember
		}
		return session.Client.Client.SetGroupMemberAddMode(ctx, groupJID, mode)
	default:
		return fmt.Errorf("pengaturan grup %q tidak dikenal", setting)
	}
}

func (s *DesktopService) SetGroupDisappearing(jid string, seconds int) error {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return err
	}
	var timer time.Duration
	switch seconds {
	case 0:
		timer = whatsmeow.DisappearingTimerOff
	case 24 * 60 * 60:
		timer = whatsmeow.DisappearingTimer24Hours
	case 7 * 24 * 60 * 60:
		timer = whatsmeow.DisappearingTimer7Days
	case 90 * 24 * 60 * 60:
		timer = whatsmeow.DisappearingTimer90Days
	default:
		return fmt.Errorf("durasi pesan sementara tidak didukung")
	}
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return session.Client.Client.SetDisappearingTimer(ctx, groupJID, timer, time.Time{})
}

func (s *DesktopService) GroupJoinRequests(jid string) ([]DesktopJoinRequest, error) {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return nil, err
	}
	session, err := s.currentSession()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	requests, err := session.Client.Client.GetGroupRequestParticipants(ctx, groupJID)
	if err != nil {
		return nil, err
	}
	result := make([]DesktopJoinRequest, 0, len(requests))
	for _, request := range requests {
		entry := DesktopJoinRequest{JID: request.JID.String()}
		if !request.RequestedAt.IsZero() {
			entry.RequestedAt = request.RequestedAt.Format(time.RFC3339)
		}
		result = append(result, entry)
	}
	return result, nil
}

func (s *DesktopService) ResolveGroupJoinRequest(jid, participant, action string) error {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return err
	}
	participants, err := parseParticipantJIDs([]string{participant})
	if err != nil || len(participants) != 1 {
		return fmt.Errorf("peserta grup tidak valid")
	}
	var change whatsmeow.ParticipantRequestChange
	switch action {
	case "approve":
		change = whatsmeow.ParticipantChangeApprove
	case "reject":
		change = whatsmeow.ParticipantChangeReject
	default:
		return fmt.Errorf("aksi permintaan bergabung %q tidak dikenal", action)
	}
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	results, err := session.Client.Client.UpdateGroupRequestParticipants(ctx, groupJID, participants, change)
	if err != nil {
		return err
	}
	for _, result := range results {
		if result.Error != 0 {
			return fmt.Errorf("permintaan %s ditolak WhatsApp (kode %d)", result.JID, result.Error)
		}
	}
	return nil
}

func (s *DesktopService) GroupInviteLink(jid string, reset bool) (string, error) {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return "", err
	}
	session, err := s.currentSession()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return session.Client.Client.GetGroupInviteLink(ctx, groupJID, reset)
}

func (s *DesktopService) CreateGroup(name string, participants []string) (string, error) {
	return s.createManagedGroup(name, participants, false, "")
}

func (s *DesktopService) CreateCommunity(name string, participants []string) (string, error) {
	return s.createManagedGroup(name, participants, true, "")
}

func (s *DesktopService) CreateCommunityGroup(community, name string, participants []string) (string, error) {
	parentJID, err := parseGroupJID(community)
	if err != nil {
		return "", err
	}
	return s.createManagedGroup(name, participants, false, parentJID.String())
}

func (s *DesktopService) createManagedGroup(name string, participants []string, isCommunity bool, parentJID string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 25 {
		return "", fmt.Errorf("nama grup wajib 1–25 karakter")
	}
	participantJIDs, err := parseParticipantJIDs(participants)
	if err != nil {
		return "", err
	}
	req := whatsmeow.ReqCreateGroup{Name: name, Participants: participantJIDs, GroupParent: types.GroupParent{IsParent: isCommunity}}
	if parentJID != "" {
		parent, err := parseGroupJID(parentJID)
		if err != nil {
			return "", err
		}
		req.LinkedParentJID = parent
	}
	session, err := s.currentSession()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	info, err := session.Client.Client.CreateGroup(ctx, req)
	if err != nil {
		return "", err
	}
	s.emitChatsChanged()
	return info.JID.String(), nil
}

func (s *DesktopService) LeaveGroup(jid string) error {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return err
	}
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := session.Client.Client.LeaveGroup(ctx, groupJID); err != nil {
		return err
	}
	return nil
}

func (s *DesktopService) UpdateGroupParticipant(jid, participant, action string) error {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return err
	}
	participants, err := parseParticipantJIDs([]string{participant})
	if err != nil {
		return err
	}
	if len(participants) != 1 {
		return fmt.Errorf("peserta grup tidak valid")
	}
	var change whatsmeow.ParticipantChange
	switch action {
	case "add":
		change = whatsmeow.ParticipantChangeAdd
	case "remove":
		change = whatsmeow.ParticipantChangeRemove
	case "promote":
		change = whatsmeow.ParticipantChangePromote
	case "demote":
		change = whatsmeow.ParticipantChangeDemote
	default:
		return fmt.Errorf("aksi peserta grup %q tidak dikenal", action)
	}
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	results, err := session.Client.Client.UpdateGroupParticipants(ctx, groupJID, participants, change)
	if err != nil {
		return err
	}
	for _, result := range results {
		if result.Error != 0 {
			return fmt.Errorf("peserta %s ditolak WhatsApp (kode %d)", result.JID, result.Error)
		}
	}
	return nil
}

func (s *DesktopService) SetGroupPhoto(jid, path string) error {
	groupJID, err := parseGroupJID(jid)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 8<<20 {
		return fmt.Errorf("foto grup harus file gambar maksimal 8 MiB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	session, err := s.currentSession()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	_, err = session.Client.Client.SetGroupPhoto(ctx, groupJID, data)
	return err
}

func (s *DesktopService) ChooseGroupPhoto() (string, error) {
	s.mu.RLock()
	app := s.app
	s.mu.RUnlock()
	if app == nil {
		return "", fmt.Errorf("jendela belum siap")
	}
	return app.Dialog.OpenFile().SetTitle("Pilih foto grup").
		AddFilter("Gambar", "*.jpg;*.jpeg;*.png;*.webp").PromptForSingleSelection()
}

func (s *DesktopService) JoinGroup(link string) (string, error) {
	code := strings.TrimSpace(link)
	if index := strings.Index(code, "chat.whatsapp.com/"); index >= 0 {
		code = code[index+len("chat.whatsapp.com/"):]
	}
	if code == "" || strings.ContainsAny(code, " /?#") {
		return "", fmt.Errorf("link undangan grup tidak valid")
	}
	session, err := s.currentSession()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	jid, err := session.Client.Client.JoinGroupWithLink(ctx, code)
	if err != nil {
		return "", err
	}
	s.emitChatsChanged()
	return jid.String(), nil
}

func ownGroupJIDs(session *core.Session) (types.JID, types.JID) {
	device := session.Client.Client.Store
	ownPN := types.EmptyJID
	if device.ID != nil {
		ownPN = device.ID.ToNonAD()
	}
	return ownPN, device.LID
}

func parseGroupJID(jid string) (types.JID, error) {
	groupJID, err := parseDesktopChat(jid)
	if err != nil {
		return types.EmptyJID, err
	}
	if groupJID.Server != types.GroupServer {
		return types.EmptyJID, fmt.Errorf("chat bukan grup WhatsApp")
	}
	return groupJID, nil
}

func parseParticipantJIDs(values []string) ([]types.JID, error) {
	seen := make(map[string]bool)
	var result []types.JID
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		var jid types.JID
		var err error
		if strings.Contains(value, "@") {
			jid, err = types.ParseJID(value)
		} else {
			jid, err = types.ParseJID(desktopPhoneJID(value))
		}
		if err != nil || jid.IsEmpty() || (jid.Server != types.DefaultUserServer && jid.Server != types.HiddenUserServer) {
			return nil, fmt.Errorf("nomor/JID peserta %q tidak valid", value)
		}
		jid = jid.ToNonAD()
		if seen[jid.String()] {
			continue
		}
		seen[jid.String()] = true
		result = append(result, jid)
	}
	return result, nil
}
