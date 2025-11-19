package server

import (
	auth "AuditTrackService/authentication"
	cnt "AuditTrackService/constants"
	epGRPC "AuditTrackService/eventpublish/grpc"
	"AuditTrackService/logger"
	"AuditTrackService/modules/elasticsearch"
	"AuditTrackService/modules/translation"
	"AuditTrackService/services"
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	// ats "github.com/Zillaforge/audittrackserviceclient/ats"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
)

var srvHTTP *http.Server

// var srvGRPC *grpc.Server

func Run() {
	start()
	signAction()
	stop()
}

func start() {
	prepareUpstreamServices()
	// startGRPCServer()
	startUpstreamServices()
	startHTTPServer()
}

func stop() {
	stopHTTPServer()
	stopGRPCServer()
	stopUpstreamServices()
}

func prepareUpstreamServices() {
	{ // logger
		// 初始化 Logger
		logger.Init("AuditTrackService.log")
		// 初始化 Access Logger
		logger.InitAccessLogger("AuditTrackService_access.log")
		// 初始化 Event Consume Logger
		// logger.InitEventConsumeLogger("AuditTrackService_eventconsume.log")
	}

	{ // tracer (jaeger)
		if mviper.GetBool("AuditTrackService.tracer.enable") {
			tracer.Init(&tracer.Config{
				ServiceName: cnt.Kind,
				Endpoint:    mviper.GetString("AuditTrackService.tracer.host"),
				Timeout:     mviper.GetInt("AuditTrackService.tracer.timeout"),
			})
		}
	}

	// { // storages (database)
	// 	storages.New(mviper.GetString("storage.provider"))

	// 	// migrate database to migrate map latest version
	// 	if mviper.GetBool("storage.auto_migrate") {
	// 		if err := storages.Exec().AutoMigration(); err != nil {
	// 			log.Fatal(err)
	// 		}
	// 	}
	// }
}

func startUpstreamServices() {
	{ // services
		// 初始化 Services
		if err := services.InitServices(); err != nil {
			fmt.Println(tkErr.New(cnt.ServerInternalServerErr).WithInner(err))
			os.Exit(1)
		}
	}

	{ // authentication
		auth.Init(mviper.GetString("authentication.service"))
	}

	// {
	// 	// Initialize all of event publish plugins
	// 	eventpublish.InitAllPlugins()
	// }
	{
		elasticsearch.Init()
		elasticsearch.InitPipeline()
	}
	{
		translation.Init()
	}
}

// func startGRPCServer() {
// 	zap.L().Info(serverStartInfo("GRPC", mviper.GetString("AuditTrackService.grpc.host"), mviper.GetBool("AuditTrackService.tls.enable")))

// 	lis, err := net.Listen("tcp", mviper.GetString("AuditTrackService.grpc.host"))
// 	if err != nil {
// 		zap.L().Error(fmt.Sprintf("failed to listen of GRPC Port: %v, %s", err, mviper.GetString("AuditTrackService.grpc.host")))
// 	}
// 	grpcOptions := []grpc.ServerOption{
// 		grpc.ChainUnaryInterceptor(tracer.RequestIDParser(), midUnary.ActionParser()),
// 		grpc.UnaryInterceptor(tracer.NewGRPCUnaryServerInterceptor()),
// 		grpc.WriteBufferSize(mviper.GetInt("AuditTrackService.grpc.write_buffer_size")),
// 		grpc.ReadBufferSize(mviper.GetInt("AuditTrackService.grpc.read_buffer_size")),
// 		grpc.MaxRecvMsgSize(mviper.GetInt("AuditTrackService.grpc.max_receive_message_size")),
// 		grpc.MaxSendMsgSize(mviper.GetInt("AuditTrackService.grpc.max_send_message_size")),
// 	}

// 	if mviper.GetBool("AuditTrackService.tls.enable") {
// 		c, err := credentials.NewServerTLSFromFile(mviper.GetString("AuditTrackService.tls.cert_path"), mviper.GetString("AuditTrackService.tls.key_path"))
// 		if err != nil {
// 			log.Fatalf("credentials.NewServerTLSFromFile err: %v", err)
// 		}
// 		grpcOptions = append(grpcOptions, grpc.Creds(c))
// 	}

// 	srvGRPC = grpc.NewServer(grpcOptions...)
// 	grpcRouters(srvGRPC)
// 	go func() {
// 		if err := srvGRPC.Serve(lis); err != nil {
// 			zap.L().Error(fmt.Sprintf("failed to GRPC Server: %v", err))
// 		}
// 	}()
// 	os.Remove(mviper.GetString("AuditTrackService.grpc.unix_socket.path"))
// 	lis2, err := net.Listen("unix", mviper.GetString("AuditTrackService.grpc.unix_socket.path"))
// 	if err != nil {
// 		zap.L().Error(fmt.Sprintf("failed to listen of GRPC Port: %v, %s", err, mviper.GetString("AuditTrackService.grpc.host")))
// 	}
// 	go func() {
// 		if err := srvGRPC.Serve(lis2); err != nil {
// 			zap.L().Error(fmt.Sprintf("failed to GRPC Server: %v", err))
// 		}
// 	}()
// 	ats.Init(ats.PoolProvider{
// 		Mode: ats.UnixMode,
// 		UnixProvider: ats.UnixProvider{
// 			SocketPath: mviper.GetString("AuditTrackService.grpc.unix_socket.path"),
// 			ConnCount:  mviper.GetInt("AuditTrackService.grpc.unix_socket.conn_count"),
// 		},
// 		WriteBufferSize:       mviper.GetInt("AuditTrackService.grpc.write_buffer_size"),
// 		ReadBufferSize:        mviper.GetInt("AuditTrackService.grpc.read_buffer_size"),
// 		MaxReceiveMessageSize: mviper.GetInt("AuditTrackService.grpc.max_receive_message_size"),
// 		MaxSendMessageSize:    mviper.GetInt("AuditTrackService.grpc.max_send_message_size"),
// 	})
// }

func startHTTPServer() {
	zap.L().Info(serverStartInfo("HTTP",
		mviper.GetString("AuditTrackService.http.host"),
		mviper.GetBool("AuditTrackService.tls.enable")))

	if mviper.GetBool("AuditTrackService.tls.enable") {
		srvHTTP = &http.Server{
			Addr:    mviper.GetString("AuditTrackService.http.host"),
			Handler: router(),
			TLSConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
				MaxVersion: tls.VersionTLS13,
			},
		}
		go func() {
			if err := srvHTTP.ListenAndServeTLS(
				mviper.GetString("AuditTrackService.tls.cert_path"),
				mviper.GetString("AuditTrackService.tls.key_path")); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	} else {
		srvHTTP = &http.Server{
			Addr:    mviper.GetString("AuditTrackService.http.host"),
			Handler: router(),
		}
		go func() {
			if err := srvHTTP.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	}
}

func signAction() {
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

func stopHTTPServer() {
	srvHTTP.Shutdown(context.Background())
}
func stopGRPCServer() {
	// srvGRPC.Stop()
}

func stopUpstreamServices() {
	epGRPC.ClosePlugins()
	tracer.Shutdown()
}

func serverStartInfo(serverName, host string, tlsEnable bool) string {
	tls := "disabled"
	if tlsEnable {
		tls = "enabled"
	}
	return fmt.Sprintf("%s server started at %s and TLS is %s", serverName, host, tls)
}
