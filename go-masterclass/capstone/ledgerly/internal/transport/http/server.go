package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"example.com/ledgerly/internal/auth"
	"example.com/ledgerly/internal/domain"
	"example.com/ledgerly/internal/platform/cryptobox"
	"example.com/ledgerly/internal/repository/postgres"
	"example.com/ledgerly/internal/service"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
)

type Server struct {
	store             *postgres.Store
	transfers         *service.Transfers
	tokens            *auth.Manager
	box               *cryptobox.Box
	broker            *nats.Conn
	mux               *http.ServeMux
	logger            *slog.Logger
	rateMu            sync.Mutex
	rate              map[string]rateEntry
	requests          *prometheus.CounterVec
	allowedOrigins    map[string]bool
	hashSlots         chan struct{}
	dummyPasswordHash string
}
type rateEntry struct {
	start time.Time
	count int
}
type principalKey struct{}
type registerRequest struct {
	Organization string `json:"organization"`
	Email        string `json:"email"`
	Password     string `json:"password"`
}
type credentialRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}
type accountRequest struct {
	Currency            string `json:"currency"`
	OpeningBalanceMinor int64  `json:"opening_balance_minor"`
}
type transferRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	Currency      string `json:"currency"`
	AmountMinor   int64  `json:"amount_minor"`
}
type webhookRequest struct {
	URL    string `json:"url"`
	Secret string `json:"secret"`
}
type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}

func New(store *postgres.Store, transfers *service.Transfers, tokens *auth.Manager, box *cryptobox.Box, broker *nats.Conn, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	dummyHash, _ := auth.HashPassword("dummy-password-hash-work-factor")
	s := &Server{store: store, transfers: transfers, tokens: tokens, box: box, broker: broker, logger: logger, mux: http.NewServeMux(), rate: make(map[string]rateEntry), requests: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "ledgerly_http_requests_total", Help: "Completed API requests."}, []string{"method", "route", "code"}), allowedOrigins: make(map[string]bool), hashSlots: make(chan struct{}, 2), dummyPasswordHash: dummyHash}
	for _, origin := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		if value := strings.TrimSpace(origin); value != "" {
			s.allowedOrigins[value] = true
		}
	}
	registry := prometheus.NewRegistry()
	registry.MustRegister(s.requests)
	s.mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	s.mux.HandleFunc("GET /ready", s.ready)
	s.mux.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	s.mux.HandleFunc("POST /v1/auth/register", s.register)
	s.mux.HandleFunc("POST /v1/auth/login", s.login)
	s.mux.HandleFunc("POST /v1/auth/refresh", s.refresh)
	s.mux.Handle("POST /v1/accounts", s.authenticated(s.requireRole(http.HandlerFunc(s.createAccount), auth.RoleAdmin, auth.RoleOperator)))
	s.mux.Handle("GET /v1/accounts/{id}", s.authenticated(http.HandlerFunc(s.getAccount)))
	s.mux.Handle("GET /v1/accounts/{id}/balance", s.authenticated(http.HandlerFunc(s.balance)))
	s.mux.Handle("POST /v1/transfers", s.authenticated(s.requireRole(http.HandlerFunc(s.transfer), auth.RoleAdmin, auth.RoleOperator, auth.RoleCustomer)))
	s.mux.Handle("GET /v1/transfers/{id}", s.authenticated(http.HandlerFunc(s.getTransfer)))
	s.mux.Handle("GET /v1/accounts/{id}/transactions", s.authenticated(http.HandlerFunc(s.transactions)))
	s.mux.Handle("POST /v1/webhooks", s.authenticated(s.requireRole(http.HandlerFunc(s.createWebhook), auth.RoleAdmin, auth.RoleOperator)))
	s.mux.Handle("GET /v1/audit-logs", s.authenticated(s.requireRole(http.HandlerFunc(s.auditLogs), auth.RoleAdmin, auth.RoleAuditor)))
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !s.cors(w, r) {
		return
	}
	start := time.Now()
	requestID := r.Header.Get("X-Request-ID")
	if requestID == "" || len(requestID) > 100 {
		requestID = uuid.NewString()
	}
	w.Header().Set("X-Request-ID", requestID)
	r = r.WithContext(context.WithValue(r.Context(), requestIDKey{}, requestID))
	ctx, span := otel.Tracer("ledgerly/http").Start(r.Context(), r.Method+" "+r.URL.Path)
	defer span.End()
	r = r.WithContext(ctx)
	if !s.allow(r.RemoteAddr) {
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
		return
	}
	wrapped := &statusWriter{ResponseWriter: w, status: http.StatusOK}
	s.mux.ServeHTTP(wrapped, r)
	route := r.Pattern
	if route == "" {
		route = "unmatched"
	}
	s.requests.WithLabelValues(r.Method, route, fmt.Sprint(wrapped.status)).Inc()
	s.logger.InfoContext(r.Context(), "request complete", "request_id", requestID, "method", r.Method, "route", route, "status", wrapped.status, "duration_ms", time.Since(start).Milliseconds())
}
func (s *Server) cors(w http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin != "" && s.allowedOrigins[origin] {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key")
		w.Header().Add("Vary", "Origin")
	}
	if r.Method == http.MethodOptions {
		if origin != "" && !s.allowedOrigins[origin] {
			http.Error(w, "origin denied", http.StatusForbidden)
			return false
		}
		w.WriteHeader(http.StatusNoContent)
		return false
	}
	return true
}

type requestIDKey struct{}
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (s *Server) allow(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	now := time.Now()
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	entry := s.rate[host]
	if _, exists := s.rate[host]; !exists && len(s.rate) >= 10000 {
		return false
	}
	if now.Sub(entry.start) > time.Minute {
		entry = rateEntry{start: now}
	}
	entry.count++
	s.rate[host] = entry
	return entry.count <= 120
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil || s.broker == nil || !s.broker.IsConnected() {
		http.Error(w, "not ready", 503)
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "request too large", 413)
		} else {
			http.Error(w, "invalid request", 400)
		}
		return false
	}
	var extra any
	if err := d.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "invalid request", 400)
		return false
	}
	return true
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var input registerRequest
	if !decode(w, r, &input) {
		return
	}
	select {
	case s.hashSlots <- struct{}{}:
	case <-r.Context().Done():
		http.Error(w, "request canceled", 408)
		return
	}
	hash, err := auth.HashPassword(input.Password)
	<-s.hashSlots
	if err != nil {
		http.Error(w, "registration not accepted", 400)
		return
	}
	principal, err := s.store.Register(r.Context(), uuid.NewString(), uuid.NewString(), input.Organization, input.Email, hash)
	if err != nil {
		http.Error(w, "registration not accepted", 409)
		return
	}
	writeJSON(w, 201, map[string]string{"user_id": principal.UserID, "organization_id": principal.OrganizationID, "role": string(principal.Role)})
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input credentialRequest
	if !decode(w, r, &input) {
		return
	}
	record, err := s.store.LoginRecord(r.Context(), input.Email)
	passwordHash := record.PasswordHash
	if err != nil {
		passwordHash = s.dummyPasswordHash
	}
	select {
	case s.hashSlots <- struct{}{}:
	case <-r.Context().Done():
		http.Error(w, "request canceled", 408)
		return
	}
	validPassword := auth.VerifyPassword(input.Password, passwordHash)
	<-s.hashSlots
	if err != nil || !validPassword {
		http.Error(w, "invalid credentials", 401)
		return
	}
	s.issuePair(w, r, record.Principal)
}
func (s *Server) issuePair(w http.ResponseWriter, r *http.Request, principal auth.Principal) {
	access, _, err := s.tokens.Issue(principal)
	if err != nil {
		http.Error(w, "authentication unavailable", 500)
		return
	}
	refresh, digest, err := auth.NewRefreshToken()
	if err != nil {
		http.Error(w, "authentication unavailable", 500)
		return
	}
	if err = s.store.SaveRefresh(r.Context(), digest[:], principal, time.Now().Add(30*24*time.Hour)); err != nil {
		http.Error(w, "authentication unavailable", 500)
		return
	}
	writeJSON(w, 200, tokenResponse{access, refresh, "Bearer"})
}
func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	var input refreshRequest
	if !decode(w, r, &input) {
		return
	}
	digest := sha256.Sum256([]byte(input.RefreshToken))
	next, nextDigest, err := auth.NewRefreshToken()
	if err != nil {
		http.Error(w, "authentication unavailable", 500)
		return
	}
	principal, err := s.store.RotateRefresh(r.Context(), digest[:], nextDigest[:], time.Now().Add(30*24*time.Hour))
	if err != nil {
		http.Error(w, "invalid credentials", 401)
		return
	}
	access, _, err := s.tokens.Issue(principal)
	if err != nil {
		http.Error(w, "authentication unavailable", 500)
		return
	}
	writeJSON(w, 200, tokenResponse{access, next, "Bearer"})
}
func (s *Server) authenticated(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			http.Error(w, "unauthorized", 401)
			return
		}
		principal, err := s.tokens.Verify(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			http.Error(w, "unauthorized", 401)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), principalKey{}, principal)))
	})
}
func principalFrom(r *http.Request) auth.Principal {
	return r.Context().Value(principalKey{}).(auth.Principal)
}
func (s *Server) requireRole(next http.Handler, roles ...auth.Role) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := principalFrom(r)
		for _, role := range roles {
			if p.Role == role {
				next.ServeHTTP(w, r)
				return
			}
		}
		http.Error(w, "forbidden", 403)
	})
}
func (s *Server) createAccount(w http.ResponseWriter, r *http.Request) {
	var input accountRequest
	if !decode(w, r, &input) {
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if len(key) < 8 || len(key) > 200 {
		http.Error(w, "Idempotency-Key required", http.StatusBadRequest)
		return
	}
	requestID, _ := r.Context().Value(requestIDKey{}).(string)
	account, replayed, err := s.store.CreateAccount(r.Context(), principalFrom(r), strings.ToUpper(input.Currency), input.OpeningBalanceMinor, key, requestID)
	if err != nil {
		if errors.Is(err, postgres.ErrConflict) {
			http.Error(w, "idempotency conflict", http.StatusConflict)
		} else {
			http.Error(w, "account request failed", 400)
		}
		return
	}
	if replayed {
		w.Header().Set("Idempotency-Replayed", "true")
		writeJSON(w, 200, account)
		return
	}
	writeJSON(w, 201, account)
}
func (s *Server) getAccount(w http.ResponseWriter, r *http.Request) {
	account, err := s.store.GetAccount(r.Context(), principalFrom(r), r.PathValue("id"))
	if err != nil {
		http.Error(w, "account not found", 404)
		return
	}
	writeJSON(w, 200, account)
}
func (s *Server) balance(w http.ResponseWriter, r *http.Request) {
	account, err := s.store.GetAccount(r.Context(), principalFrom(r), r.PathValue("id"))
	if err != nil {
		http.Error(w, "account not found", 404)
		return
	}
	writeJSON(w, 200, map[string]any{"account_id": account.ID, "currency": account.Currency, "available_minor": account.AvailableMinor})
}
func (s *Server) transfer(w http.ResponseWriter, r *http.Request) {
	var input transferRequest
	if !decode(w, r, &input) {
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if len(key) < 8 || len(key) > 200 {
		http.Error(w, "Idempotency-Key required", 400)
		return
	}
	requestID, _ := r.Context().Value(requestIDKey{}).(string)
	currency := strings.ToUpper(input.Currency)
	money, moneyErr := domain.NewMoney(currency, input.AmountMinor)
	if moneyErr != nil {
		http.Error(w, "transfer rejected", http.StatusBadRequest)
		return
	}
	transfer, replayed, err := s.transfers.Execute(r.Context(), service.TransferCommand{Principal: principalFrom(r), FromAccountID: input.FromAccountID, ToAccountID: input.ToAccountID, Money: money, Key: key, RequestID: requestID, Fingerprint: postgres.RequestFingerprint(input.FromAccountID, input.ToAccountID, currency, input.AmountMinor)})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrOverdraft):
			http.Error(w, "insufficient funds", 409)
		case errors.Is(err, service.ErrConflict):
			http.Error(w, "idempotency conflict", 409)
		case errors.Is(err, service.ErrDenied):
			http.Error(w, "forbidden", 403)
		case errors.Is(err, service.ErrNotFound):
			http.Error(w, "account not found", 404)
		default:
			http.Error(w, "transfer rejected", 400)
		}
		return
	}
	if replayed {
		w.Header().Set("Idempotency-Replayed", "true")
		writeJSON(w, 200, transfer)
		return
	}
	writeJSON(w, 201, transfer)
}
func (s *Server) getTransfer(w http.ResponseWriter, r *http.Request) {
	t, err := s.store.GetTransfer(r.Context(), principalFrom(r), r.PathValue("id"))
	if err != nil {
		http.Error(w, "transfer not found", 404)
		return
	}
	writeJSON(w, 200, t)
}
func (s *Server) transactions(w http.ResponseWriter, r *http.Request) {
	var cursor *postgres.Cursor
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(raw)
		if err != nil {
			http.Error(w, "invalid cursor", 400)
			return
		}
		var c postgres.Cursor
		if err := json.Unmarshal(decoded, &c); err != nil {
			http.Error(w, "invalid cursor", 400)
			return
		}
		cursor = &c
	}
	items, next, err := s.store.Transactions(r.Context(), principalFrom(r), r.PathValue("id"), cursor, 50)
	if err != nil {
		http.Error(w, "history unavailable", 500)
		return
	}
	var nextRaw string
	if next != nil {
		data, _ := json.Marshal(next)
		nextRaw = base64.RawURLEncoding.EncodeToString(data)
	}
	writeJSON(w, 200, map[string]any{"items": items, "next_cursor": nextRaw})
}
func (s *Server) createWebhook(w http.ResponseWriter, r *http.Request) {
	var input webhookRequest
	if !decode(w, r, &input) {
		return
	}
	endpoint, err := url.Parse(input.URL)
	if err != nil || endpoint.Scheme != "https" || endpoint.Host == "" || len(input.Secret) < 32 {
		http.Error(w, "invalid webhook", 400)
		return
	}
	if strings.EqualFold(endpoint.Hostname(), "localhost") || net.ParseIP(endpoint.Hostname()) != nil && net.ParseIP(endpoint.Hostname()).IsPrivate() {
		http.Error(w, "invalid webhook", 400)
		return
	}
	encrypted, err := s.box.Seal([]byte(input.Secret))
	if err != nil {
		http.Error(w, "webhook unavailable", 500)
		return
	}
	id := uuid.NewString()
	p := principalFrom(r)
	if err := s.store.CreateWebhook(r.Context(), p, id, input.URL, encrypted); err != nil {
		http.Error(w, "webhook unavailable", 500)
		return
	}
	writeJSON(w, 201, map[string]string{"id": id, "status": "active"})
}
func (s *Server) auditLogs(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.AuditLogs(r.Context(), principalFrom(r).OrganizationID, 100)
	if err != nil {
		http.Error(w, "audit logs unavailable", 500)
		return
	}
	writeJSON(w, 200, items)
}
func requestHash(data []byte) [32]byte { return sha256.Sum256(data) }

var _ = requestHash
