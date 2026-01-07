package biz

import (
	"context"
	"errors"
)

var ErrUserNotFound = errors.New("user not found")

type User struct {
	ID    int64
	Name  string
	Email string
}

type UserListResult struct {
	Total int64
	List  []*User
}

type UserRepo interface {
	Create(ctx context.Context, user *User) (int64, error)
	Get(ctx context.Context, id int64) (*User, error)
	List(ctx context.Context) ([]*User, error)
	ListWithPage(ctx context.Context, page, pageSize int) (*UserListResult, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int64) error
}

type UserUsecase struct {
	repo UserRepo
}

func NewUserUsecase(repo UserRepo) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (uc *UserUsecase) Create(ctx context.Context, name, email string) (int64, error) {
	return uc.repo.Create(ctx, &User{Name: name, Email: email})
}

func (uc *UserUsecase) Get(ctx context.Context, id int64) (*User, error) {
	return uc.repo.Get(ctx, id)
}

func (uc *UserUsecase) List(ctx context.Context) ([]*User, error) {
	return uc.repo.List(ctx)
}

func (uc *UserUsecase) ListWithPage(ctx context.Context, page, pageSize int) (*UserListResult, error) {
	return uc.repo.ListWithPage(ctx, page, pageSize)
}

func (uc *UserUsecase) Update(ctx context.Context, id int64, name, email string) error {
	return uc.repo.Update(ctx, &User{ID: id, Name: name, Email: email})
}

func (uc *UserUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}
