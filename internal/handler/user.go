package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/anxi0uz/wedding-backend/internal/api"
	"github.com/anxi0uz/wedding-backend/internal/models"
	"github.com/anxi0uz/wedding-backend/pkg/storage"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/huandu/go-sqlbuilder"
	"github.com/jackc/pgx/v5/pgconn"
)

type Claims struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Role    string    `json:"role"`
	TokenID string    `json:"token_id"`
	jwt.RegisteredClaims
}

func (s *Server) Login(w http.ResponseWriter, r *http.Request) {
	var req api.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if strings.TrimSpace(req.FirstName) == "" || strings.TrimSpace(req.LastName) == "" {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}

	item, err := storage.GetOne[models.Guest](r.Context(), s.DB, "guests", func(sb *sqlbuilder.SelectBuilder) {
		sb.Where(
			sb.Equal("lower(btrim(first_name))", strings.ToLower(strings.TrimSpace(req.FirstName))),
			sb.Equal("lower(btrim(last_name))", strings.ToLower(strings.TrimSpace(req.LastName))),
		)
	})
	if errors.Is(err, storage.ErrNotFound) {
		s.JSON(w, r, http.StatusNotFound, MsgNotFound, RespNotFound)
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "cannot find guest", "error", err)
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	now := time.Now().UTC()
	item.LastLoginAt = &now
	item.UpdatedAt = now
	if err := storage.Update(r.Context(), "guests", *item, s.DB, func(ub *sqlbuilder.UpdateBuilder) {
		ub.Where(ub.Equal("id", item.ID))
	}); err != nil {
		slog.ErrorContext(r.Context(), "cannot update guest last login", "guest_id", item.ID, "error", err)
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	token, err := s.issueAccessToken(r, item)
	if err != nil {
		slog.ErrorContext(r.Context(), "cannot issue access token", "guest_id", item.ID, "error", err)
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	s.JSON(w, r, http.StatusOK, map[string]any{
		"access_token": token,
		"expires_in":   int(s.cfg.RedisAccessTokenDur().Seconds()),
		"guest":        item,
	}, RespSuccess)
}

func (s *Server) RegisterGuest(w http.ResponseWriter, r *http.Request) {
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

	var req api.RegisterGuestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if strings.TrimSpace(req.FirstName) == "" || strings.TrimSpace(req.LastName) == "" {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}

	now := time.Now().UTC()
	item := models.Guest{
		ID: uuid.New(), FirstName: strings.TrimSpace(req.FirstName), LastName: strings.TrimSpace(req.LastName),
		Role: models.GuestRole, CreatedAt: now, UpdatedAt: now,
	}
	if err := storage.Create(r.Context(), "guests", item, s.DB); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			s.JSON(w, r, http.StatusConflict, "Guest already exists", RespError)
			return
		}
		slog.ErrorContext(r.Context(), "cannot create guest", "error", err)
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	s.JSON(w, r, http.StatusCreated, item, "guest")
}

func (s *Server) RegisterGuestsBatch(w http.ResponseWriter, r *http.Request) {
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

	var req api.RegisterGuestsBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if len(req.Guests) == 0 || len(req.Guests) > 500 {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}

	created := make([]models.Guest, 0, len(req.Guests))
	skipped := make([]api.SkippedGuest, 0)
	seen := make(map[string]struct{}, len(req.Guests))

	for _, input := range req.Guests {
		if strings.TrimSpace(input.FirstName) == "" || strings.TrimSpace(input.LastName) == "" {
			s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
			return
		}

		key := strings.ToLower(strings.TrimSpace(input.FirstName)) + "\x00" + strings.ToLower(strings.TrimSpace(input.LastName))
		if _, ok := seen[key]; ok {
			skipped = append(skipped, api.SkippedGuest{FirstName: input.FirstName, LastName: input.LastName, Reason: api.DuplicateInRequest})
			continue
		}
		seen[key] = struct{}{}

		now := time.Now().UTC()
		item := models.Guest{
			ID: uuid.New(), FirstName: strings.TrimSpace(input.FirstName), LastName: strings.TrimSpace(input.LastName),
			Role: models.GuestRole, CreatedAt: now, UpdatedAt: now,
		}
		if err := storage.Create(r.Context(), "guests", item, s.DB); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				skipped = append(skipped, api.SkippedGuest{FirstName: input.FirstName, LastName: input.LastName, Reason: api.AlreadyExists})
				continue
			}
			slog.ErrorContext(r.Context(), "cannot create batch guest", "error", err)
			s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
			return
		}
		created = append(created, item)
	}

	s.JSON(w, r, http.StatusOK, map[string]any{
		"created":       created,
		"skipped":       skipped,
		"created_count": len(created),
		"skipped_count": len(skipped),
	}, RespSuccess)
}

func (s *Server) ListGuests(w http.ResponseWriter, r *http.Request, params api.ListGuestsParams) {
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

	limit, offset := 100, 0
	if params.Limit != nil {
		limit = *params.Limit
	}
	if params.Offset != nil {
		offset = *params.Offset
	}
	if limit < 1 || limit > 500 || offset < 0 {
		s.JSON(w, r, http.StatusBadRequest, "Invalid pagination", RespError)
		return
	}

	items, err := storage.GetAll[models.Guest](r.Context(), "guests", s.DB, func(sb *sqlbuilder.SelectBuilder) {
		if params.RsvpStatus != nil {
			sb.Where(sb.Equal("rsvp_status", string(*params.RsvpStatus)))
		}
		sb.OrderBy("lower(last_name)", "lower(first_name)")
		sb.Limit(limit).Offset(offset)
	})
	if err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	s.JSON(w, r, http.StatusOK, items, "guests")
}

func (s *Server) UpdateGuestRSVP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	claims, ok := ctx.Value(UserKey).(*Claims)
	if !ok {
		slog.ErrorContext(ctx, "error while casting claims")
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	var req api.UpdateRSVPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}
	if req.Status != api.RSVPDecisionAttending && req.Status != api.RSVPDecisionDeclined && req.Status != api.RSVPDecisionUnsure {
		s.JSON(w, r, http.StatusBadRequest, MsgInvalidBody, RespError)
		return
	}

	item, err := storage.GetOne[models.Guest](r.Context(), s.DB, "guests", func(sb *sqlbuilder.SelectBuilder) {
		sb.Where(sb.Equal("id", claims.ID))
	})
	if errors.Is(err, storage.ErrNotFound) {
		s.JSON(w, r, http.StatusNotFound, MsgNotFound, RespNotFound)
		return
	}
	if err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	rsvpStatus := string(req.Status)
	item.RSVPStatus = &rsvpStatus
	item.Allergies = req.Allergies
	item.UpdatedAt = time.Now().UTC()
	if err := storage.Update(r.Context(), "guests", *item, s.DB, func(ub *sqlbuilder.UpdateBuilder) {
		ub.Where(ub.Equal("id", claims.ID))
	}); err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}

	s.JSON(w, r, http.StatusOK, item, "guest")
}

func (s *Server) GetGuestStats(w http.ResponseWriter, r *http.Request) {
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

	rows, err := storage.GetAll[models.Guest](r.Context(), "guests", s.DB)
	if err != nil {
		s.JSON(w, r, http.StatusInternalServerError, MsgInternalError, RespError)
		return
	}
	stats := models.GuestStats{Total: len(rows)}
	for _, item := range rows {
		if item.RSVPStatus == nil {
			stats.Unanswered++
			continue
		}
		switch *item.RSVPStatus {
		case models.RSVPAttending:
			stats.Attending++
		case models.RSVPDeclined:
			stats.Declined++
		case models.RSVPUnsure:
			stats.Unsure++
		}
	}
	s.JSON(w, r, http.StatusOK, stats, "stats")
}

func (s *Server) issueAccessToken(r *http.Request, item *models.Guest) (string, error) {
	now := time.Now()
	tokenID := uuid.NewString()
	claims := Claims{
		ID:      item.ID,
		Name:    item.FirstName + " " + item.LastName,
		Role:    item.Role,
		TokenID: tokenID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.cfg.JwtOpt.Issuer,
			Audience:  jwt.ClaimStrings{s.cfg.JwtOpt.Audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.RedisAccessTokenDur())),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        tokenID,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.JwtKey)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	if err := s.Redis.Set(r.Context(), "access_token:"+signed, item.ID.String(), s.cfg.RedisAccessTokenDur()).Err(); err != nil {
		return "", fmt.Errorf("store token: %w", err)
	}
	return signed, nil
}
