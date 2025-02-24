package constants

const (
	Name           = "AuditTrackService"
	PascalCaseName = "AuditTrackService"
	SnakeCaseName  = "audit_track_service"
	KebabCaseName  = "audit-track-service"
	UpperAbbrName  = "ATS"
	LowerAbbrName  = "ats"

	Kind                 = PascalCaseName
	Version              = "0.0.3"
	APIPrefix            = "/" + LowerAbbrName + "/api/"
	APIVersion           = "v1"
	GlobalConfigPath     = "etc/ASUS"
	GlobalConfigFilename = KebabCaseName + ".yaml"
	ProductUUIDFilePath  = "/sys/class/dmi/id/product_uuid"

	//Workflow log
	RequestID      = "Request-ID"
	Middleware     = "Middleware"
	Authentication = "Authentication"
	Storage        = "Storage"
	Controller     = "Controller"
	Server         = "Server"
	Module         = "Module"
	Cmd            = "Cmd"
	Plugin         = "Plugin"

	// Query Keys ...
	QueryToken = "token"

	// Header Keys ...
	HdrHostID                = "Host-ID"
	HdrLocationID            = "Location-ID"
	HdrVersionID             = "Version-ID"
	HdrAuthorization         = "Authorization"
	HdrProjectIDFromKong     = "Project-ID"
	HdrUserIDFromKong        = "User-ID"
	HdrUserRoleFromKong      = "User-Role"
	HdrProjectActiveFromKong = "Project-Active"
	HdrSystemAdminFromKong   = "System-Admin"
	HdrUserAccountFromKong   = "User-Account"
	HdrSAATUserIDFromKong    = "SAAT-User-ID"
	HdrAvailabilityDistrict  = "X-Availability-District"

	// Context
	CtxLocationID    = HdrLocationID
	CtxHostID        = HdrHostID
	CtxUserID        = "ctxUserID"
	CtxUserAccount   = "ctxUserAccount"
	CtxProjectID     = "ctxProjectID"
	CtxTenantRole    = "ctxTenantRole"
	CtxOperationName = "ctxOperationName"
	CtxCreator       = "ctxCreator"
	CtxSAATUserID    = "ctxSAATUserID"

	// Params
	ParamProjectID    = "project-id"
	ParamModelID      = "model-id"
	ParamReleaseID    = "release-id"
	ParamShareID      = "share-id"
	ParamSecretID     = "secret-id"
	ParamPipelineName = "pipeline-name"

	//ReconcileKey ...
	ReconcileKey = "eventpublish"
	SyncKey      = "syncevent"
	AsyncKey     = "asyncevent"

	//ElasticSearch
	ESQueryProjectID  = "project.id"
	ESQueryUserID     = "user.id"
	ESQueryActionTime = "action.time"
	ESQueryMetaAD     = "meta.ad"
)

type CtxWithExtraVal struct{}
