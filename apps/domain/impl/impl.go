package impl

import (
	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/domain"
	"github.com/ahwhy/yCmdb/conf"

	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

var (
	// Service 服务实例
	svr = &service{}
)

type service struct {
	db  *gorm.DB
	log logger.Logger

	domain.UnimplementedServiceServer
}

func (s *service) Config() error {
	orm, err := conf.C().MySQL.ORM()
	if err != nil {
		return err
	}
	if conf.C().Log.Level == "debug" {
		orm = orm.Debug()
	}

	s.log = zap.L().Named(s.Name())
	s.db = orm

	return nil
}

func (s *service) Name() string {
	return domain.AppName
}

func (s *service) Registry(server *grpc.Server) {
	domain.RegisterServiceServer(server, svr)
}

func init() {
	apps.RegistryGrpcApp(svr)
}
