package main

import (
	"testing"

	"github.com/polymorfa/hypermeow/types"
)

func TestParsePrivacySettingValidatesSupportedValues(t *testing.T) {
	tests := []struct {
		name, value string
		wantType    types.PrivacySettingType
		wantValue   types.PrivacySetting
		wantErr     bool
	}{
		{"readreceipts", "all", types.PrivacySettingTypeReadReceipts, types.PrivacySettingAll, false},
		{"last", "contacts", types.PrivacySettingTypeLastSeen, types.PrivacySettingContacts, false},
		{"profile", "none", types.PrivacySettingTypeProfile, types.PrivacySettingNone, false},
		{"readreceipts", "contacts", "", "", true},
		{"groupadd", "known", "", "", true},
		{"unknown", "all", "", "", true},
	}
	for _, test := range tests {
		gotType, gotValue, err := parsePrivacySetting(test.name, test.value)
		if test.wantErr {
			if err == nil {
				t.Errorf("%s=%s unexpectedly accepted", test.name, test.value)
			}
			continue
		}
		if err != nil || gotType != test.wantType || gotValue != test.wantValue {
			t.Errorf("%s=%s = %q/%q, %v; want %q/%q", test.name, test.value, gotType, gotValue, err, test.wantType, test.wantValue)
		}
	}
}

func TestDesktopGroupInfoMapsCommunityRolesAndParticipants(t *testing.T) {
	ownPN := types.NewJID("628999", types.DefaultUserServer)
	ownLID := types.NewJID("999", types.HiddenUserServer)
	info := &types.GroupInfo{
		JID:         types.NewJID("120363", types.GroupServer),
		GroupName:   types.GroupName{Name: "Kelas XI-5"},
		GroupTopic:  types.GroupTopic{Topic: "Info kelas"},
		GroupParent: types.GroupParent{IsParent: true},
		Participants: []types.GroupParticipant{
			{JID: ownLID, PhoneNumber: ownPN, IsAdmin: true, IsSuperAdmin: true},
			{JID: types.NewJID("628111", types.DefaultUserServer), IsAdmin: true},
			{JID: types.NewJID("628222", types.DefaultUserServer)},
		},
	}
	got := desktopGroupInfo(info, ownPN, ownLID)
	if got.JID != info.JID.String() || got.Name != "Kelas XI-5" || got.Topic != "Info kelas" || !got.IsCommunity || !got.IsSuperAdmin || got.ParticipantCount != 3 {
		t.Fatalf("unexpected group DTO: %#v", got)
	}
	if len(got.Participants) != 3 || got.Participants[0].Role != "owner" || got.Participants[1].Role != "admin" || got.Participants[2].Role != "member" {
		t.Fatalf("unexpected participant roles: %#v", got.Participants)
	}
}

func TestDesktopGroupInfoMapsLinkedCommunity(t *testing.T) {
	parent := types.NewJID("1203631", types.GroupServer)
	info := &types.GroupInfo{
		JID:               types.NewJID("1203632", types.GroupServer),
		GroupName:         types.GroupName{Name: "Grup Pengumuman"},
		GroupAnnounce:     types.GroupAnnounce{IsAnnounce: true},
		GroupLinkedParent: types.GroupLinkedParent{LinkedParentJID: parent},
		GroupIsDefaultSub: types.GroupIsDefaultSub{IsDefaultSubGroup: true},
	}
	got := desktopGroupInfo(info, types.EmptyJID, types.EmptyJID)
	if got.ParentJID != parent.String() || !got.IsCommunityAnnounce || got.IsAdmin {
		t.Fatalf("unexpected linked group DTO: %#v", got)
	}
}
