package database

import (
	"context"

	"github.com/bagasss3/Shortify/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

func NewRedisConn(url string) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     url,
		Password: config.RedisPassword(),
		DB:       config.RedisDB(),
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		logrus.WithField("Addr", config.RedisHost()).Fatal("Failed to connect:", err)
	}

	logrus.Info("Success connect to redis")

	return rdb
}
