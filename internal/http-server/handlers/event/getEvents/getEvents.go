package getEvents

import (
	"eventsCalendar/internal/lib/api/response"
	"eventsCalendar/internal/lib/logger/sl"
	"eventsCalendar/internal/models"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type EventResponse struct {
	Date string `json:"date"`
	Text string `json:"text"`
}

type Response struct {
	response.Response
	Events []EventResponse `json:"events"`
}

//go:generate go run github.com/vektra/mockery/v2@v2.51.1 --name=GetEvents
type GetEvents interface {
	GetEventsByDay(userID int64, date string) ([]models.Event, error)
	GetEventsByWeek(userID int64, date time.Time) ([]models.Event, error)
	GetEventsByMonth(userID int64, year int, month time.Month) ([]models.Event, error)
}

func ByDay(log *slog.Logger, event GetEvents) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.event.getEvents.ByDay"

		log = log.With(
			slog.String("op", op),
		)

		userIDStr := r.URL.Query().Get("user_id")
		date := r.URL.Query().Get("date")

		if userIDStr == "" || date == "" {
			log.Error("missing required parameters")
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("user_id and date parameters are required"))
			return
		}

		userID, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			log.Error("invalid user_id", sl.Err(err))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid user_id"))
			return
		}

		log.Info("request parameters", slog.Int64("user_id", userID), slog.String("date", date))

		if err = validator.New().Var(date, "required"); err != nil {
			log.Error("invalid date", sl.Err(err))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("date is required"))
			return
		}

		events, err := event.GetEventsByDay(userID, date)
		if err != nil {
			log.Error("failed to get events", sl.Err(err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to get events"))
			return
		}

		responseEvents := make([]EventResponse, 0, len(events))
		for _, e := range events {
			responseEvents = append(responseEvents, EventResponse{
				Date: e.Date,
				Text: e.Text,
			})
		}

		log.Info("got events", slog.Int("count", len(events)))

		responseOK(w, r, responseEvents)
	}
}

func ByWeek(log *slog.Logger, event GetEvents) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.event.getEvents.ByWeek"

		log = log.With(
			slog.String("op", op),
		)

		userIDStr := r.URL.Query().Get("user_id")
		date := r.URL.Query().Get("date")

		if userIDStr == "" || date == "" {
			log.Error("missing required parameters")
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("user_id and date parameters are required"))
			return
		}

		userID, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			log.Error("invalid user_id", sl.Err(err))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid user_id"))
			return
		}

		log.Info("request parameters", slog.Int64("user_id", userID), slog.String("date", date))

		parsedDate, err := time.Parse("2006-01-02", date)
		if err != nil {
			log.Error("invalid date format", sl.Err(err))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid date format, use YYYY-MM-DD"))
			return
		}

		events, err := event.GetEventsByWeek(userID, parsedDate)
		if err != nil {
			log.Error("failed to get events", sl.Err(err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to get events"))
			return
		}

		responseEvents := make([]EventResponse, 0, len(events))
		for _, e := range events {
			responseEvents = append(responseEvents, EventResponse{
				Date: e.Date,
				Text: e.Text,
			})
		}

		log.Info("got events", slog.Int("count", len(events)))

		responseOK(w, r, responseEvents)
	}
}

func ByMonth(log *slog.Logger, event GetEvents) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.event.getEvents.ByMonth"

		log = log.With(
			slog.String("op", op),
		)

		userIDStr := r.URL.Query().Get("user_id")
		date := r.URL.Query().Get("date")

		if userIDStr == "" || date == "" {
			log.Error("missing required parameters")
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("user_id and date parameters are required"))
			return
		}

		userID, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			log.Error("invalid user_id", sl.Err(err))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid user_id"))
			return
		}

		log.Info("request parameters", slog.Int64("user_id", userID), slog.String("date", date))

		parsedDate, err := time.Parse("2006-01-02", date)
		if err != nil {
			log.Error("invalid date format", sl.Err(err))
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid date format, use YYYY-MM-DD"))
			return
		}

		year := parsedDate.Year()
		month := parsedDate.Month()

		events, err := event.GetEventsByMonth(userID, year, month)
		if err != nil {
			log.Error("failed to get events", sl.Err(err))
			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to get events"))
			return
		}

		responseEvents := make([]EventResponse, 0, len(events))
		for _, e := range events {
			responseEvents = append(responseEvents, EventResponse{
				Date: e.Date,
				Text: e.Text,
			})
		}

		log.Info("got events", slog.Int("count", len(events)))

		responseOK(w, r, responseEvents)
	}
}

func responseOK(w http.ResponseWriter, r *http.Request, events []EventResponse) {
	render.JSON(w, r, Response{
		Response: response.OK(),
		Events:   events,
	})
}
