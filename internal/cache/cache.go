package cache

import (
	"net/http"
	"time"
)

type Cache interface {
	GetHashKey(r *http.Request) string
	GetCachedResponse(key string) ([]byte, error)
	SetCachedResponse(key string, value []byte, expiration time.Duration) error
}
