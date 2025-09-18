package worker

import (
	"eventsCalendar/internal/lib/logger/sl"
	"eventsCalendar/internal/models"
	"eventsCalendar/internal/storage/postgres"
	"log/slog"
	"time"
)

type ReminderWorker struct {
	storage    *postgres.Storage
	log        *slog.Logger
	reminderCh chan models.Reminder
	ticker     *time.Ticker
}

func NewReminderWorker(storage *postgres.Storage, log *slog.Logger) *ReminderWorker {
	return &ReminderWorker{
		storage:    storage,
		log:        log,
		reminderCh: make(chan models.Reminder, 100),
		ticker:     time.NewTicker(1 * time.Minute),
	}
}

func (w *ReminderWorker) Start() {
	go w.processReminders()
	go w.checkScheduledReminders()
}

func (w *ReminderWorker) AddReminder(reminder models.Reminder) {
	w.reminderCh <- reminder
}

func (w *ReminderWorker) processReminders() {
	for reminder := range w.reminderCh {
		time.Sleep(time.Until(reminder.RemindAt))
		w.sendReminder(reminder)
	}
}

func (w *ReminderWorker) checkScheduledReminders() {
	for range w.ticker.C {
		reminders, err := w.storage.GetPendingReminders()
		if err != nil {
			w.log.Error("failed to get pending reminders", sl.Err(err))
			continue
		}

		for _, reminder := range reminders {
			if time.Now().After(reminder.RemindAt) {
				w.sendReminder(reminder)
			} else {
				w.AddReminder(reminder)
			}
		}
	}
}

func (w *ReminderWorker) sendReminder(reminder models.Reminder) {
	w.log.Info("SENDING REMINDER",
		slog.Int64("user_id", reminder.UserID),
		slog.Int64("event_id", reminder.EventID),
		slog.String("text", reminder.Text),
		slog.Time("event_date", reminder.Date),
	)

	if err := w.storage.MarkReminderSent(reminder.EventID); err != nil {
		w.log.Error("failed to mark reminder as sent", sl.Err(err))
	}
}

func (w *ReminderWorker) Stop() {
	w.ticker.Stop()
	close(w.reminderCh)
}
