package protocol

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/ahwhy/yCmdb/apps"
	"github.com/ahwhy/yCmdb/conf"
	"github.com/ahwhy/yCmdb/version"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/infraboard/mcenter/apps/instance"
	"github.com/infraboard/mcenter/client/rpc"
	"github.com/infraboard/mcenter/client/rpc/middleware"
	"github.com/infraboard/mcube/grpc/middleware/recovery"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
)

// NewGRPCService todo
func NewGRPCService() *GRPCService {
	rc := recovery.NewInterceptor(recovery.NewZapRecoveryHandler())
	grpcServer := grpc.NewServer(grpc.ChainUnaryInterceptor(
		rc.UnaryServerInterceptor(),
		middleware.GrpcAuthUnaryServerInterceptor(version.ServiceName),
	))

	// 注册标准 gRPC 健康检查服务(grpc.health.v1.Health)
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	// 控制Grpc启动其他服务, 比如注册中心
	ctx, cancel := context.WithCancel(context.Background())

	return &GRPCService{
		svr:    grpcServer,
		l:      zap.L().Named("server.grpc"),
		c:      conf.C(),
		health: healthServer,

		ctx:    ctx,
		cancel: cancel,
		client: rpc.C(),
	}
}

// GRPCService grpc服务
type GRPCService struct {
	svr    *grpc.Server
	l      logger.Logger
	c      *conf.Config
	health *health.Server

	ctx    context.Context
	cancel context.CancelFunc

	mu  sync.Mutex
	ins *instance.Instance

	client *rpc.ClientSet
}

// Start 启动GRPC服务
func (s *GRPCService) Start() {
	// 装载所有GRPC服务
	apps.LoadGrpcApp(s.svr)

	// 启动HTTP服务
	lis, err := net.Listen("tcp", s.c.App.GRPCAddr())
	if err != nil {
		s.l.Errorf("listen grpc tcp conn error, %s", err)
		return
	}

	time.AfterFunc(1*time.Second, s.registry)

	s.l.Infof("GRPC 服务监听地址: %s", s.c.App.GRPCAddr())
	if err := s.svr.Serve(lis); err != nil {
		if err == grpc.ErrServerStopped {
			s.l.Info("service is stopped")
			return
		}

		s.l.Errorf("start grpc service error, %s", err.Error())
		return
	}
}

func (s *GRPCService) registry() {
	req := instance.NewRegistryRequest()
	req.Address = s.c.App.GRPCAddr()
	ins, err := s.client.Instance().RegistryInstance(s.ctx, req)
	if err != nil {
		s.l.Errorf("registry to mcenter error, %s", err)
		return
	}
	s.mu.Lock()
	s.ins = ins
	s.mu.Unlock()

	s.l.Infof("registry instance to mcenter success")
}

// Stop 停止GRPC服务
func (s *GRPCService) Stop() error {
	// 提前标记健康检查不可用, 并剔除注册中心地址
	if s.health != nil {
		s.health.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	}

	s.mu.Lock()
	ins := s.ins
	s.mu.Unlock()
	if ins != nil {
		req := instance.NewUnregistryRequest(ins.Id)
		if _, err := s.client.Instance().UnRegistryInstance(s.ctx, req); err != nil {
			s.l.Errorf("unregistry error, %s", err)
		} else {
			s.l.Info("unregistry success")
		}
	}

	// 优雅停止, 超时后强制停止, 避免长连接/长请求阻塞进程退出
	done := make(chan struct{})
	go func() {
		s.svr.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		s.l.Warn("grpc graceful stop timeout, force stop")
		s.svr.Stop()
	}

	s.cancel()
	return nil
}
