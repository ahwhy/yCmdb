package impl

import (
	"sync"
	"time"

	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/apps/bill"
	"github.com/ahwhy/yCmdb/apps/host"
	"github.com/ahwhy/yCmdb/apps/rds"
	"github.com/ahwhy/yCmdb/apps/secret"
	"github.com/ahwhy/yCmdb/apps/task"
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
	task.UnimplementedServiceServer

	host   host.ServiceServer
	rds    rds.ServiceServer
	secret secret.ServiceServer
	bill   bill.ServiceServer

	limiter     *taskLimiter
	limiterOnce sync.Once
}

// getLimiter 返回并发控制器; 正常路径由 Config 初始化, 单测等场景下按默认配置懒加载。
func (s *service) getLimiter() *taskLimiter {
	s.limiterOnce.Do(func() {
		if s.limiter == nil {
			s.limiter = defaultTaskLimiter()
		}
	})
	return s.limiter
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
	s.host = apps.GetGrpcApp(host.AppName).(host.ServiceServer)
	s.rds = apps.GetGrpcApp(rds.AppName).(rds.ServiceServer)
	s.secret = apps.GetGrpcApp(secret.AppName).(secret.ServiceServer)
	s.bill = apps.GetGrpcApp(bill.AppName).(bill.ServiceServer)

	tc := conf.C().Task
	s.limiter = newTaskLimiter(tc.MaxConcurrent, tc.MaxConcurrentPerSecret, time.Duration(tc.QueueTimeoutSecond)*time.Second)

	return nil
}

func (s *service) Name() string {
	return task.AppName
}

func (s *service) Registry(server *grpc.Server) {
	task.RegisterServiceServer(server, svr)
}

func init() {
	apps.RegistryGrpcApp(svr)
}
