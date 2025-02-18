package server

import (
	cnt "AuditTrackService/constants"
	userCtl "AuditTrackService/controllers/api/user"
	"fmt"

	mid "AuditTrackService/middlewares/api"

	"github.com/gin-gonic/gin"
	pbac "pegasus-cloud.com/aes/toolkits/pbac/gin"
)

func enableUserAuditTrackServiceRouter(rg *gin.RouterGroup) {
	rg.Use(mid.VerifyUserToken)

	pbac.GET(rg, "logs", userCtl.ListLogs, cnt.UserListAccessLogs.Name, true)
	projRG := rg.Group(fmt.Sprintf("project/:%s", cnt.ParamProjectID), mid.VerifyMembership)
	{
		pbac.GET(projRG, "logs", userCtl.ListLogs, cnt.UserListAccessLogs.Name, true)
	}
	pbac.GET(rg, "services", userCtl.ListServices, cnt.UserListServices.Name, true)
}
