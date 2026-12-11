package main

import (
	"strings"
	"testing"
)

func TestManagementActionsValidateBeforeTouchingSession(t *testing.T) {
	service := &DesktopService{}
	cases := []struct {
		name string
		run  func() error
		want string
	}{
		{"unsupported disappearing timer", func() error {
			return service.SetGroupDisappearing("120363403215116621@g.us", 123)
		}, "tidak didukung"},
		{"unknown join request action", func() error {
			return service.ResolveGroupJoinRequest("120363403215116621@g.us", "6281234567890", "maybe")
		}, "tidak dikenal"},
		{"unknown group setting", func() error {
			return service.UpdateGroupSetting("120363403215116621@g.us", "nuclear", true)
		}, "tidak dikenal"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := testCase.run()
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("expected error containing %q, got %v", testCase.want, err)
			}
		})
	}
}

func TestContactProfileRejectsGroupJID(t *testing.T) {
	service := &DesktopService{}
	if _, err := service.ContactProfile("120363403215116621@g.us"); err == nil {
		t.Fatal("expected group JID to be rejected as a contact profile")
	}
}
