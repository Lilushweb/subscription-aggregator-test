package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"subscription-aggregator-test/internal/domain"
	"subscription-aggregator-test/internal/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	defaultLimit  = 20
	maxLimit      = 100
	dateLayout    = "01-2006"
)

// Handler — HTTP-обработчики для API подписок.
type Handler struct {
	uc *usecase.SubscriptionUseCase
}

func NewHandler(uc *usecase.SubscriptionUseCase) *Handler {
	return &Handler{uc: uc}
}

// subscriptionToResponse конвертирует доменную сущность в DTO ответа.
func subscriptionToResponse(s *domain.Subscription) SubscriptionResponse {
	resp := SubscriptionResponse{
		ID:          s.ID,
		UserID:      s.UserID.String(),
		ServiceName: s.ServiceName,
		Price:       s.Price,
		StartDate:   domain.FormatMonthYear(s.StartDate),
	}
	if s.EndDate != nil {
		s := domain.FormatMonthYear(*s.EndDate)
		resp.EndDate = &s
	}
	return resp
}

// parseMonthYear парсит "MM-YYYY" в первый день месяца.
func parseMonthYear(s string) (time.Time, error) {
	return time.Parse(dateLayout, s)
}

// CreateSubscription создаёт запись о подписке.
// @Summary      Создать подписку
// @Description  Создаёт новую запись о подписке
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        body  body  CreateSubscriptionRequest  true  "Данные подписки"
// @Success      201   {object}  SubscriptionResponse
// @Failure      400   {object}  map[string]string
// @Failure      500   {object}  map[string]string
// @Router       /subscriptions [post]
func (h *Handler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("handler: invalid create request body", "err", err)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		slog.Warn("handler: invalid user_id", "user_id", req.UserID)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user_id"})
		return
	}
	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		slog.Warn("handler: invalid start_date", "start_date", req.StartDate)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid start_date, use MM-YYYY"})
		return
	}
	if req.ServiceName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "service_name is required"})
		return
	}
	if req.Price < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "price must be >= 0"})
		return
	}

	sub := &domain.Subscription{
		UserID:      userID,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		StartDate:   startDate,
	}
	if req.EndDate != nil && *req.EndDate != "" {
		endDate, err := parseMonthYear(*req.EndDate)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid end_date, use MM-YYYY"})
			return
		}
		sub.EndDate = &endDate
	}

	if err := h.uc.Create(ctx, sub); err != nil {
		slog.Error("handler: create subscription failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	w.Header().Set("Location", "/subscriptions/"+strconv.FormatInt(sub.ID, 10))
	writeJSON(w, http.StatusCreated, subscriptionToResponse(sub))
}

// GetSubscription возвращает подписку по ID.
// @Summary      Получить подписку по ID
// @Description  Возвращает запись о подписке по идентификатору
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      int  true  "ID подписки"
// @Success      200  {object}  SubscriptionResponse
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /subscriptions/{id} [get]
func (h *Handler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	sub, err := h.uc.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "subscription not found"})
			return
		}
		slog.Error("handler: get subscription failed", "id", id, "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	writeJSON(w, http.StatusOK, subscriptionToResponse(sub))
}

// UpdateSubscription обновляет подписку.
// @Summary      Обновить подписку
// @Description  Обновляет запись о подписке по ID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id    path      int  true  "ID подписки"
// @Param        body  body      UpdateSubscriptionRequest  true  "Поля для обновления"
// @Success      200   {object}  SubscriptionResponse
// @Failure      400   {object}  map[string]string
// @Failure      404   {object}  map[string]string
// @Router       /subscriptions/{id} [put]
func (h *Handler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	sub, err := h.uc.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "subscription not found"})
			return
		}
		slog.Error("handler: get subscription for update failed", "id", id, "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	var req UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.ServiceName != nil {
		sub.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		if *req.Price < 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "price must be >= 0"})
			return
		}
		sub.Price = *req.Price
	}
	if req.UserID != nil {
		uid, err := uuid.Parse(*req.UserID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user_id"})
			return
		}
		sub.UserID = uid
	}
	if req.StartDate != nil {
		t, err := parseMonthYear(*req.StartDate)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid start_date, use MM-YYYY"})
			return
		}
		sub.StartDate = t
	}
	if req.EndDate != nil {
		if *req.EndDate == "" {
			sub.EndDate = nil
		} else {
			t, err := parseMonthYear(*req.EndDate)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid end_date, use MM-YYYY"})
				return
			}
			sub.EndDate = &t
		}
	}

	if err := h.uc.Update(ctx, sub); err != nil {
		slog.Error("handler: update subscription failed", "id", id, "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	writeJSON(w, http.StatusOK, subscriptionToResponse(sub))
}

// DeleteSubscription удаляет подписку.
// @Summary      Удалить подписку
// @Description  Удаляет запись о подписке по ID
// @Tags         subscriptions
// @Param        id   path      int  true  "ID подписки"
// @Success      204
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /subscriptions/{id} [delete]
func (h *Handler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	_, err = h.uc.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "subscription not found"})
			return
		}
		slog.Error("handler: get subscription for delete failed", "id", id, "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	if err := h.uc.Delete(ctx, id); err != nil {
		slog.Error("handler: delete subscription failed", "id", id, "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListSubscriptions возвращает список подписок с пагинацией и фильтрами.
// @Summary      Список подписок
// @Description  Возвращает список подписок с пагинацией и опциональными фильтрами по user_id и service_name
// @Tags         subscriptions
// @Produce      json
// @Param        limit         query     int     false  "Лимит"  default(20)
// @Param        offset        query     int     false  "Смещение"  default(0)
// @Param        user_id       query     string  false  "UUID пользователя"
// @Param        service_name  query     string  false  "Название сервиса"
// @Success      200  {object}  ListSubscriptionsResponse
// @Router       /subscriptions [get]
func (h *Handler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	limit := parseIntQuery(r, "limit", defaultLimit)
	offset := parseIntQuery(r, "offset", 0)
	if limit > maxLimit {
		limit = maxLimit
	}
	if limit < 1 {
		limit = defaultLimit
	}
	if offset < 0 {
		offset = 0
	}

	var userID *uuid.UUID
	if u := r.URL.Query().Get("user_id"); u != "" {
		parsed, err := uuid.Parse(u)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user_id"})
			return
		}
		userID = &parsed
	}
	var serviceName *string
	if s := r.URL.Query().Get("service_name"); s != "" {
		serviceName = &s
	}

	list, err := h.uc.List(ctx, userID, serviceName, limit, offset)
	if err != nil {
		slog.Error("handler: list subscriptions failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	items := make([]SubscriptionResponse, 0, len(list))
	for _, s := range list {
		items = append(items, subscriptionToResponse(s))
	}
	writeJSON(w, http.StatusOK, ListSubscriptionsResponse{Subscriptions: items, Total: len(items)})
}

// TotalCost возвращает суммарную стоимость подписок за период с фильтрами.
// @Summary      Суммарная стоимость за период
// @Description  Подсчёт суммарной стоимости всех подписок за выбранный период с фильтрацией по user_id и названию подписки
// @Tags         subscriptions
// @Produce      json
// @Param        start_date    query     string  true   "Начало периода (MM-YYYY)"
// @Param        end_date      query     string  true   "Конец периода (MM-YYYY)"
// @Param        user_id       query     string  false  "UUID пользователя"
// @Param        service_name  query     string  false  "Название сервиса"
// @Success      200  {object}  TotalCostResponse
// @Failure      400  {object}  map[string]string
// @Router       /subscriptions/total [get]
func (h *Handler) TotalCost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	startStr := r.URL.Query().Get("start_date")
	endStr := r.URL.Query().Get("end_date")
	if startStr == "" || endStr == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "start_date and end_date are required"})
		return
	}

	startDate, err := parseMonthYear(startStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid start_date, use MM-YYYY"})
		return
	}
	endDate, err := parseMonthYear(endStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid end_date, use MM-YYYY"})
		return
	}
	// Период: первый день start месяца — последний день end месяца
	endDate = endDate.AddDate(0, 1, -1)

	var userID *uuid.UUID
	if u := r.URL.Query().Get("user_id"); u != "" {
		parsed, err := uuid.Parse(u)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user_id"})
			return
		}
		userID = &parsed
	}
	var serviceName *string
	if s := r.URL.Query().Get("service_name"); s != "" {
		serviceName = &s
	}

	total, err := h.uc.CalculateTotal(ctx, startDate, endDate, userID, serviceName)
	if err != nil {
		slog.Error("handler: total cost failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	writeJSON(w, http.StatusOK, TotalCostResponse{Total: total})
}

func parseIntQuery(r *http.Request, key string, defaultVal int) int {
	s := r.URL.Query().Get(key)
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
