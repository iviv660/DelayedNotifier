package v1

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/iviv660/DelayedNotifier/internal/service"
)

type API struct {
	router  chi.Router
	service service.NotificationService
}

func NewAPI(r chi.Router, svc service.NotificationService) *API {
	api := &API{
		router:  r,
		service: svc,
	}
	api.registerRoutes()
	return api
}

func (a *API) Router() chi.Router {
	return a.router
}

type createNotificationRequest struct {
	UserID  int64     `json:"user_id"`
	Channel string    `json:"channel"`
	Text    string    `json:"text"`
	SendAt  time.Time `json:"send_at"`
}

func (a *API) registerRoutes() {
	a.router.Route("/notify", func(r chi.Router) {
		r.Post("/", a.handleCreateNotification)
		r.Get("/{id}", a.handleGetNotification)
		r.Delete("/{id}", a.handleCancelNotification)
	})
}

func (a *API) handleCreateNotification(w http.ResponseWriter, r *http.Request) {
	var req createNotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.UserID == 0 || req.Channel == "" || req.Text == "" {
		writeError(w, http.StatusBadRequest, "user_id, channel and text are required")
		return
	}

	input := service.CreateNotificationInput{
		UserID:  req.UserID,
		Channel: req.Channel,
		Text:    req.Text,
		SendAt:  req.SendAt,
	}

	notif, err := a.service.Schedule(r.Context(), input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to schedule notification")
		return
	}

	writeJSON(w, http.StatusCreated, notif)
}

func (a *API) handleGetNotification(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be integer")
		return
	}

	notif, err := a.service.GetStatus(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "notification not found")
		return
	}

	writeJSON(w, http.StatusOK, notif)
}

func (a *API) handleCancelNotification(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be integer")
		return
	}

	if err := a.service.Cancel(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, "notification not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	type errResp struct {
		Error string `json:"error"`
	}
	writeJSON(w, status, errResp{Error: msg})
}
