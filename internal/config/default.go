package config

import "time"

// default const
const (
	DefaultServiceTimeOut       time.Duration = 10 * time.Second
	DefaultConnMaxLifeTime      time.Duration = 1 * time.Hour
	DefaultConnMaxIdleTime      time.Duration = 15 * time.Minute
	DefaultAccessTokenDuration  time.Duration = 1 * time.Hour
	DefaultRefreshTokenDuration time.Duration = 24 * time.Hour * 7 // 7 days
	DefaultDBPingInterval       time.Duration = 1 * time.Second
	DefaultDBRetryAttempts      int           = 3

	DefaultWorkerNamespace     string = "default-worker"
	DefaultWorkerConcurrency   int    = 10
	DefaultWorkerRetryAttempts int    = 3

	DefaultRedisExpiredDuration time.Duration = 24 * time.Hour

	DefaultCacheDuration time.Duration = 10 * time.Minute

	// Status
	InternalServerError string = "Internal Server Error"
	BadRequest          string = "Bad Request"

	// RabbitMq Queue Names
	QueueUserCreated string = "user.created"
)
