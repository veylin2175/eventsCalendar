package main

import (
	"eventsCalendar/internal/config"
	"eventsCalendar/internal/http-server/handlers/event/createEvent"
	"eventsCalendar/internal/http-server/handlers/event/deleteEvent"
	"eventsCalendar/internal/http-server/handlers/event/getEvents"
	"eventsCalendar/internal/http-server/handlers/event/updateEvent"
	"eventsCalendar/internal/http-server/handlers/user"
	"eventsCalendar/internal/http-server/middleware/mwlogger"
	"eventsCalendar/internal/lib/logger/async"
	"eventsCalendar/internal/lib/logger/sl"
	"eventsCalendar/internal/storage/postgres"
	"eventsCalendar/internal/worker"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	cfg := config.MustLoad()

	baseLog := setupLogger(cfg.Env)

	asyncLog := async.NewAsyncLogger(baseLog, 1000)
	defer func() {
		if handler, ok := asyncLog.Handler().(*async.AsyncHandler); ok {
			handler.Close()
		}
	}()

	asyncLog.Info("Starting events service", slog.String("env", cfg.Env))
	asyncLog.Debug("debug messages are enabled")

	storage, err := postgres.InitDB(cfg)
	if err != nil {
		asyncLog.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}

	reminderWorker := worker.NewReminderWorker(storage, asyncLog)
	archiveWorker := worker.NewArchiveWorker(storage, asyncLog, 10*time.Minute)

	reminderWorker.Start()
	archiveWorker.Start()
	defer func() {
		reminderWorker.Stop()
		archiveWorker.Stop()
	}()

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(mwlogger.New(asyncLog))
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	fileServer := http.FileServer(http.Dir("./static"))

	router.Handle("/static/*", http.StripPrefix("/static", fileServer))

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/index.html")
	})

	router.Post("/create_user", user.New(asyncLog, storage))
	router.Post("/create_event", createEvent.New(asyncLog, storage, reminderWorker))
	router.Post("/update_event", updateEvent.New(asyncLog, storage))
	router.Post("/delete_event", deleteEvent.New(asyncLog, storage))
	router.Get("/events_for_day", getEvents.ByDay(asyncLog, storage))
	router.Get("/events_for_week", getEvents.ByWeek(asyncLog, storage))
	router.Get("/events_for_month", getEvents.ByMonth(asyncLog, storage))

	asyncLog.Info("starting server", slog.String("address", cfg.HTTPServer.Address))

	srv := &http.Server{
		Addr:         cfg.HTTPServer.Address,
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	if err = srv.ListenAndServe(); err != nil {
		asyncLog.Error("failed to start server", sl.Err(err))
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	sign := <-stop

	asyncLog.Info("server stopped", slog.String("signal", sign.String()))

	if err = storage.Close(); err != nil {
		asyncLog.Error("failed to close database", slog.String("error", err.Error()))
	}

	asyncLog.Info("postgres connection closed")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return log
}
