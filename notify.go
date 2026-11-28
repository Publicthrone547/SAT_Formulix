package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/Publicthrone547/SAT_Formulix/internal/core"
)

const (
	dueCategory = "due"
	dueNoteID   = "formulix-due"
)

// setupNotifications checks the permission (installed, not dry) and
// registers the category with its two buttons.
func (s *Shell) setupNotifications() {
	if s.env.dry {
		log.Printf("notifications dry")
		return
	}
	if s.env.installed {
		ok, err := s.notes.CheckNotificationAuthorization()
		log.Printf("notifications authorized=%v err=%v", ok, err)
		s.setSys(func(v *core.SystemView) { v.Notifications = ok })
	}
	s.mu.Lock()
	lang := s.st.Settings.Lang
	s.mu.Unlock()
	go s.registerCategory(lang)
}

// registerCategory registers the reminder's two buttons in a language.
// Registering again replaces the labels.
func (s *Shell) registerCategory(lang string) {
	if s.env.dry || s.notes == nil {
		return
	}
	study, later := "Study now", "In 1 hour"
	if lang == "ru" {
		study, later = "Учить", "Через час"
	}
	err := s.notes.RegisterNotificationCategory(notifications.NotificationCategory{
		ID: dueCategory,
		Actions: []notifications.NotificationAction{
			{ID: "study", Title: study},
			{ID: "snooze", Title: later},
		},
	})
	log.Printf("notifications category=%s lang=%s err=%v", dueCategory, lang, err)
}

// sendReminder posts the "formulas are due" notification. A fixed
// identifier makes a new reminder replace the previous one.
func (s *Shell) sendReminder(a core.Action) {
	if s.env.dry {
		log.Printf("notification dry id=%s title=%q", dueNoteID, a.Title)
		return
	}
	go func() {
		s.clearReminders()
		err := s.notes.SendNotificationWithActions(notifications.NotificationOptions{
			ID: dueNoteID, Title: a.Title, Body: a.Body, CategoryID: dueCategory, ThreadID: "due",
		})
		log.Printf("notification sent id=%s err=%v", dueNoteID, err)
		if err == nil {
			s.notifMu.Lock()
			s.delivered = append(s.delivered, dueNoteID)
			s.notifMu.Unlock()
		}
	}()
}

// clearReminders removes the delivered reminder: a session started, the due
// count reached zero, or reminders were snoozed.
func (s *Shell) clearReminders() {
	if s.env.dry || s.notes == nil {
		return
	}
	s.notifMu.Lock()
	ids := s.delivered
	s.delivered = nil
	s.notifMu.Unlock()
	for _, id := range ids {
		_ = s.notes.RemoveDeliveredNotification(id)
	}
}

// onNotificationResponse handles a button or a click on the notification.
func (s *Shell) onNotificationResponse(r notifications.NotificationResult) {
	if r.Error != nil {
		log.Printf("notification response err=%q", r.Error)
		return
	}
	id := r.Response.ActionIdentifier
	log.Printf("notification response action=%s", id)
	switch id {
	case "snooze":
		s.snooze(60)
	case "study", notifications.DefaultActionIdentifier:
		s.studyNow("notification")
	}
}

// requestNotifications asks macOS for permission. It blocks until the owner
// answers, so it never runs under the state lock.
func (s *Shell) requestNotifications() bool {
	if s.env.quiet() {
		log.Printf("notifications request skipped installed=%v dry=%v", s.env.installed, s.env.dry)
		return false
	}
	ok, err := s.notes.RequestNotificationAuthorization()
	log.Printf("notifications request authorized=%v err=%v", ok, err)
	s.setSys(func(v *core.SystemView) { v.Notifications = ok })
	s.push(s.Snapshot())
	return ok
}
