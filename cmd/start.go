package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ahwhy/yCmdb/apps"
	resourceStore "github.com/ahwhy/yCmdb/apps/resource/store"
	"github.com/ahwhy/yCmdb/conf"
	"github.com/ahwhy/yCmdb/protocol"

	// 注册所有服务
	_ "github.com/ahwhy/yCmdb/apps/all"

	"github.com/infraboard/mcube/cache"
	"github.com/infraboard/mcube/cache/memory"
	"github.com/infraboard/mcube/cache/redis"
	"github.com/infraboard/mcube/logger"
	"github.com/infraboard/mcube/logger/zap"
	"github.com/spf13/cobra"
)

// startCmd represents the start command
var serviceCmd = &cobra.Command{
	Use:   "start",
	Short: "yCmdb 后端API服务",
	Long:  `yCmdb 后端API服务`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 初始化全局变量
		if err := loadGlobalConfig(confType); err != nil {
			return err
		}

		// 初始化 mcenter 客户端等全局依赖
		if err := conf.C().InitGloabl(); err != nil {
			return err
		}

		// 初始化全局日志配置
		if err := loadGlobalLogger(); err != nil {
			return err
		}

		// 加载缓存
		if err := loadCache(); err != nil {
			return err
		}

		// 初始化资源查询缓存(memory 或 redis 共享缓存)
		if err := initResourceCache(); err != nil {
			return err
		}

		// 初始化全局app
		if err := apps.InitAllApp(); err != nil {
			return err
		}

		// 启动服务, 等待退出信号或 HTTP 服务异常退出
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, syscall.SIGQUIT)

		// 初始化服务
		svc, err := newService(conf.C())
		if err != nil {
			return err
		}

		return svc.run(ch)
	},
}

// config 为全局变量, 只需要load即可全局使用
func loadGlobalConfig(configType string) error {
	// 配置加载
	switch configType {
	case "file":
		err := conf.LoadConfigFromToml(confFile)
		if err != nil {
			return err
		}
	case "env":
		err := conf.LoadConfigFromEnv()
		if err != nil {
			return err
		}
	case "etcd":
		return errors.New("not implemented")
	default:
		return errors.New("unknown config type")
	}

	return nil
}

// log 为全局变量, 只需要load 即可全局使用, 依赖全局配置先初始化
func loadGlobalLogger() error {
	var (
		logInitMsg string
		level      zap.Level
	)
	lc := conf.C().Log
	lv, err := zap.NewLevel(lc.Level)

	if err != nil {
		logInitMsg = fmt.Sprintf("%s, use default level INFO", err)
		level = zap.InfoLevel
	} else {
		level = lv
		logInitMsg = fmt.Sprintf("log level: %s", lv)
	}

	zapConfig := zap.DefaultConfig()
	zapConfig.Level = level

	switch lc.To {
	case conf.ToStdout:
		zapConfig.ToStderr = true
		zapConfig.ToFiles = false
	case conf.ToFile:
		zapConfig.ToFiles = true
		zapConfig.ToStderr = false
		zapConfig.Files.RotateOnStartup = true
		zapConfig.Files.Name = "api.log"
		zapConfig.Files.Path = lc.Dir
	}

	switch lc.Format {
	case conf.JSONFormat:
		zapConfig.JSON = true
	}
	if err := zap.Configure(zapConfig); err != nil {
		return err
	}

	zap.L().Named("INIT").Info(logInitMsg)

	return nil
}

func loadCache() error {
	l := zap.L().Named("INIT")
	c := conf.C()

	// 设置全局缓存
	switch c.Cache.Type {
	case "memory", "":
		ins := memory.NewCache(c.Cache.Memory)
		cache.SetGlobal(ins)
		l.Info("use cache in local memory")
	case "redis":
		ins := redis.NewCache(c.Cache.Redis)
		cache.SetGlobal(ins)
		l.Info("use redis to cache")
	default:
		return fmt.Errorf("unknown cache type: %s", c.Cache.Type)
	}

	return nil
}

// initResourceCache 根据 [resource] 配置初始化查询缓存。
// cache_backend = "redis" 时若 Redis 不可达, 打印告警并降级为关闭缓存(服务仍可启动)。
func initResourceCache() error {
	rc := conf.C().Resource
	ttl := time.Duration(rc.CacheTTLSecond) * time.Second
	log := zap.L().Named("INIT")

	switch strings.ToLower(strings.TrimSpace(rc.CacheBackend)) {
	case "", "memory":
		resourceStore.SetQueryCache(rc.CacheEnabled, ttl, rc.CacheMaxEntries)
		if rc.CacheEnabled {
			log.Infof("resource query cache enabled, backend=memory, ttl=%s, max_entries=%d", ttl, rc.CacheMaxEntries)
		}
		return nil
	case "redis":
		ro := rc.Redis
		if ro == nil {
			ro = &conf.ResourceRedis{}
		}
		opts := resourceStore.RedisOptions{
			Addr:         ro.Addr,
			Password:     ro.Password,
			DB:           ro.DB,
			Prefix:       ro.Prefix,
			DialTimeout:  time.Duration(ro.DialTimeoutSecond) * time.Second,
			ReadTimeout:  time.Duration(ro.ReadTimeoutSecond) * time.Second,
			WriteTimeout: time.Duration(ro.WriteTimeoutSecond) * time.Second,
			PoolSize:     ro.PoolSize,
		}
		if err := resourceStore.SetSharedQueryCache(rc.CacheEnabled, opts, ttl); err != nil {
			log.Warnf("init redis resource cache failed, resource cache disabled: %s", err)
			resourceStore.SetQueryCache(false, ttl, rc.CacheMaxEntries)
			return nil
		}
		log.Infof("resource query cache enabled, backend=redis, addr=%s, prefix=%s, ttl=%s", ro.Addr, ro.Prefix, ttl)
		return nil
	default:
		return fmt.Errorf("unknown resource cache_backend: %s (supported: memory, redis)", rc.CacheBackend)
	}
}

func newService(cnf *conf.Config) (*service, error) {
	http := protocol.NewHTTPService()
	grpc := protocol.NewGRPCService()
	svc := &service{
		http: http,
		grpc: grpc,
		log:  zap.L().Named("CLI"),
	}

	return svc, nil
}

type service struct {
	http *protocol.HTTPService
	grpc *protocol.GRPCService
	log  logger.Logger
}

// run 启动 HTTP/gRPC 服务并阻塞等待退出信号或 HTTP 服务退出。
func (s *service) run(sign chan os.Signal) error {
	s.log.Infof("loaded grpc app: %s", apps.LoadedGrpcApp())
	s.log.Infof("loaded http app: %s", apps.LoadedRESTfulApp())
	s.log.Infof("loaded internal app: %s", apps.LoadedInternalApp())

	go s.grpc.Start()

	httpErr := make(chan error, 1)
	go func() {
		httpErr <- s.http.Start()
	}()

	select {
	case sg := <-sign:
		s.log.Infof("receive signal '%v', start graceful shutdown", sg.String())
		s.shutdown()
		return nil
	case err := <-httpErr:
		// HTTP 启动失败或提前退出时同步关闭 gRPC, 避免只停止一半服务
		s.shutdown()
		if err != nil && !strings.Contains(err.Error(), "http: Server closed") {
			return err
		}
		return nil
	}
}

// shutdown 并行优雅关闭 gRPC 与 HTTP 服务并等待完成。
func (s *service) shutdown() {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if err := s.grpc.Stop(); err != nil {
			s.log.Errorf("graceful shutdown grpc err: %s", err)
		}
	}()
	go func() {
		defer wg.Done()
		if err := s.http.Stop(); err != nil {
			s.log.Errorf("graceful shutdown http err: %s", err)
		}
	}()
	wg.Wait()
	resourceStore.CloseQueryCache()
	s.log.Infof("service stop complete")
}

func init() {
	RootCmd.AddCommand(serviceCmd)
}
