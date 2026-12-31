package model

import (
	"context"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ UserRefreshTokenModel = (*customUserRefreshTokenModel)(nil)

type (
	// UserRefreshTokenModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserRefreshTokenModel.
	UserRefreshTokenModel interface {
		userRefreshTokenModel
		DeleteByUserID(ctx context.Context, userID int64) error
		withSession(session sqlx.Session) UserRefreshTokenModel
	}

	customUserRefreshTokenModel struct {
		*defaultUserRefreshTokenModel
	}
)

// NewUserRefreshTokenModel returns a model for the database table.
func NewUserRefreshTokenModel(conn sqlx.SqlConn) UserRefreshTokenModel {
	return &customUserRefreshTokenModel{
		defaultUserRefreshTokenModel: newUserRefreshTokenModel(conn),
	}
}

func (m *customUserRefreshTokenModel) DeleteByUserID(ctx context.Context, userID int64) error {
	_, err := m.conn.ExecCtx(ctx, "delete from user_refresh_token where user_id = ?", userID)
	return err
}

func (m *customUserRefreshTokenModel) withSession(session sqlx.Session) UserRefreshTokenModel {
	return NewUserRefreshTokenModel(sqlx.NewSqlConnFromSession(session))
}
