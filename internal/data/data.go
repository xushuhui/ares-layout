package data

import (
	"context"
	"database/sql"
	"time"

	"ares-layout/internal/conf"
	"ares-layout/internal/data/model"

	_ "github.com/go-sql-driver/mysql"
)

type Data struct {
	DB *sql.DB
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

func NewData(cfg *conf.Bootstrap) (*Data, func(), error) {
	database, err := NewDB(&cfg.Database)
	if err != nil {
		return nil, nil, err
	}

	return &Data{DB: database}, func() { _ = database.Close() }, nil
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
