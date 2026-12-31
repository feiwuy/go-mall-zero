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

type RefershTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRefershTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefershTokenLogic {
	return &RefershTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RefershTokenLogic) RefershToken(req *types.RefreshTokenReq) (resp *types.LoginResp, err error) {
	// todo: add your logic here and delete this line

	hashedToken := utils.HashToken(req.RefreshToken)

	refresh, err := l.svcCtx.RefreshModel.FindOneByTokenHash(l.ctx, hashedToken)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, &types.CodeMsg{Code: 401, Msg: "身份凭证无效,过期或不存在,请重新登录"}
		}
		return nil, err
	}

	if time.Now().After(refresh.ExpiresAt) {
		err := l.svcCtx.RefreshModel.Delete(l.ctx, refresh.Id)
		if err != nil {
			return nil, err
		}
		return nil, &types.CodeMsg{Code: 401, Msg: "身份凭证无效,过期或不存在,请重新登录"}
	}

	user, err := l.svcCtx.UserModel.FindOne(l.ctx, refresh.UserId)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, &types.CodeMsg{Code: 401, Msg: "身份凭证无效,过期或不存在,请重新登录"}
			// return nil, &types.CodeMsg{Code: 401, Msg: "用户不存在,请重新登录"}
		}
		return nil, err
	}

	newAccess, err := utils.GenerateAccessToken(l.svcCtx.Config.Auth.AccessSecret, user.Id, "test_role")
	if err != nil {
		return nil, err
	}

	newRefresh, err := utils.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	// 旧 refreshToken 删除
	err = l.svcCtx.RefreshModel.Delete(l.ctx, refresh.Id)
	if err != nil {
		return nil, err
	}

	// 新的 refreshToken 插入数据库
	newHashedToken := utils.HashToken(newRefresh)
	refreshInsert := model.UserRefreshToken{
		UserId: user.Id,
		TokenHash: newHashedToken,
		ExpiresAt: time.Now().Add(time.Duration(l.svcCtx.Config.Auth.RefreshExpire) * time.Second),
	}
	_, err = l.svcCtx.RefreshModel.Insert(l.ctx, &refreshInsert)
	if err != nil {
		return nil, err
	}

	return &types.LoginResp{AccessToken: newAccess, RefreshToken: newRefresh, ExpiresIn: int64(l.svcCtx.Config.Auth.AccessExpire)}, nil
}
