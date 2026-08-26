// Package service 实现业务逻辑层。
package service

import (
	"inspection/internal/config"
	"inspection/internal/store"
	"inspection/pkg/logger"
)

// Service 聚合业务逻辑，持有存储、日志与配置。
type Service struct {
	store store.Store
	log   *logger.Logger
	cfg   *config.Config
}

// New 构造服务层实例。
func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{store: st, log: log, cfg: cfg}
}

// maxPageSize 返回列表接口的最大分页大小。
func (s *Service) maxPageSize() int {
	if s.cfg != nil && s.cfg.MaxPageSize > 0 {
		return s.cfg.MaxPageSize
	}
	return 100
}
