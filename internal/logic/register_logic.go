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

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterReq) (resp *types.RegisterResp, err error) {
	// todo: add your logic here and delete this line
	// 判断用户名是否被占用
	_, err = l.svcCtx.UserModel.FindOneByUsername(l.ctx, req.Username)
	if err == nil {
		return nil, &types.CodeMsg{Code: 409, Msg: "该用户名已被占用"}
	}
	if !errors.Is(err, model.ErrNotFound) {
		return nil, err
	}

	if len(req.Password) < 6 {
		return nil, &types.CodeMsg{Code: 400, Msg: "密码至少6位"}
	}

	hashPwd, err := utils.HashPwd(req.Password)
	if err != nil {
		return nil, err
	}

	// 注册
	_, err = l.svcCtx.UserModel.Insert(l.ctx, &model.User{
		Username: req.Username,
		Password: string(hashPwd),
	})
	if err != nil {
		// 并发冲突兜底
		if errors.Is(err, &mysql.MySQLError{Number: 1062}) {
			return nil, &types.CodeMsg{Code: 409, Msg: "该用户名已被占用"}
		}
		return nil, err
	}
	return &types.RegisterResp{Msg: "注册成功"}, nil
}
