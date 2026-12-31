// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"errors"
	"time"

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

	user, err := l.svcCtx.UserModel.FindOneByUsername(l.ctx, req.Username)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, &types.CodeMsg{Code: 401, Msg: "用户名或密码错误"}
		}
		return nil, err
	}

	// 检查密码
	if !utils.CheckPwd(req.Password, user.Password) {
		return nil, &types.CodeMsg{Code: 401, Msg: "用户名或密码错误"}
	}

	accessToken, err := utils.GenerateAccessToken(l.svcCtx.Config.Auth.AccessSecret, user.Id, "test_role")
	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	hashedToken := utils.HashToken(refreshToken)
	refreshInsert := model.UserRefreshToken{
		UserId: user.Id,
		TokenHash: hashedToken,
		ExpiresAt: time.Now().Add(time.Duration(l.svcCtx.Config.Auth.RefreshExpire) * time.Second),
	}
	_, err = l.svcCtx.RefreshModel.Insert(l.ctx, &refreshInsert)
	if err != nil {
		return nil, err
	}

	return &types.LoginResp{AccessToken: accessToken, RefreshToken: refreshToken, ExpiresIn: int64(l.svcCtx.Config.Auth.AccessExpire)}, nil
}
