package configs

import (
	cnt "AuditTrackService/constants"
	"math"

	tkCfg "github.com/Zillaforge/toolkits/configs"
	"github.com/Zillaforge/toolkits/mviper"
)

func init() {
	mviper.SetDefault("version", cnt.Version, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("kind", cnt.PascalCaseName, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("location_id", getLocation(), "-", tkCfg.TypeSystem, tkCfg.RegionLocal)
	mviper.SetDefault("host_id", getHostname(), "-", tkCfg.TypeSystem, tkCfg.RegionLocal)

	mviper.SetDefault("AuditTrackService.developer", true, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("AuditTrackService.instance", cnt.PascalCaseName, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	// http
	mviper.SetDefault("AuditTrackService.http.host", "0.0.0.0:8115", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.http.access_control.allow_origins", []string{"*"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.http.access_control.allow_credentials", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.http.access_control.allow_headers", []string{"Origin", "Content-Length", "Content-Type", "Authorization"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.http.access_control.allow_methods", []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.http.access_control.expose_headers", []string{"host-id", "version-id", "location-id"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// grpc
	mviper.SetDefault("AuditTrackService.grpc.host", "0.0.0.0:5115", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("AuditTrackService.grpc.unix_socket.path", "/run/AuditTrackService.sock", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.grpc.unix_socket.conn_count", 20, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.grpc.write_buffer_size", 32*1024, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.grpc.read_buffer_size", 32*1024, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.grpc.max_receive_message_size", 1024*1024*4, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.grpc.max_send_message_size", math.MaxInt32, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.grpc.hosts", []string{"127.0.0.1:5115"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.grpc.conn_per_host", 3, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// tls
	mviper.SetDefault("AuditTrackService.tls.enable", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.tls.cert_path", "/var/lib/ASUS/hcs/tls/cert.pem", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.tls.key_path", "/var/lib/ASUS/hcs/tls/cert-key.pem", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// tracer
	mviper.SetDefault("AuditTrackService.tracer.enable", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.tracer.host", "http://127.0.0.1:14268/api/traces", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.tracer.timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// log
	// system-log
	mviper.SetDefault("AuditTrackService.logger.system_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.system_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.system_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.system_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.system_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.system_log.mode", "error", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.system_log.show_in_console", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	// access-log
	mviper.SetDefault("AuditTrackService.logger.access_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.access_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.access_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.access_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.access_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.access_log.default_source_ip", "127.0.0.1", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	// event-log
	mviper.SetDefault("AuditTrackService.logger.event_consume_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.event_consume_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.event_consume_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.event_consume_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("AuditTrackService.logger.event_consume_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

	// translation list
	mviper.SetDefault("AuditTrackService.translation_list", []interface{}{}, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

	// scope
	mviper.SetDefault("AuditTrackService.scope.memcache_ttl", 60, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	// storage
	mviper.SetDefault("storage.provider", "mariadb", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.auto_migrate", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.host", "mariadb-galera.pegasus-system:3306", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.account", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.password", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.name", "pt", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.timeout", 5, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.max_open_conns", 150, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.conn_max_lifetime", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.max_idle_conns", 150, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// authentication
	mviper.SetDefault("authentication.service", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	// services
	mviper.SetDefault("services", []interface{}{}, "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
	// Event consume
	mviper.SetDefault("event_consume.service", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("event_consume.channels", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// plugins
	mviper.SetDefault("event_publish.plugins", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// elasticsearch
	mviper.SetDefault("elasticsearch.hosts", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("elasticsearch.account", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("elasticsearch.password", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("elasticsearch.timeout", 30, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("elasticsearch.pipelines", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
}
