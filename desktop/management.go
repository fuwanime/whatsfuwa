package main

import (
	"fmt"

	"github.com/polymorfa/hypermeow/types"
)

type DesktopOwnProfile struct {
	JID      string `json:"jid"`
	Phone    string `json:"phone"`
	PushName string `json:"pushName"`
	About    string `json:"about"`
	Platform string `json:"platform"`
	Business string `json:"businessName"`
	Paired   bool   `json:"paired"`
}

type DesktopPrivacySettings struct {
	GroupAdd     string `json:"groupAdd"`
	LastSeen     string `json:"lastSeen"`
	Status       string `json:"status"`
	Profile      string `json:"profile"`
	ReadReceipts string `json:"readReceipts"`
	Online       string `json:"online"`
	CallAdd      string `json:"callAdd"`
	Messages     string `json:"messages"`
	Defense      string `json:"defense"`
	Stickers     string `json:"stickers"`
}

type DesktopGroup struct {
	JID                 string `json:"jid"`
	Name                string `json:"name"`
	Topic               string `json:"topic"`
	ParentJID           string `json:"parentJid"`
	ParticipantCount    int    `json:"participantCount"`
	IsCommunity         bool   `json:"isCommunity"`
	IsCommunityAnnounce bool   `json:"isCommunityAnnounce"`
	IsAdmin             bool   `json:"isAdmin"`
	IsSuperAdmin        bool   `json:"isSuperAdmin"`
	IsLocked            bool   `json:"isLocked"`
	IsAnnounce          bool   `json:"isAnnounce"`
	JoinApproval        bool   `json:"joinApproval"`
	MemberAddMode       string `json:"memberAddMode"`
	EphemeralSeconds    int    `json:"ephemeralSeconds"`
}

type DesktopGroupParticipant struct {
	JID         string `json:"jid"`
	PhoneNumber string `json:"phoneNumber"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
}

type DesktopJoinRequest struct {
	JID         string `json:"jid"`
	RequestedAt string `json:"requestedAt"`
}

type DesktopContactProfile struct {
	JID      string `json:"jid"`
	Phone    string `json:"phone"`
	Name     string `json:"name"`
	PushName string `json:"pushName"`
	Username string `json:"username"`
	About    string `json:"about"`
	Business string `json:"business"`
}

type DesktopGroupInfo struct {
	DesktopGroup
	Participants []DesktopGroupParticipant `json:"participants"`
}

type DesktopCommunity struct {
	DesktopGroup
	Groups  []DesktopGroup `json:"groups"`
	Warning string         `json:"warning,omitempty"`
}

func desktopGroupInfo(info *types.GroupInfo, ownPN, ownLID types.JID) DesktopGroupInfo {
	if info == nil {
		return DesktopGroupInfo{}
	}
	group := DesktopGroup{
		JID:                 info.JID.String(),
		Name:                info.Name,
		Topic:               info.Topic,
		ParentJID:           info.LinkedParentJID.String(),
		ParticipantCount:    info.ParticipantCount,
		IsCommunity:         info.IsParent,
		IsCommunityAnnounce: info.IsAnnounce && info.IsDefaultSubGroup,
		IsLocked:            info.IsLocked,
		IsAnnounce:          info.IsAnnounce,
		JoinApproval:        info.IsJoinApprovalRequired,
		MemberAddMode:       string(info.MemberAddMode),
	}
	if group.ParticipantCount == 0 {
		group.ParticipantCount = len(info.Participants)
	}
	if info.IsEphemeral {
		group.EphemeralSeconds = int(info.DisappearingTimer)
	}
	result := DesktopGroupInfo{DesktopGroup: group}
	for _, participant := range info.Participants {
		role := "member"
		if participant.IsSuperAdmin {
			role = "owner"
		} else if participant.IsAdmin {
			role = "admin"
		}
		if isOwnParticipant(participant, ownPN, ownLID) {
			group.IsAdmin = participant.IsAdmin
			group.IsSuperAdmin = participant.IsSuperAdmin
		}
		result.Participants = append(result.Participants, DesktopGroupParticipant{
			JID: participant.JID.String(), PhoneNumber: participant.PhoneNumber.String(),
			Username: participant.Username, DisplayName: participant.DisplayName, Role: role,
		})
	}
	result.DesktopGroup = group
	return result
}

func isOwnParticipant(participant types.GroupParticipant, ownPN, ownLID types.JID) bool {
	return (!ownPN.IsEmpty() && (participant.JID == ownPN || participant.PhoneNumber == ownPN)) ||
		(!ownLID.IsEmpty() && (participant.JID == ownLID || participant.LID == ownLID))
}

var privacySettingSpecs = map[string]struct {
	kind    types.PrivacySettingType
	allowed map[types.PrivacySetting]bool
}{
	"groupadd":     {types.PrivacySettingTypeGroupAdd, privacyValues(types.PrivacySettingAll, types.PrivacySettingContacts, types.PrivacySettingContactBlacklist, types.PrivacySettingNone)},
	"last":         {types.PrivacySettingTypeLastSeen, privacyValues(types.PrivacySettingAll, types.PrivacySettingContacts, types.PrivacySettingContactBlacklist, types.PrivacySettingNone)},
	"status":       {types.PrivacySettingTypeStatus, privacyValues(types.PrivacySettingAll, types.PrivacySettingContacts, types.PrivacySettingContactBlacklist, types.PrivacySettingNone)},
	"profile":      {types.PrivacySettingTypeProfile, privacyValues(types.PrivacySettingAll, types.PrivacySettingContacts, types.PrivacySettingContactBlacklist, types.PrivacySettingNone)},
	"readreceipts": {types.PrivacySettingTypeReadReceipts, privacyValues(types.PrivacySettingAll, types.PrivacySettingNone)},
	"online":       {types.PrivacySettingTypeOnline, privacyValues(types.PrivacySettingAll, types.PrivacySettingMatchLastSeen)},
	"calladd":      {types.PrivacySettingTypeCallAdd, privacyValues(types.PrivacySettingAll, types.PrivacySettingKnown)},
	"messages":     {types.PrivacySettingTypeMessages, privacyValues(types.PrivacySettingAll, types.PrivacySettingContacts)},
	"defense":      {types.PrivacySettingTypeDefense, privacyValues(types.PrivacySettingOnStandard, types.PrivacySettingOff)},
	"stickers":     {types.PrivacySettingTypeStickers, privacyValues(types.PrivacySettingContacts, types.PrivacySettingContactAllowlist, types.PrivacySettingNone)},
}

func privacyValues(values ...types.PrivacySetting) map[types.PrivacySetting]bool {
	result := make(map[types.PrivacySetting]bool, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result
}

func parsePrivacySetting(name, value string) (types.PrivacySettingType, types.PrivacySetting, error) {
	spec, ok := privacySettingSpecs[name]
	if !ok {
		return "", "", fmt.Errorf("pengaturan privasi %q tidak dikenal", name)
	}
	setting := types.PrivacySetting(value)
	if !spec.allowed[setting] {
		return "", "", fmt.Errorf("nilai %q tidak didukung untuk %s", value, name)
	}
	return spec.kind, setting, nil
}

func desktopPrivacySettings(settings types.PrivacySettings) DesktopPrivacySettings {
	return DesktopPrivacySettings{
		GroupAdd: string(settings.GroupAdd), LastSeen: string(settings.LastSeen), Status: string(settings.Status),
		Profile: string(settings.Profile), ReadReceipts: string(settings.ReadReceipts), Online: string(settings.Online),
		CallAdd: string(settings.CallAdd), Messages: string(settings.Messages), Defense: string(settings.Defense),
		Stickers: string(settings.Stickers),
	}
}
