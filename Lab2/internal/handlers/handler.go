package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"lab2/internal/middleware"
	"lab2/internal/models"
	"lab2/internal/service"
)

// Handler содержит маршруты и зависимости HTTP-слоя.
type Handler struct {
	services *service.Services
	authMW   *middleware.AuthMiddleware
}

func NewHandler(services *service.Services) *Handler {
	return &Handler{
		services: services,
		authMW:   middleware.NewAuthMiddleware(services.Auth),
	}
}

func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", h.handleHealth)
	mux.HandleFunc("GET /api/v1/health", h.handleHealth)

	mux.HandleFunc("POST /api/v1/auth/login", h.handleLogin)

	mux.HandleFunc("GET /api/v1/swagger", h.handleSwaggerPage)
	mux.HandleFunc("GET /api/v1/openapi.json", h.handleOpenAPI)

	mux.HandleFunc("POST /api/v1/terminal/authorize", h.authMW.RequireAuth(h.handleTerminalAuthorize))
	mux.HandleFunc("GET /api/v1/terminal/keys", h.authMW.RequireAuth(h.handleTerminalKeys))

	mux.HandleFunc("GET /api/v1/users", h.authMW.RequireAuth(h.handleUsersList))
	mux.HandleFunc("POST /api/v1/users", h.authMW.RequireAuth(h.handleUsersCreate))
	mux.HandleFunc("GET /api/v1/users/{id}", h.authMW.RequireAuth(h.handleUsersGet))
	mux.HandleFunc("PUT /api/v1/users/{id}", h.authMW.RequireAuth(h.handleUsersUpdate))
	mux.HandleFunc("DELETE /api/v1/users/{id}", h.authMW.RequireAuth(h.handleUsersDelete))

	mux.HandleFunc("GET /api/v1/keys", h.authMW.RequireAuth(h.handleKeysList))
	mux.HandleFunc("POST /api/v1/keys", h.authMW.RequireAuth(h.handleKeysCreate))
	mux.HandleFunc("GET /api/v1/keys/{id}", h.authMW.RequireAuth(h.handleKeysGet))
	mux.HandleFunc("PUT /api/v1/keys/{id}", h.authMW.RequireAuth(h.handleKeysUpdate))
	mux.HandleFunc("DELETE /api/v1/keys/{id}", h.authMW.RequireAuth(h.handleKeysDelete))

	mux.HandleFunc("GET /api/v1/cards", h.authMW.RequireAuth(h.handleCardsList))
	mux.HandleFunc("POST /api/v1/cards", h.authMW.RequireAuth(h.handleCardsCreate))
	mux.HandleFunc("GET /api/v1/cards/{id}", h.authMW.RequireAuth(h.handleCardsGet))
	mux.HandleFunc("PUT /api/v1/cards/{id}", h.authMW.RequireAuth(h.handleCardsUpdate))
	mux.HandleFunc("DELETE /api/v1/cards/{id}", h.authMW.RequireAuth(h.handleCardsDelete))

	mux.HandleFunc("GET /api/v1/terminals", h.authMW.RequireAuth(h.handleTerminalsList))
	mux.HandleFunc("POST /api/v1/terminals", h.authMW.RequireAuth(h.handleTerminalsCreate))
	mux.HandleFunc("GET /api/v1/terminals/{id}", h.authMW.RequireAuth(h.handleTerminalsGet))
	mux.HandleFunc("PUT /api/v1/terminals/{id}", h.authMW.RequireAuth(h.handleTerminalsUpdate))
	mux.HandleFunc("DELETE /api/v1/terminals/{id}", h.authMW.RequireAuth(h.handleTerminalsDelete))

	mux.HandleFunc("GET /api/v1/transactions", h.authMW.RequireAuth(h.handleTransactionsList))
	mux.HandleFunc("POST /api/v1/transactions", h.authMW.RequireAuth(h.handleTransactionsCreate))
	mux.HandleFunc("GET /api/v1/transactions/{id}", h.authMW.RequireAuth(h.handleTransactionsGet))
	mux.HandleFunc("PUT /api/v1/transactions/{id}", h.authMW.RequireAuth(h.handleTransactionsUpdate))
	mux.HandleFunc("DELETE /api/v1/transactions/{id}", h.authMW.RequireAuth(h.handleTransactionsDelete))

	return mux
}

func (h *Handler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	token, user, err := h.services.Auth.Login(req.Login, req.Password)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

type userRequest struct {
	Login    string `json:"login"`
	FullName string `json:"full_name"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (h *Handler) handleUsersList(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	items, err := h.services.Users.List()
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) handleUsersCreate(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	var req userRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	item := &models.User{
		Login:    req.Login,
		FullName: req.FullName,
		Role:     req.Role,
	}

	if err := h.services.Users.Create(item, req.Password); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) handleUsersGet(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	claims := mustClaims(r)
	if claims.Role != models.RoleAdmin && claims.UserID != id {
		writeError(w, service.ErrForbidden)
		return
	}

	item, err := h.services.Users.GetByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) handleUsersUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	var req userRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	claims := mustClaims(r)
	if claims.Role != models.RoleAdmin && claims.UserID != id {
		writeError(w, service.ErrForbidden)
		return
	}

	role := req.Role
	if claims.Role != models.RoleAdmin {
		currentUser, err := h.services.Users.GetByID(id)
		if err != nil {
			writeError(w, err)
			return
		}
		role = currentUser.Role
	}

	item := &models.User{
		ID:       id,
		Login:    req.Login,
		FullName: req.FullName,
		Role:     role,
	}

	if err := h.services.Users.Update(item, req.Password); err != nil {
		writeError(w, err)
		return
	}

	updated, err := h.services.Users.GetByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) handleUsersDelete(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.services.Users.Delete(id); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"result": "deleted"})
}

type keyRequest struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	KeyValue    string `json:"key_value"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}

func (h *Handler) handleKeysList(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	items, err := h.services.Keys.List()
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) handleKeysCreate(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	var req keyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	item := &models.Key{
		Name:        req.Name,
		Version:     req.Version,
		KeyValue:    req.KeyValue,
		Description: req.Description,
		IsActive:    req.IsActive,
	}

	if err := h.services.Keys.Create(item); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) handleKeysGet(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	item, err := h.services.Keys.GetByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) handleKeysUpdate(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	var req keyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	item := &models.Key{
		ID:          id,
		Name:        req.Name,
		Version:     req.Version,
		KeyValue:    req.KeyValue,
		Description: req.Description,
		IsActive:    req.IsActive,
	}

	if err := h.services.Keys.Update(item); err != nil {
		writeError(w, err)
		return
	}

	updated, err := h.services.Keys.GetByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) handleKeysDelete(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.services.Keys.Delete(id); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"result": "deleted"})
}

type cardRequest struct {
	CardNumber string  `json:"card_number"`
	OwnerName  string  `json:"owner_name"`
	Balance    float64 `json:"balance"`
	IsBlocked  bool    `json:"is_blocked"`
	ExpiresAt  string  `json:"expires_at"`
	KeyID      int64   `json:"key_id"`
}

func (h *Handler) handleCardsList(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	items, err := h.services.Cards.List()
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) handleCardsCreate(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	var req cardRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	expiresAt, err := parseTime(req.ExpiresAt)
	if err != nil {
		writeError(w, err)
		return
	}

	item := &models.Card{
		CardNumber: req.CardNumber,
		OwnerName:  req.OwnerName,
		Balance:    req.Balance,
		IsBlocked:  req.IsBlocked,
		ExpiresAt:  expiresAt,
		KeyID:      req.KeyID,
	}

	if err := h.services.Cards.Create(item); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) handleCardsGet(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	item, err := h.services.Cards.GetByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) handleCardsUpdate(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	var req cardRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	expiresAt, err := parseTime(req.ExpiresAt)
	if err != nil {
		writeError(w, err)
		return
	}

	item := &models.Card{
		ID:         id,
		CardNumber: req.CardNumber,
		OwnerName:  req.OwnerName,
		Balance:    req.Balance,
		IsBlocked:  req.IsBlocked,
		ExpiresAt:  expiresAt,
		KeyID:      req.KeyID,
	}

	if err := h.services.Cards.Update(item); err != nil {
		writeError(w, err)
		return
	}

	updated, err := h.services.Cards.GetByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) handleCardsDelete(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.services.Cards.Delete(id); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"result": "deleted"})
}

type terminalRequest struct {
	SerialNumber string `json:"serial_number"`
	Name         string `json:"name"`
	Address      string `json:"address"`
	Description  string `json:"description"`
	IsActive     bool   `json:"is_active"`
}

func (h *Handler) handleTerminalsList(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	items, err := h.services.Terminals.List()
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) handleTerminalsCreate(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	var req terminalRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	item := &models.Terminal{
		SerialNumber: req.SerialNumber,
		Name:         req.Name,
		Address:      req.Address,
		Description:  req.Description,
		IsActive:     req.IsActive,
	}

	if err := h.services.Terminals.Create(item); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) handleTerminalsGet(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	item, err := h.services.Terminals.GetByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) handleTerminalsUpdate(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	var req terminalRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	item := &models.Terminal{
		ID:           id,
		SerialNumber: req.SerialNumber,
		Name:         req.Name,
		Address:      req.Address,
		Description:  req.Description,
		IsActive:     req.IsActive,
	}

	if err := h.services.Terminals.Update(item); err != nil {
		writeError(w, err)
		return
	}

	updated, err := h.services.Terminals.GetByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) handleTerminalsDelete(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.services.Terminals.Delete(id); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"result": "deleted"})
}

type transactionRequest struct {
	Amount               float64 `json:"amount"`
	CardID               int64   `json:"card_id"`
	TerminalID           int64   `json:"terminal_id"`
	Status               string  `json:"status"`
	AuthorizationMessage string  `json:"authorization_message"`
}

func (h *Handler) handleTransactionsList(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	items, err := h.services.Transactions.List()
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) handleTransactionsCreate(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	var req transactionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	item := &models.Transaction{
		Amount:           req.Amount,
		CardID:           req.CardID,
		TerminalID:       req.TerminalID,
		Status:           req.Status,
		AuthorizationMsg: req.AuthorizationMessage,
	}

	if err := h.services.Transactions.Create(item); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) handleTransactionsGet(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	item, err := h.services.Transactions.GetByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) handleTransactionsUpdate(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	var req transactionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	item := &models.Transaction{
		ID:               id,
		Amount:           req.Amount,
		CardID:           req.CardID,
		TerminalID:       req.TerminalID,
		Status:           req.Status,
		AuthorizationMsg: req.AuthorizationMessage,
	}

	if err := h.services.Transactions.Update(item); err != nil {
		writeError(w, err)
		return
	}

	updated, err := h.services.Transactions.GetByID(id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) handleTransactionsDelete(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	id, err := parsePathID(r)
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.services.Transactions.Delete(id); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"result": "deleted"})
}

func (h *Handler) handleTerminalAuthorize(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	var req service.AuthorizeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}

	response, err := h.services.Terminal.Authorize(req)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleTerminalKeys(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(r) {
		writeError(w, service.ErrForbidden)
		return
	}

	items, err := h.services.Terminal.ListKeys()
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func mustClaims(r *http.Request) *service.AuthClaims {
	return middleware.ClaimsFromContext(r.Context())
}

func requireAdmin(r *http.Request) bool {
	claims := mustClaims(r)
	return claims != nil && claims.Role == models.RoleAdmin
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"ошибка сериализации ответа: %v"}`, err), http.StatusInternalServerError)
	}
}

func decodeJSON(r *http.Request, dst interface{}) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return fmt.Errorf("%w: некорректный json", service.ErrValidation)
	}

	return nil
}

func parsePathID(r *http.Request) (int64, error) {
	value := r.PathValue("id")
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: некорректный id", service.ErrValidation)
	}

	return id, nil
}

func parseTime(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, fmt.Errorf("%w: поле expires_at должно быть в формате RFC3339", service.ErrValidation)
	}

	return &parsed, nil
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := err.Error()

	switch {
	case errors.Is(err, service.ErrUnauthorized):
		status = http.StatusUnauthorized
		message = "требуется авторизация"
	case errors.Is(err, service.ErrForbidden):
		status = http.StatusForbidden
		message = "доступ запрещён"
	case errors.Is(err, service.ErrNotFound):
		status = http.StatusNotFound
		if strings.Contains(err.Error(), ":") {
			message = strings.TrimSpace(strings.SplitN(err.Error(), ":", 2)[1])
		} else {
			message = "объект не найден"
		}
	case errors.Is(err, service.ErrValidation):
		status = http.StatusBadRequest
		if strings.Contains(err.Error(), ":") {
			message = strings.TrimSpace(strings.SplitN(err.Error(), ":", 2)[1])
		}
	}

	writeJSON(w, status, map[string]string{"error": message})
}
