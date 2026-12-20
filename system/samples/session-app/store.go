package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const maxSessions = 1000

// store is the app's own session database: a small JSON file under the private
// storage directory ItsyKit supplies. Concurrent invocations coordinate
// with an exclusive file lock on .sessions.lock.
//
// NOTE: the "login" action is a demonstration only. It performs no credential
// check and must never be treated as real authentication.
type store struct {
	path   string
	tokens map[string]int64 // token -> unix expiry
}

func withStore(dir string, fn func(*store) error) error {
	if dir != "" {
		lockFile, err := os.OpenFile(filepath.Join(dir, ".sessions.lock"), os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			return err
		}
		defer lockFile.Close()
		if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX); err != nil {
			return err
		}
		defer syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
	}
	s, err := openStore(dir)
	if err != nil {
		return err
	}
	return fn(s)
}

func openStore(dir string) (*store, error) {
	s := &store{tokens: map[string]int64{}}
	if dir == "" {
		return s, nil
	}
	s.path = filepath.Join(dir, "sessions.json")
	data, err := os.ReadFile(s.path)
	if err == nil {
		if err := json.Unmarshal(data, &s.tokens); err != nil {
			return nil, fmt.Errorf("session store is unreadable")
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("session store is unreadable")
	}
	s.expire()
	return s, nil
}

func (s *store) expire() {
	now := time.Now().Unix()
	for token, expiry := range s.tokens {
		if expiry <= now {
			delete(s.tokens, token)
		}
	}
}

func (s *store) save() error {
	if s.path == "" {
		return nil
	}
	data, err := json.Marshal(s.tokens)
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	f, err := os.CreateTemp(dir, ".sessions-")
	if err != nil {
		return err
	}
	temp := f.Name()
	defer os.Remove(temp)
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(temp, s.path); err != nil {
		return err
	}
	directory, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}

func (s *store) create(ttl int) (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw[:])
	s.expire()
	if len(s.tokens) >= maxSessions {
		return "", fmt.Errorf("session store is full")
	}
	s.tokens[token] = time.Now().Add(time.Duration(ttl) * time.Second).Unix()
	if err := s.save(); err != nil {
		delete(s.tokens, token)
		return "", err
	}
	return token, nil
}

func (s *store) valid(token string) bool {
	if token == "" {
		return false
	}
	s.expire()
	_, ok := s.tokens[token]
	return ok
}

func (s *store) drop(token string) error {
	if token == "" {
		return nil
	}
	previous, ok := s.tokens[token]
	if !ok {
		return nil
	}
	delete(s.tokens, token)
	if err := s.save(); err != nil {
		s.tokens[token] = previous
		return err
	}
	return nil
}
