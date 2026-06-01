package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"ares-layout/internal/biz"
	"ares-layout/internal/data/model"

	"github.com/go-redis/redis/v8"
)

type userRepo struct {
	queries *model.Queries
	redis   *redis.Client
}

func NewUserRepo(queries *model.Queries, rdb *redis.Client) biz.UserRepo {
	return &userRepo{
		queries: queries,
		redis:   rdb,
	}
}

func (r *userRepo) Create(ctx context.Context, user *biz.User) (int64, error) {
	result, err := r.queries.CreateUser(ctx, model.CreateUserParams{
		Name:  user.Name,
		Email: user.Email,
	})
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *userRepo) Get(ctx context.Context, id int64) (*biz.User, error) {
	cacheKey := fmt.Sprintf("user:%d", id)
	cached, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var u model.User
		if json.Unmarshal([]byte(cached), &u) == nil {
			return &biz.User{ID: u.ID, Name: u.Name, Email: u.Email}, nil
		}
	}

	u, err := r.queries.GetUser(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, biz.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	if data, err := json.Marshal(u); err == nil {
		if err := r.redis.Set(ctx, cacheKey, data, 5*time.Minute).Err(); err != nil {
			slog.Warn("cache write failed", "key", cacheKey, "err", err)
		}
	}

	return &biz.User{ID: u.ID, Name: u.Name, Email: u.Email}, nil
}

func (r *userRepo) List(ctx context.Context) ([]*biz.User, error) {
	users, err := r.queries.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*biz.User, len(users))
	for i, u := range users {
		result[i] = &biz.User{ID: u.ID, Name: u.Name, Email: u.Email}
	}
	return result, nil
}

func (r *userRepo) ListWithPage(ctx context.Context, page, pageSize int) (*biz.UserListResult, error) {
	offset := (page - 1) * pageSize

	users, err := r.queries.ListUsersWithPage(ctx, model.ListUsersWithPageParams{
		Limit:  int32(pageSize),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}

	total, err := r.queries.CountUsers(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*biz.User, len(users))
	for i, u := range users {
		result[i] = &biz.User{ID: u.ID, Name: u.Name, Email: u.Email}
	}

	return &biz.UserListResult{
		Total: total,
		List:  result,
	}, nil
}

func (r *userRepo) Update(ctx context.Context, user *biz.User) error {
	err := r.queries.UpdateUser(ctx, model.UpdateUserParams{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	})
	if err != nil {
		return err
	}

	cacheKey := fmt.Sprintf("user:%d", user.ID)
	if err := r.redis.Del(ctx, cacheKey).Err(); err != nil {
		slog.Warn("cache invalidation failed", "key", cacheKey, "err", err)
	}
	return nil
}

func (r *userRepo) Delete(ctx context.Context, id int64) error {
	err := r.queries.DeleteUser(ctx, id)
	if err != nil {
		return err
	}

	cacheKey := fmt.Sprintf("user:%d", id)
	if err := r.redis.Del(ctx, cacheKey).Err(); err != nil {
		slog.Warn("cache invalidation failed", "key", cacheKey, "err", err)
	}
	return nil
}
