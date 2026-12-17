package mock

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
)

type S3 struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func NewS3() *S3 {
	m := &S3{}
	m.Reset()
	return m
}

func (m *S3) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objects = map[string][]byte{}
}

func (m *S3) Put(key string, body []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objects[key] = body
}

func (m *S3) Object(key string) ([]byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	body, ok := m.objects[key]
	return body, ok
}

func (m *S3) Keys(prefix string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var keys []string
	for k := range m.objects {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

func (m *S3) CreateUploadURL(_ context.Context, key string, expiresAt time.Time) (string, error) {
	return "https://example.com/" + key + "?Expires=" + expiresAt.Format(time.RFC3339), nil
}

func (m *S3) StatObject(_ context.Context, key string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	body, ok := m.objects[key]
	if !ok {
		return 0, apperr.NotFound("画像が見つかりません")
	}
	return int64(len(body)), nil
}

func (m *S3) GetObject(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	body, ok := m.objects[key]
	if !ok {
		return nil, apperr.NotFound("画像が見つかりません")
	}
	return slices.Clone(body), nil
}

func (m *S3) PutObject(_ context.Context, key string, body []byte, _ string) error {
	m.Put(key, slices.Clone(body))
	return nil
}

func (m *S3) DeleteObject(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.objects, key)
	return nil
}
