package config

import (
	"fmt"
	"time"

	"github.com/bagasss3/Shortify/internal/helper"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func InitConfig() {
	viper.AddConfigPath(".")
	viper.AddConfigPath("./..")
	viper.SetConfigName("config")

	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		log.Warningf("%v", err)
	}
	log.Info("Using config file: ", viper.ConfigFileUsed())
}

func Port() string {
	if !viper.IsSet("port") {
		return "8080"
	}
	return viper.GetString("port")
}

func GrpcPort() string {
	if !viper.IsSet("grpc.port") {
		return "9090"
	}
	return viper.GetString("grpc.port")
}

func DBHost() string {
	return viper.GetString("database.host")
}

func DBDatabase() string {
	return viper.GetString("database.database")
}

func DBUser() string {
	return viper.GetString("database.username")
}

func DBPassword() string {
	return viper.GetString("database.password")
}

func DBDSN() string {
	return fmt.Sprintf("postgresql://%s:%s@%s/%s", DBUser(), DBPassword(), DBHost(), DBDatabase())
}

func MaxIdleConns() int {
	if !viper.IsSet("database.maxIdleConns") {
		return 3
	}
	return viper.GetInt("database.maxIdleConns")
}

func MaxOpenConns() int {
	if !viper.IsSet("database.maxOpenConns") {
		return 15
	}
	return viper.GetInt("database.maxOpenConns")
}

func ConnMaxLifeTime() time.Duration {
	time := viper.GetString("database.connMaxLifeTime")
	return helper.ParseTimeDuration(time, DefaultConnMaxLifeTime)
}

func ConnMaxIdleTime() time.Duration {
	time := viper.GetString("database.connMaxIdleTime")
	return helper.ParseTimeDuration(time, DefaultConnMaxIdleTime)
}

func DBPingInterval() time.Duration {
	cfg := viper.GetString("database.pingInterval")
	return helper.ParseTimeDuration(cfg, DefaultDBPingInterval)
}

func DBRetryAttempts() int {
	if viper.GetInt("database.retryAttempts") > 0 {
		return viper.GetInt("database.retryAttempts")
	}
	return DefaultDBRetryAttempts
}

func RedisHost() string {
	return viper.GetString("redis.host")
}

func RedisPassword() string {
	return viper.GetString("redis.password")
}

func RedisExpired() time.Duration {
	time := viper.GetString("redis.exp")
	return helper.ParseTimeDuration(time, DefaultAccessTokenDuration)
}

func RedisDB() int {
	return viper.GetInt("redis.db")
}

func DisableCaching() bool {
	return viper.GetBool("disable_caching")
}

func ServiceUserTargetURL() string {
	return viper.GetString("service.cmpUser")
}

func ServiceLanguageTargetURL() string {
	return viper.GetString("service.cmpLanguage")
}

func ServiceMediaTargetURL() string {
	return viper.GetString("service.cmpMedia")
}

func ServiceTimeout() time.Duration {
	time := viper.GetString("service.timeout")
	return helper.ParseTimeDuration(time, DefaultServiceTimeOut)
}

func ServiceMaxIdleConns() int {
	if !viper.IsSet("service.maxIdleConn") {
		return 10
	}
	return viper.GetInt("service.maxIdleConn")
}

func ServiceMaxIdleConnsPerHost() int {
	if !viper.IsSet("service.maxIdleConnPerHost") {
		return 5
	}
	return viper.GetInt("service.maxIdleConnPerHost")
}

func JWTKey() string {
	return viper.GetString("jwt.key")
}

// PasetoSymmetricKey returns the symmetric key for PASETO tokens
// Must be exactly 32 characters for chacha20poly1305
func PasetoSymmetricKey() string {
	key := viper.GetString("paseto.key")
	if key == "" {
		// Default key for development - should be overridden in production
		return "12345678901234567890123456789012"
	}
	return key
}

// AccessTokenDuration returns the duration for access tokens
func AccessTokenDuration() time.Duration {
	duration := viper.GetString("paseto.access_token_duration")
	return helper.ParseTimeDuration(duration, DefaultAccessTokenDuration)
}

// RefreshTokenDuration returns the duration for refresh tokens
func RefreshTokenDuration() time.Duration {
	duration := viper.GetString("paseto.refresh_token_duration")
	return helper.ParseTimeDuration(duration, DefaultRefreshTokenDuration)
}

func RedisWorkerBrokerHost() string {
	return viper.GetString("redis.workerBrokerHost")
}

// WorkerNamespace :nodoc
func WorkerNamespace() string {
	if viper.GetString("worker.namespace") == "" {
		return DefaultWorkerNamespace
	}

	return viper.GetString("worker.namespace")
}

// WorkerConcurrency :nodoc:
func WorkerConcurrency() int {
	if viper.GetInt("worker.concurrency") > 0 {
		return viper.GetInt("worker.concurrency")
	}

	return DefaultWorkerConcurrency
}

// WorkerRetryAttempts :nodoc:
func WorkerRetryAttempts() int {
	if viper.GetInt("worker.retryAttempts") > 0 {
		return viper.GetInt("worker.retryAttempts")
	}

	return DefaultWorkerRetryAttempts
}

func RabbitConn() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d/", RabbitUsername(), RabbitPassword(), RabbitUrl(), RabbitPort())
}

func RabbitUrl() string {
	return viper.GetString("rabbit.url")
}

func RabbitUsername() string {
	return viper.GetString("rabbit.username")
}

func RabbitPassword() string {
	return viper.GetString("rabbit.password")
}

func RabbitPort() int {
	return viper.GetInt("rabbit.port")
}

func MediaRoot() string {
	if !viper.IsSet("media.root") {
		return "./media-storage"
	}
	return viper.GetString("media.root")
}

func MediaMaxUploadSize() int64 {
	if !viper.IsSet("media.max_upload_size") {
		return 524288000 // 500MB default
	}
	return viper.GetInt64("media.max_upload_size")
}

func CacheExpiration() time.Duration {
	cacheTime := viper.GetString("cache.expiration")
	return helper.ParseTimeDuration(cacheTime, DefaultCacheDuration)
}
