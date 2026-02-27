package data

import (
	"fmt"
	"review-service/internal/conf"
	"review-service/internal/data/query"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewDB, NewESClient, NewRedisClient, NewData, NewReviewRepo)

// Data .
type Data struct {
	// TODO wrapped database client
	query *query.Query
	log   *log.Helper
	es    *elasticsearch.TypedClient // github.com/elastic/go-elasticsearch/v8
	cache *redis.Client
}

// NewData .
func NewData(db *gorm.DB, es *elasticsearch.TypedClient, cache *redis.Client, logger log.Logger) (*Data, func(), error) {
	if db == nil {
		return nil, nil, fmt.Errorf("database is nil")
	}
	if es == nil {
		return nil, nil, fmt.Errorf("elasticsearch is nil")
	}
	if cache == nil {
		return nil, nil, fmt.Errorf("cache is nil")
	}
	cleanup := func() {
		log.Info("closing the data resources")
	}
	query.SetDefault(db)
	return &Data{query: query.Q, log: log.NewHelper(logger), es: es, cache: cache}, cleanup, nil
}

func NewDB(cfg *conf.Data) (*gorm.DB, error) {
	if cfg == nil {
		panic(fmt.Errorf("database config is nil"))
	}
	switch strings.ToLower(cfg.Database.GetDriver()) {
	case "mysql":
		db, err := gorm.Open(mysql.Open(cfg.Database.GetSource()))
		if err != nil {
			panic(fmt.Errorf("connect db fail: %w", err))
		}
		return db, nil
	case "sqlite":
		db, err := gorm.Open(sqlite.Open(cfg.Database.GetSource()), &gorm.Config{})
		if err != nil {
			panic(fmt.Errorf("connect db fail: %w", err))
		}
		return db, nil
	}
	return nil, fmt.Errorf("unsupported db type: %s", cfg.Database.GetDriver())
}

// NewESClient ES Client 的构造函数
func NewESClient(cfg *conf.Elasticsearch) (*elasticsearch.TypedClient, error) {
	// ES 配置
	c := elasticsearch.Config{
		Addresses: cfg.GetAddresses(),
	}

	// 创建客户端连接
	return elasticsearch.NewTypedClient(c)
}

func NewRedisClient(cfg *conf.Data) (*redis.Client, error) {
	// Redis 配置
	c := redis.Options{
		Addr:         cfg.Redis.GetAddr(),
		ReadTimeout:  cfg.Redis.GetReadTimeout().AsDuration(),
		WriteTimeout: cfg.Redis.GetWriteTimeout().AsDuration(),
	}

	// 创建客户端连接
	return redis.NewClient(&c), nil
}
