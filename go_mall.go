// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

// Package main storage main function
package main

import (
	"flag"
	"fmt"
	"net/http"

	"go-mall-zero/internal/config"
	"go-mall-zero/internal/handler"
	"go-mall-zero/internal/svc"
	"go-mall-zero/internal/types"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	xhttp "github.com/zeromicro/x/http"
)

var configFile = flag.String("f", "etc/go_mall.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	// 调用httpx.Error时返回统一错误响应
	httpx.SetErrorHandler(func(err error) (int, any) {
		switch e := err.(type) {
		case *types.CodeMsg:
			// 自定义业务错误
			return http.StatusOK, xhttp.BaseResponse[*struct{}]{
				Code: e.Code,
				Msg:  e.Msg,
			}
		default:
			// errors.New返回兜底
			logx.Errorf("internal error: %v", err)
			return http.StatusInternalServerError, xhttp.BaseResponse[*struct{}] {
				Code:  500,
				Msg: "服务器内部错误",
			}
		}
	})

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
