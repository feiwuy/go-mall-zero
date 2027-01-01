// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package logic

import (
	"context"
	"encoding/json"
	"errors"

	"go-mall-zero/internal/model"
	"go-mall-zero/internal/pkg/utils"
	"go-mall-zero/internal/svc"
	"go-mall-zero/internal/types"

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateProfileLogic) UpdateProfile(req *types.UpdateProfileReq) (resp *types.UpdateProfileResp, err error) {
	// todo: add your logic here and delete this line
	// 从中间件获取 userID
	userID, err := l.ctx.Value("id").(json.Number).Int64()
	if err != nil {
		return nil, err
	}

	user, err := l.svcCtx.UserModel.FindOne(l.ctx, userID)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, &types.CodeMsg{Code: 401, Msg: "身份凭证无效,过期或不存在,请重新登录"}
		}
		return nil, err
	}

	if req.Username != "" && req.Username != user.Username {
		_, err = l.svcCtx.UserModel.FindOneByUsername(l.ctx, req.Username)
		if err == nil {
			if errors.Is(err, model.ErrNotFound) {
				return nil, &types.CodeMsg{Code: 409, Msg: "该用户名已被占用"}
			}
			return nil, err
		}
		user.Username = req.Username
	}

	pwdChanged := false

	if req.Password != "" {
		if !utils.CheckPwd(req.OldPwd, user.Password) {
			return nil, &types.CodeMsg{Code: 401, Msg: "原密码错误"}
		}
		if len(req.Password) < 6 {
			return nil, &types.CodeMsg{Code: 400, Msg: "密码至少6位"}
		}
		pwd, _ := utils.HashPwd(req.Password)
		user.Password = string(pwd)
		pwdChanged = true
	}

	err = l.svcCtx.UserModel.Update(l.ctx, user)
	if err != nil {
		if errors.Is(err, &mysql.MySQLError{Number: 1062}) {
			return nil, &types.CodeMsg{Code: 409, Msg: "该用户名已被占用"}
		}
		return nil, err
	}

	if pwdChanged {
		err = l.svcCtx.RefreshModel.DeleteByUserID(l.ctx, user.Id)
		if err != nil {
			return nil, err
		}
	}

	return &types.UpdateProfileResp{Msg: "更改成功"}, nil
}
