package handler

import (
	"errors"
	"strconv"

	"ares-layout/api"
	"ares-layout/internal/biz"

	"github.com/xushuhui/ares"
	aresErrors "github.com/xushuhui/ares/errors"
)

type UserHandler struct {
	uc *biz.UserUsecase
}

func NewUserHandler(uc *biz.UserUsecase) *UserHandler {
	return &UserHandler{uc: uc}
}

func (h *UserHandler) Create(ctx *ares.Context) error {
	var req api.CreateUserRequest
	if err := ctx.Bind(&req); err != nil {
		return err
	}

	id, err := h.uc.Create(ctx.Request.Context(), req.Name, req.Email)
	if err != nil {
		return err
	}

	return api.OK(ctx, &api.CreateUserResponse{ID: id})
}

func (h *UserHandler) Get(ctx *ares.Context) error {
	id, err := userID(ctx)
	if err != nil {
		return err
	}

	user, err := h.uc.Get(ctx.Request.Context(), id)
	if errors.Is(err, biz.ErrUserNotFound) {
		return aresErrors.NotFound("user not found")
	}
	if err != nil {
		return err
	}

	return api.OK(ctx, &api.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	})
}

func (h *UserHandler) List(ctx *ares.Context) error {
	page := ctx.QueryInt("page", 0)
	size := ctx.QueryInt("size", 0)

	// require both params or neither
	if (page > 0) != (size > 0) {
		return aresErrors.BadRequest("page and size must be provided together")
	}

	if page > 0 && size > 0 {
		result, err := h.uc.ListWithPage(ctx.Request.Context(), page, size)
		if err != nil {
			return err
		}

		list := make([]*api.UserResponse, len(result.List))
		for i, u := range result.List {
			list[i] = &api.UserResponse{ID: u.ID, Name: u.Name, Email: u.Email}
		}

		return api.OK(ctx, &api.ListUserResponse{
			Total: result.Total,
			List:  list,
		})
	}

	users, err := h.uc.List(ctx.Request.Context())
	if err != nil {
		return err
	}

	list := make([]*api.UserResponse, len(users))
	for i, u := range users {
		list[i] = &api.UserResponse{ID: u.ID, Name: u.Name, Email: u.Email}
	}

	return api.OK(ctx, list)
}

func (h *UserHandler) Update(ctx *ares.Context) error {
	id, err := userID(ctx)
	if err != nil {
		return err
	}

	var req api.UpdateUserRequest
	if err := ctx.Bind(&req); err != nil {
		return err
	}

	if err := h.uc.Update(ctx.Request.Context(), id, req.Name, req.Email); err != nil {
		return err
	}

	return api.OK(ctx, &api.MessageResponse{Message: "updated"})
}

func (h *UserHandler) Delete(ctx *ares.Context) error {
	id, err := userID(ctx)
	if err != nil {
		return err
	}

	if err := h.uc.Delete(ctx.Request.Context(), id); err != nil {
		return err
	}

	return api.OK(ctx, &api.MessageResponse{Message: "deleted"})
}

func userID(ctx *ares.Context) (int64, error) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		return 0, aresErrors.BadRequest("invalid id")
	}
	return id, nil
}
