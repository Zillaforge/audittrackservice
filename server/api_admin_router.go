package server

import (
	cnt "AuditTrackService/constants"
	adminCtl "AuditTrackService/controllers/api/admin"
	sysCtl "AuditTrackService/controllers/api/system"
	pipelineCtl "AuditTrackService/controllers/api/system/pipeline"
	mid "AuditTrackService/middlewares/api"

	"github.com/gin-gonic/gin"
	pbac "pegasus-cloud.com/aes/toolkits/pbac/gin"
)

func enableAdminAuditTrackServiceRouter(rg *gin.RouterGroup) {
	rg.Use(mid.VerifyAdminAuthentication)
	system := rg.Group("system")
	{
		pbac.GET(system, "versions", sysCtl.GetDetailVersions, cnt.AdminGetDetailVersions.Name, true)
		// api/v1/admin/system/configurations
		pbac.GET(system, "configurations", sysCtl.GetSystemConfigurations, cnt.AdminGetSystemConfigurations.Name, true)
		logs := system.Group("logs")
		{
			pbac.GET(logs, "", sysCtl.ListLogs, cnt.AdminListLogs.Name, true)
			pbac.GET(logs, "download", sysCtl.DownloadLog, cnt.AdminDownloadLog.Name, true)
		}
	}
	{
		pbac.GET(rg, "logs", adminCtl.ListLogs, cnt.AdminListAccessLogs.Name, true)
	}
	pipeline := rg.Group("pipeline")
	{
		pbac.GET(pipeline, ":pipeline-name", pipelineCtl.GetPipeline, cnt.AdminGetPipeline.Name, true)
		pbac.PUT(pipeline, ":pipeline-name", pipelineCtl.SetPipeline, cnt.AdminSetPipeline.Name, true)
	}
	pbac.GET(rg, "services", adminCtl.ListServices, cnt.AdminListServices.Name, true)
}
