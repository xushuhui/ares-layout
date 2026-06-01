package data

import (
	"context"
	"database/sql"
	"time"

	"ares-layout/internal/conf"
	"ares-layout/internal/data/model"

	"github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql"
)

type Data struct {
	DB    *sql.DB
	Redis *redis.Client
}

func NewDB(cfg *conf.Database) (*sql.DB, error) {
	database, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := database.PingContext(pingCtx); err != nil {
		_ = database.Close()
		return nil, err
	}

	database.SetMaxOpenConns(25)
	database.SetMaxIdleConns(10)
	database.SetConnMaxLifetime(5 * time.Minute)

	return database, nil
}

func NewRedis(cfg *conf.Redis) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  3 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		_ = rdb.Close()
		return nil, err
	}

	return rdb, nil
}

func NewData(cfg *conf.Bootstrap) (*Data, func(), error) {
	database, err := NewDB(&cfg.Database)
	if err != nil {
		return nil, nil, err
	}

	rdb, err := NewRedis(&cfg.Redis)
	if err != nil {
		_ = database.Close()
		return nil, nil, err
	}

	cleanup := func() {
		_ = database.Close()
		_ = rdb.Close()
	}

	return &Data{DB: database, Redis: rdb}, cleanup, nil
}

func NewQueries(d *Data) *model.Queries {
	return model.New(d.DB)
}

func (d *Data) Transaction(ctx context.Context, fn func(*model.Queries) error) error {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	qtx := model.New(tx)
	if err := fn(qtx); err != nil {
		return err
	}

	return tx.Commit()
}
