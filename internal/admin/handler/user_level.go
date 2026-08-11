package handler

import (
	dto "buildadmin-go/internal/admin/dto"
	repository "buildadmin-go/internal/admin/repository"
	model "buildadmin-go/internal/model"
	"buildadmin-go/internal/pkg/response"
	"buildadmin-go/internal/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
	"go.uber.org/zap"
)

type UserLevelHandler struct {
	Base
	log        *zap.Logger
	userLevelM *repository.UserLevelRepository
}

func NewUserLevelHandler(log *zap.Logger, userLevelM *repository.UserLevelRepository) *UserLevelHandler {
	return &UserLevelHandler{Base: Base{currentM: userLevelM}, log: log, userLevelM: userLevelM}
}

func (h *UserLevelHandler) Index(ctx *gin.Context) {
	if data, ok := h.Select(ctx); ok {
		response.Success(ctx, data)
		return
	}
	list, total, err := h.userLevelM.List(ctx)
	if err != nil {
		response.FailByErr(ctx, err)
		return
	}
	response.Success(ctx, map[string]any{
		"list":   list,
		"total":  total,
		"remark": "",
	})
}

func (h *UserLevelHandler) Add(ctx *gin.Context) {
	var params dto.UserLevelParam
	if err := ctx.ShouldBindJSON(&params); err != nil {
		response.FailByErr(ctx, validator.GetError(params, err))
		return
	}
	var data model.UserLevel
	copier.Copy(&data, params)
	err := h.userLevelM.Add(ctx, data)
	if err != nil {
		response.FailByErr(ctx, err)
		return
	}
	response.Success(ctx, "")
}

func (h *UserLevelHandler) Edit(ctx *gin.Context) {
	if h.MaybePartialEdit(ctx, map[string]bool{"status": true}) {
		return
	}

	type UserLevelIDs struct {
		ID int64 `json:"id" binding:"required"`
	}
	var params = struct {
		UserLevelIDs
		dto.UserLevelParam
	}{}
	if err := ctx.ShouldBindJSON(&params); err != nil {
		response.FailByErr(ctx, validator.GetError(params, err))
		return
	}

	data, err := h.userLevelM.GetOne(ctx, params.ID)
	if err != nil {
		response.FailByErr(ctx, err)
		return
	}

	copier.Copy(&data, params)
	err = h.userLevelM.Edit(ctx, data)
	if err != nil {
		response.FailByErr(ctx, err)
		return
	}
	response.Success(ctx, "")
}

func (h *UserLevelHandler) Del(ctx *gin.Context) {
	var param struct {
		Ids []int64 `form:"ids[]" binding:"required"`
	}
	if err := ctx.ShouldBindQuery(&param); err != nil {
		response.FailByErr(ctx, validator.GetError(param, err))
		return
	}
	err := h.userLevelM.Del(ctx, param.Ids)
	if err != nil {
		response.FailByErr(ctx, err)
		return
	}
	response.SuccessWithMessage(ctx, "Deleted successfully")
}
