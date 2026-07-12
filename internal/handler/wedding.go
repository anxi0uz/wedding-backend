package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/anxi0uz/wedding-backend/internal/api"
	"github.com/anxi0uz/wedding-backend/internal/models"
	"github.com/anxi0uz/wedding-backend/pkg/storage"
	"github.com/google/uuid"
	"github.com/huandu/go-sqlbuilder"
)

func (s *Server) GetWeddingSettings(w http.ResponseWriter, r *http.Request) {
	item, err := storage.GetOne[models.WeddingSettings](r.Context(), s.DB, "wedding_settings", func(sb *sqlbuilder.SelectBuilder) {
		sb.Where(sb.Equal("id", models.WeddingSettingsID))
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "cannot get wedding settings", "error", err)
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	s.JSON(w, r, http.StatusOK, item, "wedding")
}

func (s *Server) UpdateWeddingSettings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, ok := ctx.Value(UserKey).(*Claims)
	if !ok {
		slog.ErrorContext(ctx, "error while casting claims")
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	if claims.Role != models.AdminRole {
		s.JSON(w, r, http.StatusForbidden, MsgForbidden, RespError)
		return
	}

	var req api.UpdateWeddingSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if req.WeddingAt == nil && req.VenueName == nil && req.VenueAddress == nil && req.Latitude == nil && req.Longitude == nil && req.MapUrl == nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if (req.VenueName != nil && strings.TrimSpace(*req.VenueName) == "") || (req.VenueAddress != nil && strings.TrimSpace(*req.VenueAddress) == "") {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if req.Latitude != nil && (*req.Latitude < -90 || *req.Latitude > 90) {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if req.Longitude != nil && (*req.Longitude < -180 || *req.Longitude > 180) {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if req.MapUrl != nil {
		parsed, err := url.ParseRequestURI(strings.TrimSpace(*req.MapUrl))
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
			return
		}
	}

	item, err := storage.GetOne[models.WeddingSettings](ctx, s.DB, "wedding_settings", func(sb *sqlbuilder.SelectBuilder) {
		sb.Where(sb.Equal("id", models.WeddingSettingsID))
	})
	if err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	if req.WeddingAt != nil {
		item.WeddingAt = req.WeddingAt
	}
	if req.VenueName != nil {
		value := strings.TrimSpace(*req.VenueName)
		item.VenueName = &value
	}
	if req.VenueAddress != nil {
		value := strings.TrimSpace(*req.VenueAddress)
		item.VenueAddress = &value
	}
	if req.Latitude != nil {
		item.Latitude = req.Latitude
	}
	if req.Longitude != nil {
		item.Longitude = req.Longitude
	}
	if req.MapUrl != nil {
		value := strings.TrimSpace(*req.MapUrl)
		item.MapURL = &value
	}
	item.UpdatedAt = time.Now().UTC()

	if err := storage.Update(ctx, "wedding_settings", *item, s.DB, func(ub *sqlbuilder.UpdateBuilder) {
		ub.Where(ub.Equal("id", models.WeddingSettingsID))
	}); err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	s.JSON(w, r, http.StatusOK, item, "wedding")
}

func (s *Server) ListScheduleItems(w http.ResponseWriter, r *http.Request) {
	items, err := storage.GetAll[models.ScheduleItem](r.Context(), "schedule_items", s.DB, func(sb *sqlbuilder.SelectBuilder) {
		sb.OrderBy("position", "start_time", "created_at")
	})
	if err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	s.JSON(w, r, http.StatusOK, items, "schedule")
}

func (s *Server) CreateScheduleItem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, ok := ctx.Value(UserKey).(*Claims)
	if !ok {
		slog.ErrorContext(ctx, "error while casting claims")
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	if claims.Role != models.AdminRole {
		s.JSON(w, r, http.StatusForbidden, MsgForbidden, RespError)
		return
	}

	var req api.CreateScheduleItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if strings.TrimSpace(req.Title) == "" || !validScheduleTime(req.StartTime) {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	position := 0
	if req.Position != nil {
		position = *req.Position
	}
	if position < 0 {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}

	now := time.Now().UTC()
	item := models.ScheduleItem{
		ID: uuid.New(), Title: strings.TrimSpace(req.Title), Description: req.Description,
		StartTime: req.StartTime, Position: position, CreatedAt: now, UpdatedAt: now,
	}
	if err := storage.Create(ctx, "schedule_items", item, s.DB); err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	s.JSON(w, r, http.StatusCreated, item, "schedule_item")
}

func (s *Server) UpdateScheduleItem(w http.ResponseWriter, r *http.Request, scheduleItemID api.ScheduleItemID) {
	ctx := r.Context()
	claims, ok := ctx.Value(UserKey).(*Claims)
	if !ok {
		slog.ErrorContext(ctx, "error while casting claims")
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	if claims.Role != models.AdminRole {
		s.JSON(w, r, http.StatusForbidden, MsgForbidden, RespError)
		return
	}

	var req api.UpdateScheduleItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if req.Title == nil && req.Description == nil && req.StartTime == nil && req.Position == nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if req.StartTime != nil && !validScheduleTime(*req.StartTime) {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if req.Position != nil && *req.Position < 0 {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}

	item, err := storage.GetOne[models.ScheduleItem](ctx, s.DB, "schedule_items", func(sb *sqlbuilder.SelectBuilder) {
		sb.Where(sb.Equal("id", scheduleItemID))
	})
	if errors.Is(err, storage.ErrNotFound) {
		s.JSON(w, r, http.StatusNotFound, MsgNotFound, RespNotFound)
		return
	}
	if err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	if req.Title != nil {
		item.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		item.Description = req.Description
	}
	if req.StartTime != nil {
		item.StartTime = *req.StartTime
	}
	if req.Position != nil {
		item.Position = *req.Position
	}
	item.UpdatedAt = time.Now().UTC()

	if err := storage.Update(ctx, "schedule_items", *item, s.DB, func(ub *sqlbuilder.UpdateBuilder) {
		ub.Where(ub.Equal("id", scheduleItemID))
	}); err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	s.JSON(w, r, http.StatusOK, item, "schedule_item")
}

func (s *Server) DeleteScheduleItem(w http.ResponseWriter, r *http.Request, scheduleItemID api.ScheduleItemID) {
	ctx := r.Context()
	claims, ok := ctx.Value(UserKey).(*Claims)
	if !ok {
		slog.ErrorContext(ctx, "error while casting claims")
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	if claims.Role != models.AdminRole {
		s.JSON(w, r, http.StatusForbidden, MsgForbidden, RespError)
		return
	}

	if _, err := storage.GetOne[models.ScheduleItem](ctx, s.DB, "schedule_items", func(sb *sqlbuilder.SelectBuilder) {
		sb.Where(sb.Equal("id", scheduleItemID))
	}); errors.Is(err, storage.ErrNotFound) {
		s.JSON(w, r, http.StatusNotFound, MsgNotFound, RespNotFound)
		return
	} else if err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	if err := storage.Delete[models.ScheduleItem](ctx, "schedule_items", s.DB, func(db *sqlbuilder.DeleteBuilder) {
		db.Where(db.Equal("id", scheduleItemID))
	}); err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	s.JSON(w, r, http.StatusOK, "deleted", RespSuccess)
}

func validScheduleTime(value string) bool {
	if len(value) != 5 {
		return false
	}
	_, err := time.Parse("15:04", value)
	return err == nil
}
