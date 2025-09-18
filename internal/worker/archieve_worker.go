package worker

import (
	"eventsCalendar/internal/lib/logger/sl"
	"eventsCalendar/internal/storage/postgres"
	"log/slog"
	"time"
)

type ArchiveWorker struct {
	storage *postgres.Storage
	log     *slog.Logger
	ticker  *time.Ticker
}

func NewArchiveWorker(storage *postgres.Storage, log *slog.Logger, interval time.Duration) *ArchiveWorker {
	return &ArchiveWorker{
		storage: storage,
		log:     log,
		ticker:  time.NewTicker(interval),
	}
}

func (w *ArchiveWorker) Start() {
	go w.archiveOldEvents()
}

func (w *ArchiveWorker) archiveOldEvents() {
	for range w.ticker.C {
		w.log.Info("starting archive process")

		cutoffDate := time.Now().AddDate(0, 0, -30)
		count, err := w.storage.ArchiveOldEvents(cutoffDate)
		if err != nil {
			w.log.Error("failed to archive events", sl.Err(err))
			continue
		}

		w.log.Info("archive completed", slog.Int("events_archived", count))
	}
}

func (w *ArchiveWorker) Stop() {
	w.ticker.Stop()
}
