// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

// Package config storages config
package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	MysqlConf MysqlConf
	Auth      Auth
}

type MysqlConf struct {
	DataSource string
}

type Auth struct {
	AccessSecret  string
	AccessExpire  uint64
	RefreshSecret string
	RefreshExpire uint64
}
