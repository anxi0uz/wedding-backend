package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/anxi0uz/wedding-backend/internal/api"
	"github.com/anxi0uz/wedding-backend/internal/models"
	"github.com/anxi0uz/wedding-backend/pkg/storage"
	"github.com/google/uuid"
	"github.com/huandu/go-sqlbuilder"
)

func (s *Server) ListMenuItems(w http.ResponseWriter, r *http.Request) {
	items, err := storage.GetAll[models.MenuItem](r.Context(), "menu_items", s.DB, func(sb *sqlbuilder.SelectBuilder) {
		sb.OrderBy("position", "created_at")
	})
	if err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	s.JSON(w, r, http.StatusOK, items, "menu")
}

func (s *Server) CreateMenuItem(w http.ResponseWriter, r *http.Request) {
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

	var req api.CreateMenuItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}

	position := 0
	if req.Position != nil {
		position = *req.Position
	}
	now := time.Now().UTC()
	item := models.MenuItem{
		ID: uuid.New(), Name: strings.TrimSpace(req.Name), Description: req.Description,
		Position: position, CreatedAt: now, UpdatedAt: now,
	}
	if err := storage.Create(r.Context(), "menu_items", item, s.DB); err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	s.JSON(w, r, http.StatusCreated, item, "menu_item")
}

func (s *Server) UpdateMenuItem(w http.ResponseWriter, r *http.Request, menuItemID api.MenuItemID) {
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

	var req api.UpdateMenuItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if req.Name == nil && req.Description == nil && req.Position == nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}

	item, err := storage.GetOne[models.MenuItem](r.Context(), s.DB, "menu_items", func(sb *sqlbuilder.SelectBuilder) {
		sb.Where(sb.Equal("id", menuItemID))
	})
	if errors.Is(err, storage.ErrNotFound) {
		s.JSON(w, r, http.StatusNotFound, MsgNotFound, RespNotFound)
		return
	}
	if err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	if req.Name != nil {
		if strings.TrimSpace(*req.Name) == "" {
			s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
			return
		}
		item.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		item.Description = req.Description
	}
	if req.Position != nil {
		item.Position = *req.Position
	}
	item.UpdatedAt = time.Now().UTC()

	if err := storage.Update(r.Context(), "menu_items", *item, s.DB, func(ub *sqlbuilder.UpdateBuilder) {
		ub.Where(ub.Equal("id", menuItemID))
	}); err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	s.JSON(w, r, http.StatusOK, item, "menu_item")
}

func (s *Server) DeleteMenuItem(w http.ResponseWriter, r *http.Request, menuItemID api.MenuItemID) {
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

	if _, err := storage.GetOne[models.MenuItem](r.Context(), s.DB, "menu_items", func(sb *sqlbuilder.SelectBuilder) {
		sb.Where(sb.Equal("id", menuItemID))
	}); errors.Is(err, storage.ErrNotFound) {
		s.JSON(w, r, http.StatusNotFound, MsgNotFound, RespNotFound)
		return
	} else if err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	if err := storage.Delete[models.MenuItem](r.Context(), "menu_items", s.DB, func(db *sqlbuilder.DeleteBuilder) {
		db.Where(db.Equal("id", menuItemID))
	}); err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	s.JSON(w, r, http.StatusOK, "deleted", RespSuccess)
}
