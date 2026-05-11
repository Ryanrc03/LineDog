package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sync"

	"linedog/backend/internal/models"
)

var (
	ErrUserNotFound   = errors.New("user not found")
	ErrPairNotFound   = errors.New("pair not found")
	ErrPairFull       = errors.New("pair already has two members")
	ErrSelfJoin       = errors.New("cannot join your own pair")
	ErrAlreadyPaired  = errors.New("user already paired")
	ErrInvalidPayload = errors.New("invalid payload")
)

type Store struct {
	mu       sync.RWMutex
	users    map[string]models.User
	pairs    map[string]*models.Pair // by code
	pairByID map[string]string       // user_id -> pair code
	status   map[string]models.PetStatus
}

func New() *Store {
	return &Store{
		users:    make(map[string]models.User),
		pairs:    make(map[string]*models.Pair),
		pairByID: make(map[string]string),
		status:   make(map[string]models.PetStatus),
	}
}

func randomID(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func randomCode() string {
	// 6-character uppercase hex code
	return strings.ToUpper(randomID(3))
}

func (s *Store) CreateUser(nickname string, character models.Character) models.User {
	u := models.User{
		ID:        randomID(8),
		Nickname:  nickname,
		Character: character,
	}
	s.mu.Lock()
	s.users[u.ID] = u
	s.status[u.ID] = models.StatusSleeping
	s.mu.Unlock()
	return u
}

func (s *Store) GetUser(id string) (models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return models.User{}, ErrUserNotFound
	}
	return u, nil
}

func (s *Store) CreatePair(userID string) (*models.Pair, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[userID]; !ok {
		return nil, ErrUserNotFound
	}
	if _, ok := s.pairByID[userID]; ok {
		return nil, ErrAlreadyPaired
	}
	var code string
	for i := 0; i < 10; i++ {
		c := randomCode()
		if _, exists := s.pairs[c]; !exists {
			code = c
			break
		}
	}
	if code == "" {
		return nil, errors.New("failed to allocate pair code")
	}
	p := &models.Pair{Code: code, UserAID: userID}
	s.pairs[code] = p
	s.pairByID[userID] = code
	return p, nil
}

func (s *Store) JoinPair(code, userID string) (*models.Pair, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[userID]; !ok {
		return nil, ErrUserNotFound
	}
	p, ok := s.pairs[code]
	if !ok {
		return nil, ErrPairNotFound
	}
	if p.UserAID == userID {
		return nil, ErrSelfJoin
	}
	if p.UserBID != "" {
		return nil, ErrPairFull
	}
	if _, already := s.pairByID[userID]; already {
		return nil, ErrAlreadyPaired
	}
	p.UserBID = userID
	s.pairByID[userID] = code
	return p, nil
}

func (s *Store) PartnerID(userID string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	code, ok := s.pairByID[userID]
	if !ok {
		return "", false
	}
	p := s.pairs[code]
	if p == nil {
		return "", false
	}
	if p.UserAID == userID {
		if p.UserBID == "" {
			return "", false
		}
		return p.UserBID, true
	}
	return p.UserAID, true
}

func (s *Store) SetStatus(userID string, status models.PetStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[userID]; !ok {
		return ErrUserNotFound
	}
	s.status[userID] = status
	return nil
}

func (s *Store) GetStatus(userID string) (models.PetStatus, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.status[userID]
	return st, ok
}
