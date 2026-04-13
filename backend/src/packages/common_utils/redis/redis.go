package redis

import (
	"github.com/redis/go-redis/v9"
	"github.com/taskflow/backend/src/utils"
)

func NewRedisClient(cfg *utils.Config) (*redis.Client, error) {
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, err
	}
	return redis.NewClient(opts), nil
}
