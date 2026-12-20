package runmonitor

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

var ErrDenied = errors.New("monitor: denied")
var ErrExpired = errors.New("monitor: expired")

type sessions struct {
	mu               sync.Mutex
	code, token      string
	codeUntil, until time.Time
	attempts         int
	issued           bool
}

func secret() (string, error) {
	var data [32]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(data[:]), nil
}
func same(a, b string) bool {
	return len(a) == 64 && len(b) == 64 && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
func (s *sessions) issue(now time.Time) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.issued {
		return "", ErrDenied
	}
	value, err := secret()
	if err != nil {
		return "", err
	}
	s.issued = true
	s.code = value
	s.codeUntil = now.Add(2 * time.Minute)
	return value, nil
}
func (s *sessions) pair(code string, now time.Time) (string, time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.code == "" || s.attempts >= 3 {
		return "", time.Time{}, ErrDenied
	}
	if !now.Before(s.codeUntil) {
		s.code = ""
		return "", time.Time{}, ErrExpired
	}
	if !same(s.code, code) {
		s.attempts++
		if s.attempts >= 3 {
			s.code = ""
		}
		return "", time.Time{}, ErrDenied
	}
	value, err := secret()
	if err != nil {
		return "", time.Time{}, err
	}
	s.code = ""
	s.token = value
	s.until = now.Add(5 * time.Minute)
	return value, s.until, nil
}
func (s *sessions) valid(token string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token == "" || !same(s.token, token) {
		return ErrDenied
	}
	if !now.Before(s.until) {
		s.token = ""
		return ErrExpired
	}
	return nil
}
func (s *sessions) revoke() { s.mu.Lock(); defer s.mu.Unlock(); s.token = ""; s.code = "" }
