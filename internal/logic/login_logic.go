// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"errors"

	"go-mall-zero/internal/model"
	"go-mall-zero/internal/pkg/utils"
	"go-mall-zero/internal/svc"
	"go-mall-zero/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	// todo: add your logic here and delete this line

	result, err := l.svcCtx.UserModel.FindOneByUsername(l.ctx, req.Username)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, &types.CodeMsg{Code: 401, Msg: "用户名或密码错误"}
		}
		return nil, err
	}

	if utils.CheckPwd(req.Password, result.Password) {
		token, err := utils.GetToken(l.svcCtx, result.Username, uint(result.Id))
		if err != nil {
			return nil, err
		}
		return &types.LoginResp{Token: token}, nil
	} else {
		return nil, &types.CodeMsg{Code: 401, Msg: "用户名或密码错误"}
	}
}
