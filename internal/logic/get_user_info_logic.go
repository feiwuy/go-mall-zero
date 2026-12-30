// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

// Package logic storage logic
package logic

import (
	"context"
	"errors"

	"go-mall-zero/internal/model"
	"go-mall-zero/internal/svc"
	"go-mall-zero/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserInfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserInfoLogic) GetUserInfo(req *types.UserInfoReq) (resp *types.UserInfoResp, err error) {
	// todo: add your logic here and delete this line

	result, err := l.svcCtx.UserModel.FindOne(l.ctx, req.Id)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, &types.CodeMsg{Code: 404, Msg: "未找到该用户"}
		}
		return nil, err
	}
	return &types.UserInfoResp{
		Id:       result.Id,
		Username: result.Username,
	}, nil
}
