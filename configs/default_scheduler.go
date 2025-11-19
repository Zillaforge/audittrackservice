package configs

import (
	cnt "AuditTrackService/constants"
	"fmt"

	tkCfg "github.com/Zillaforge/toolkits/configs"
	"github.com/Zillaforge/toolkits/mviper"
)

func InitScheduler() {
	mviper.SetDefault("version", cnt.Version, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("kind", "AuditTrackServiceScheduler", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	mviper.SetDefault("AuditTrackServiceScheduler.instance", fmt.Sprintf("%s-Scheduler", cnt.PascalCaseName), "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("AuditTrackServiceScheduler.core_grpc.hosts", []string{"audit-track-service-server:5115"}, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("AuditTrackServiceScheduler.core_grpc.tls.enable", false, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("AuditTrackServiceScheduler.core_grpc.tls.cert_path", "/root/server-csr/ATS.pem", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("AuditTrackServiceScheduler.core_grpc.connection_per_host", 3, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("AuditTrackServiceScheduler.tasks.scheduled_task_sample", "0 * * * * * *", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	// Event consume
	mviper.SetDefault("event_consume.service", "my_redis_sentinel", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("event_consume.channels", []interface{}{"FromATS"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
}
