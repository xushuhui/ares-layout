package data

import (
	"ares-layout/internal/conf"
	"ares-layout/internal/data/model"
	"context"
	"database/sql"
	"log"

	"github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql"
)

type Data struct {
	DB    *sql.DB
	Redis *redis.Client
}

func NewDB(cfg *conf.Database) *sql.DB {
	database, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		log.Fatal(err)
	}

	if err := database.Ping(); err != nil {
		log.Fatal(err)
	}

	return database
}

func NewRedis(cfg *conf.Redis) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatal(err)
	}

	return rdb
}

func NewData(cfg *conf.Bootstrap) (*Data, func(), error) {
	database := NewDB(&cfg.Database)
	rdb := NewRedis(&cfg.Redis)

	cleanup := func() {
		database.Close()
		rdb.Close()
	}

	return &Data{
		DB:    database,
		Redis: rdb,
	}, cleanup, nil
}

func NewQueries(d *Data) *model.Queries {
	return model.New(d.DB)
}

func (d *Data) Transaction(ctx context.Context, fn func(*model.Queries) error) error {
	tx, err := d.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	qtx := model.New(tx)
	if err := fn(qtx); err != nil {
		return err
	}

	return tx.Commit()
}
