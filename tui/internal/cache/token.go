package cache

import (
	"os"
	"time"

	"github.com/user/tcgplayer-tui/internal/config"
)

const tokenCacheFile = "auth.json"

type TokenCache struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
}

func SaveToken(token, tokenType string, expiresIn int) error {
	cache := TokenCache{
		AccessToken: token,
		TokenType:   tokenType,
		ExpiresAt:   time.Now().Add(time.Duration(expiresIn) * time.Second),
	}
	return config.SaveCacheJSON(tokenCacheFile, cache)
}

func LoadToken() (*TokenCache, error) {
	var cache TokenCache
	if err := config.LoadCacheJSON(tokenCacheFile, &cache); err != nil {
		return nil, err
	}
	return &cache, nil
}

func IsTokenValid() bool {
	cache, err := LoadToken()
	if err != nil {
		return false
	}

	// Use a 5 minute buffer to avoid using a token that will expire during a request.
	return time.Now().Add(5 * time.Minute).Before(cache.ExpiresAt)
}

func ClearToken() error {
	path, err := config.GetCachePath(tokenCacheFile)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func HasCachedToken() bool {
	return config.CacheFileExists(tokenCacheFile)
}
