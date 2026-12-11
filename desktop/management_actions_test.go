package main

import "testing"

func TestParseParticipantJIDsNormalizesPhonesAndDeduplicates(t *testing.T) {
	participants, err := parseParticipantJIDs([]string{"+62 812-3456-7890", "6281234567890", "6289999999999@s.whatsapp.net", ""})
	if err != nil {
		t.Fatalf("parseParticipantJIDs returned error: %v", err)
	}
	if len(participants) != 2 {
		t.Fatalf("expected 2 unique participants, got %d: %v", len(participants), participants)
	}
	if got := participants[0].String(); got != "6281234567890@s.whatsapp.net" {
		t.Fatalf("unexpected normalized phone: %s", got)
	}
}

func TestParseParticipantJIDsRejectsGroupsAndMalformedInput(t *testing.T) {
	for _, input := range [][]string{{"12345"}, {"abc"}, {"12345678@g.us"}, {"62812345678@newsletter"}} {
		if _, err := parseParticipantJIDs(input); err == nil {
			t.Fatalf("expected %v to be rejected", input)
		}
	}
}

func TestParseGroupJIDRejectsDirectChats(t *testing.T) {
	if _, err := parseGroupJID("6281234567890@s.whatsapp.net"); err == nil {
		t.Fatal("expected direct chat JID to be rejected as a group")
	}
	group, err := parseGroupJID("120363403215116621@g.us")
	if err != nil {
		t.Fatalf("valid group JID rejected: %v", err)
	}
	if group.String() != "120363403215116621@g.us" {
		t.Fatalf("unexpected group JID: %s", group)
	}
}
