// Package app 负责依赖装配。
package app

import (
	"net/http"

	"inspection/internal/config"
	"inspection/internal/handler"
	"inspection/internal/service"
	"inspection/internal/store"
	"inspection/pkg/logger"
)

// App 聚合应用运行所需的全部组件。
type App struct {
	server *handler.Server
}

// New 装配内存存储、服务层与 HTTP 处理器。
func New(cfg *config.Config, log *logger.Logger) (*App, error) {
	st := store.NewMemoryStore()
	svc := service.New(st, log, cfg)
	server := handler.NewServer(svc, log, cfg)
	log.Infof("应用装配完成，配置：%s", cfg.String())
	return &App{server: server}, nil
}

// Routes 返回应用根路由。
func (a *App) Routes() http.Handler { return a.server.Routes() }
