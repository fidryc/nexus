package cachetests

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/fidryc/nexus/auth-service/internal/cache"
	"github.com/fidryc/nexus/auth-service/internal/config"
	"github.com/fidryc/nexus/auth-service/internal/logger"
)

type ICacheClient interface {
	Close()
	Set(key string, value interface{}, ttlSeconds int) error
	Get(key string) (string, error)
	Delete(key string) error
}

type TestCacheClient struct {
	CacheClient ICacheClient
}

func NewTestCacheClient(cacheClient ICacheClient) *TestCacheClient {
	return &TestCacheClient{cacheClient}
}

var testCacheClient *TestCacheClient

func TestMain(m *testing.M) {
	conf := config.MustLoadWithPath("../../configs/local.yaml")

	logger := logger.MustLoad(conf.Env)

	logger.Debug(conf.GetRedisUrl())

	redisClient := cache.NewRedisClient(
		logger,
		conf.RedisConfig.Host,
		conf.RedisConfig.Port,
		conf.RedisConfig.Password,
		conf.RedisConfig.TimeoutSeconds,
	)
	testCacheClient = NewTestCacheClient(redisClient)
	code := m.Run()
	testCacheClient.CacheClient.Close()
	os.Exit(code)
}

func TestDelete(t *testing.T) {
	values := [][]string{
		{"test", "test"},
		{"test2", "test2"},
	}

	for _, pair := range values {
		key, expectedValue := pair[0], pair[1]

		err := testCacheClient.CacheClient.Set(key, expectedValue, 10)
		if err != nil {
			t.Fatalf("failed to set key %q: %v", key, err)
		}

		actualValue, err := testCacheClient.CacheClient.Get(key)
		if err != nil {
			t.Fatalf("failed to get key %q: %v", key, err)
		}

		if actualValue != expectedValue {
			t.Fatalf("expected value %q, got %q", expectedValue, actualValue)
		}

		err = testCacheClient.CacheClient.Delete(key)
		if err != nil {
			t.Fatalf("failed to delete key %q: %v", key, err)
		}

		_, err = testCacheClient.CacheClient.Get(key)
		if !errors.Is(err, cache.ErrKeyNotFound) {
			t.Fatalf("expected ErrKeyNotFound after delete, got %v", err)
		}
	}
}

func TestTTL(t *testing.T) {
	type TestData struct {
		key   string
		value string
		ttl   int
	}
	values := []TestData{
		TestData{"test", "test", 1},
		TestData{"test2", "test2", 1},
	}

	for _, value := range values {
		key, val, ttl := value.key, value.value, value.ttl

		testCacheClient.CacheClient.Set(key, val, ttl)
		time.Sleep(time.Duration(ttl) * time.Second)
		val, err := testCacheClient.CacheClient.Get(key)
		if err != nil {
			if errors.Is(err, cache.ErrKeyNotFound) {
				continue
			}
			t.Errorf("Failed get: %v", err)
		}
	}
}
