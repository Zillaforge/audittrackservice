package server

import (
	cnt "AuditTrackService/constants"
	"AuditTrackService/eventpublish"
	mid "AuditTrackService/middlewares/api"
	"path"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	tkMid "pegasus-cloud.com/aes/toolkits/middleware"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	if mviper.GetBool("AuditTrackService.developer") {
		gin.SetMode(gin.DebugMode)
	}
	router := gin.New()
	router.UseRawPath = true
	router.UnescapePathValues = false
	router.Use(mid.GinLogger)
	router.Use(cors.New(cors.Config{
		AllowOrigins:     mviper.GetStringSlice("AuditTrackService.http.access_control.allow_origins"),
		AllowMethods:     mviper.GetStringSlice("AuditTrackService.http.access_control.allow_methods"),
		AllowHeaders:     mviper.GetStringSlice("AuditTrackService.http.access_control.allow_headers"),
		ExposeHeaders:    mviper.GetStringSlice("AuditTrackService.http.access_control.expose_headers"),
		AllowCredentials: mviper.GetBool("AuditTrackService.http.access_control.allow_credentials"),
	}))

	router.Use(mid.APIOperationMiddleware, tkMid.RequestIDGenerator, mid.SetExtraHeaders, mid.AccessLoggerMiddleware)
	// Base Path: /ats/api/v1
	rootRG := router.Group(path.Join(cnt.APIPrefix, cnt.APIVersion))
	enableUserAuditTrackServiceRouter(rootRG.Group(""))
	enableAdminAuditTrackServiceRouter(rootRG.Group("admin"))
	eventpublish.EnableHTTPRouters(rootRG)

	return router
}
