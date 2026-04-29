// Package users provides in-memory storage for the user resource.
package users

import (
	"strconv"
	"sync"
	"sync/atomic"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Store struct {
	mu     sync.RWMutex
	users  map[string]User
	nextID atomic.Uint64
}

func NewStore() *Store {
	return &Store{users: make(map[string]User)}
}

func (s *Store) List() []User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]User, 0, len(s.users))
	for _, u := range s.users {
		out = append(out, u)
	}
	return out
}

func (s *Store) Get(id string) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	return u, ok
}

func (s *Store) Create(name string) User {
	id := strconv.FormatUint(s.nextID.Add(1), 10)
	u := User{ID: id, Name: name}

	s.mu.Lock()
	s.users[id] = u
	s.mu.Unlock()

	return u
}

func (s *Store) Update(id, name string) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return User{}, false
	}
	u := User{ID: id, Name: name}
	s.users[id] = u
	return u, true
}

func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return false
	}
	delete(s.users, id)
	return true
}
