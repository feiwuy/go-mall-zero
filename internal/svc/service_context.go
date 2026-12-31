// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

// Package svc storage svc
package svc

import (
	"go-mall-zero/internal/config"
	"go-mall-zero/internal/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config       config.Config
	UserModel    model.UserModel
	RefreshModel model.UserRefreshTokenModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.MysqlConf.DataSource)
	return &ServiceContext{
		Config:       c,
		UserModel:    model.NewUserModel(conn),
		RefreshModel: model.NewUserRefreshTokenModel(conn),
	}
}
