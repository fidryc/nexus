package mocks

import (
	"fmt"
	"sync"

	"github.com/fidryc/nexus/auth-service/internal/cache"
)

var _ cache.ICacheClient = (*MockCacheClient)(nil)

type MockCacheClient struct {
	mu sync.RWMutex

	data map[string]string

	SetErr    error
	GetErr    error
	DeleteErr error
}

func NewMockCacheClient() *MockCacheClient {
	return &MockCacheClient{
		data: make(map[string]string),
	}
}

func (m *MockCacheClient) Close() {}

func (m *MockCacheClient) Set(key string, value interface{}, ttlSeconds int) error {
	if m.SetErr != nil {
		return m.SetErr
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.data[key] = fmt.Sprint(value)
	return nil
}

func (m *MockCacheClient) Get(key string) (string, error) {
	if m.GetErr != nil {
		return "", m.GetErr
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	value, ok := m.data[key]
	if !ok {
		return "", cache.ErrKeyNotFound
	}

	return value, nil
}

func (m *MockCacheClient) Delete(key string) error {
	if m.DeleteErr != nil {
		return m.DeleteErr
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.data[key]; !ok {
		return cache.ErrKeyNotFound
	}

	delete(m.data, key)
	return nil
}
