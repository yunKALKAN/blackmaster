package memory

import (
	"context"
	"sort"
	"sync"

	"github.com/mucize/mios/internal/platform/storage"
)

type Store struct {
	mu   sync.RWMutex
	data map[string][]byte
}

func New() *Store {
	return &Store{
		data: make(map[string][]byte),
	}
}

func (s *Store) Name() string {
	return "memory"
}

func (s *Store) Open(ctx context.Context) error {
	return nil
}

func (s *Store) Close(ctx context.Context) error {
	return nil
}

func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {

	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.data[key]

	if !ok {
		return nil, storage.ErrKeyNotFound
	}

	out := make([]byte, len(v))
	copy(out, v)

	return out, nil
}

func (s *Store) Put(ctx context.Context, key string, value []byte) error {

	s.mu.Lock()
	defer s.mu.Unlock()

	v := make([]byte, len(value))
	copy(v, value)

	s.data[key] = v

	return nil
}

func (s *Store) Delete(ctx context.Context, key string) error {

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data, key)

	return nil
}

func (s *Store) Exists(ctx context.Context, key string) (bool, error) {

	s.mu.RLock()
	defer s.mu.RUnlock()

	_, ok := s.data[key]

	return ok, nil
}

func (s *Store) Keys(ctx context.Context) ([]string, error) {

	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, len(s.data))

	for k := range s.data {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	return keys, nil
}

var _ storage.Store = (*Store)(nil)
