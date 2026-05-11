package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"

	"linedog/backend/internal/models"
	"linedog/backend/internal/realtime"
	"linedog/backend/internal/store"
)

type Server struct {
	Store *store.Store
	Hub   *realtime.Hub

	upgrader websocket.Upgrader
}

func NewServer(s *store.Store, h *realtime.Hub) *Server {
	return &Server{
		Store: s,
		Hub:   h,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("POST /api/users", s.createUser)
	mux.HandleFunc("GET /api/users/{id}", s.getUser)
	mux.HandleFunc("POST /api/pairs/create", s.createPair)
	mux.HandleFunc("POST /api/pairs/join", s.joinPair)
	mux.HandleFunc("POST /api/status", s.setStatus)
	mux.HandleFunc("GET /api/partner/status", s.partnerStatus)
	mux.HandleFunc("GET /ws", s.wsHandler)
	return withCORS(mux)
}

func withCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type createUserReq struct {
	Nickname  string           `json:"nickname"`
	Character models.Character `json:"character"`
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var req createUserReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	req.Nickname = strings.TrimSpace(req.Nickname)
	if req.Nickname == "" {
		req.Nickname = "anon"
	}
	if !models.ValidCharacter(req.Character) {
		writeErr(w, http.StatusBadRequest, "invalid character")
		return
	}
	u := s.Store.CreateUser(req.Nickname, req.Character)
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) getUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	u, err := s.Store.GetUser(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

type createPairReq struct {
	UserID string `json:"user_id"`
}

func (s *Server) createPair(w http.ResponseWriter, r *http.Request) {
	var req createPairReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	p, err := s.Store.CreatePair(req.UserID)
	if err != nil {
		writeErr(w, statusFor(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

type joinPairReq struct {
	UserID string `json:"user_id"`
	Code   string `json:"code"`
}

func (s *Server) joinPair(w http.ResponseWriter, r *http.Request) {
	var req joinPairReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	p, err := s.Store.JoinPair(req.Code, req.UserID)
	if err != nil {
		writeErr(w, statusFor(err), err.Error())
		return
	}
	// Notify both members that the pair is complete by pushing the current
	// partner status to each side. This makes the dashboard react as soon as
	// the second user joins.
	s.broadcastStatus(p.UserAID)
	s.broadcastStatus(p.UserBID)
	writeJSON(w, http.StatusOK, p)
}

type setStatusReq struct {
	UserID string           `json:"user_id"`
	Status models.PetStatus `json:"status"`
}

func (s *Server) setStatus(w http.ResponseWriter, r *http.Request) {
	var req setStatusReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if !models.ValidStatus(req.Status) {
		writeErr(w, http.StatusBadRequest, "invalid status")
		return
	}
	if err := s.Store.SetStatus(req.UserID, req.Status); err != nil {
		writeErr(w, statusFor(err), err.Error())
		return
	}
	s.broadcastStatus(req.UserID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// broadcastStatus pushes the given user's current status to their partner.
func (s *Server) broadcastStatus(userID string) {
	if userID == "" {
		return
	}
	partnerID, ok := s.Store.PartnerID(userID)
	if !ok {
		return
	}
	u, err := s.Store.GetUser(userID)
	if err != nil {
		return
	}
	status, ok := s.Store.GetStatus(userID)
	if !ok {
		status = models.StatusSleeping
	}
	msg := models.PartnerStatusUpdatedMessage{
		Type:             "partner_status_updated",
		PartnerCharacter: u.Character,
		PartnerStatus:    status,
	}
	s.Hub.SendJSON(partnerID, msg)
}

func (s *Server) partnerStatus(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeErr(w, http.StatusBadRequest, "missing user_id")
		return
	}
	partnerID, ok := s.Store.PartnerID(userID)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"paired": false})
		return
	}
	u, err := s.Store.GetUser(partnerID)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"paired": false})
		return
	}
	status, ok := s.Store.GetStatus(partnerID)
	if !ok {
		status = models.StatusSleeping
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"paired":            true,
		"partner_character": u.Character,
		"partner_status":    status,
	})
}

func (s *Server) wsHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeErr(w, http.StatusBadRequest, "missing user_id")
		return
	}
	if _, err := s.Store.GetUser(userID); err != nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade failed: %v", err)
		return
	}
	s.Hub.Register(userID, conn)
	log.Printf("ws connected user=%s", userID)
	// Push current partner status on connect so the client can hydrate.
	if partnerID, ok := s.Store.PartnerID(userID); ok {
		s.broadcastStatus(partnerID)
	}
	go s.readLoop(userID, conn)
}

func (s *Server) readLoop(userID string, conn *websocket.Conn) {
	defer func() {
		s.Hub.Unregister(userID, conn)
		_ = conn.Close()
		log.Printf("ws disconnected user=%s", userID)
	}()
	for {
		// We don't expect client messages, but read to detect disconnect.
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, store.ErrUserNotFound), errors.Is(err, store.ErrPairNotFound):
		return http.StatusNotFound
	case errors.Is(err, store.ErrPairFull), errors.Is(err, store.ErrSelfJoin), errors.Is(err, store.ErrAlreadyPaired):
		return http.StatusConflict
	case errors.Is(err, store.ErrInvalidPayload):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
