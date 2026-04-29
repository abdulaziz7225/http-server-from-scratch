package users

import (
	"sync"
	"testing"
)

func TestStore_CreateAndGet(t *testing.T) {
	s := NewStore()
	created := s.Create("alice")
	if created.ID == "" || created.Name != "alice" {
		t.Fatalf("unexpected user: %+v", created)
	}

	got, ok := s.Get(created.ID)
	if !ok {
		t.Fatalf("user %s not found after create", created.ID)
	}
	if got != created {
		t.Errorf("got %+v, want %+v", got, created)
	}
}

func TestStore_List(t *testing.T) {
	s := NewStore()
	s.Create("alice")
	s.Create("bob")
	if got := len(s.List()); got != 2 {
		t.Errorf("got %d users, want 2", got)
	}
}

func TestStore_Update(t *testing.T) {
	s := NewStore()
	created := s.Create("alice")

	updated, ok := s.Update(created.ID, "alicia")
	if !ok {
		t.Fatal("update of existing user returned ok=false")
	}
	if updated.Name != "alicia" {
		t.Errorf("got name %q, want %q", updated.Name, "alicia")
	}

	if _, ok := s.Update("does-not-exist", "x"); ok {
		t.Error("update of missing user returned ok=true")
	}
}

func TestStore_Delete(t *testing.T) {
	s := NewStore()
	created := s.Create("alice")

	if !s.Delete(created.ID) {
		t.Fatal("delete of existing user returned false")
	}
	if _, ok := s.Get(created.ID); ok {
		t.Error("user still present after delete")
	}
	if s.Delete(created.ID) {
		t.Error("delete of missing user returned true")
	}
}

func TestStore_ConcurrentCreate(t *testing.T) {
	s := NewStore()

	const n = 100
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			s.Create("x")
		}()
	}
	wg.Wait()

	if got := len(s.List()); got != n {
		t.Errorf("got %d users after %d concurrent creates, want %d", got, n, n)
	}
}
