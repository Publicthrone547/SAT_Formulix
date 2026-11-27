package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/Publicthrone547/SAT_Formulix/internal/core"
)

// setupNotifications checks the permission and registers the category.
func (s *Shell) setupNotifications() {
	log.Printf("notifications not set up yet")
}

// sendReminder posts the "formulas are due" notification.
func (s *Shell) sendReminder(a core.Action) {
	log.Printf("notification dry title=%q", a.Title)
}

// clearReminders removes delivered reminders.
func (s *Shell) clearReminders() {}

// onNotificationResponse handles a button or a click.
func (s *Shell) onNotificationResponse(r notifications.NotificationResult) {}

// requestNotifications asks macOS for permission (blocks until answered).
func (s *Shell) requestNotifications() bool { return false }
