package server

import (
	cnt "AuditTrackService/constants"
	"AuditTrackService/logger"
	"AuditTrackService/services"
	"AuditTrackService/tasks"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	// ats "pegasus-cloud.com/aes/audittrackserviceclient/ats"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
)

func RunScheduler() {
	startScheduler()
	signActionForScheduler()
	stopScheduler()
}

func startScheduler() {
	prepareUpstreamServicesForScheduler()
	startUpstreamServicesForScheduler()
	prepareSchedulerServer()
	startSchedulerServer()
}

func stopScheduler() {
	stopSchedulerServer()
	stopUpstreamServicesForScheduler()
}

func prepareUpstreamServicesForScheduler() {
	{ // logger
		// 初始化 Logger
		logger.Init("AuditTrackService_scheduler.log")
		// 初始化 Event Consume Logger
		// logger.InitEventConsumeLogger("AuditTrackService_scheduler_eventconsume.log")
	}
	{ // tracer (jaeger)
		if mviper.GetBool("AuditTrackService.tracer.enable") {
			tracer.Init(&tracer.Config{
				ServiceName: mviper.GetString("AuditTrackServiceScheduler.instance"),
				Endpoint:    mviper.GetString("AuditTrackService.tracer.host"),
				Timeout:     mviper.GetInt("AuditTrackService.tracer.timeout"),
			})
		}
	}
}

func startUpstreamServicesForScheduler() {}

func prepareSchedulerServer() {
	{
		// 初始化 AuditTrackService gRPC Connection
		// ats.Init(ats.PoolProvider{
		// 	Mode: ats.TCPMode,
		// 	TCPProvider: ats.TCPProvider{
		// 		Hosts: mviper.GetStringSlice("AuditTrackServiceScheduler.core_grpc.hosts"),
		// 		TLS: ats.TLSConfig{
		// 			Enable:   mviper.GetBool("AuditTrackServiceScheduler.core_grpc.tls.enable"),
		// 			CertPath: mviper.GetString("AuditTrackServiceScheduler.core_grpc.tls.cert_path"),
		// 		},
		// 		ConnPerHost: mviper.GetInt("AuditTrackServiceScheduler.core_grpc.connection_per_host"),
		// 	},
		// })
	}
	{
		// 初始化 Services
		if err := services.InitServices(); err != nil {
			fmt.Println(tkErr.New(cnt.ServerInternalServerErr).WithInner(err))
			os.Exit(1)
		}
	}
	// { // event consume
	// 	eventconsume.New(mviper.GetString("event_consume.service"))
	// }
}

func startSchedulerServer() {
	// 啟動定期同步 Resources
	tasks.InitSchedulerTasks()
}

func signActionForScheduler() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGUSR2)
	for sign := range quit {
		switch sign {
		case syscall.SIGINT, syscall.SIGTERM:
			zap.L().Info("Shutdown Service.")
			return
		case syscall.SIGUSR2:
			stop()
			start()
		default:
			fmt.Println("Other Signal ", sign)
			return
		}
	}
}

func stopSchedulerServer() {}

func stopUpstreamServicesForScheduler() {
	tracer.Shutdown()
}
