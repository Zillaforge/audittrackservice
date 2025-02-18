package elasticsearch

const (
	ElasticsearchTag = "elasticsearch"
	KibanaTag        = "kibana"

	HealthRed    = "red"
	HealthYellow = "yellow"
	HealthGreen  = "green"

	// fields
	SortAsc   = "asc"
	SortDesc  = "desc"
	Timestamp = "@timestamp"
	HostName  = "host.name"
	Message   = "message"

	// Http header
	JsonType = "application/json"

	searchURL         = "/{index}/_search"
	pipelineURL       = "/_ingest/pipeline/{name}"
	indicesURL        = "/_cat/indices/accesslog-*?format=json"
	actionPipelineKey = "ctx.action?.name"

	ShowOnPortal = "show_on_portal"

	onFailureSetField = "error.message"
	onFailureSetValue = "{{ _ingest.on_failure_message }}"
)
