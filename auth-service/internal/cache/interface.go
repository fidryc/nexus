package cache

type ICacheClient interface {
	Close()
	Set(key string, value interface{}, ttlSeconds int) error
	Get(key string) (string, error)
	Delete(key string) error
}
