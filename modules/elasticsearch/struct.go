package elasticsearch

type Query struct {
	Query struct {
		Bool BoolQuery `json:"bool"`
	} `json:"query"`
	SortArray      []Sort        `json:"sort,omitempty"`
	From           int           `json:"from,omitempty"`
	Size           int           `json:"size,omitempty"`
	TrackTotalHits bool          `json:"track_total_hits,omitempty"`
	SearchAfter    []interface{} `json:"search_after,omitempty"`
}

type ESRange struct {
	// (Optional) Greater than.
	GT string `json:"gt,omitempty"`
	// (Optional) Greater than or equal to.
	GTE string `json:"gte,omitempty"`
	// (Optional) Less than.
	LT string `json:"lt,omitempty"`
	// (Optional) Less than or equal to.
	LTE string `json:"lte,omitempty"`
	_   struct{}
}

type BoolQuery struct {
	Filters        []QueryItem `json:"filter,omitempty"`
	Should         []QueryItem `json:"should,omitempty"`
	MustNot        []QueryItem `json:"must_not,omitempty"`
	MinShouldMatch int         `json:"minimum_should_match,omitempty"`
	_              struct{}
}

type QueryItem struct {
	Bool     *BoolQuery         `json:"bool,omitempty"`
	Match    map[string]string  `json:"match,omitempty"`
	Wildcard map[string]string  `json:"wildcard,omitempty"`
	Exists   map[string]string  `json:"exists,omitempty"`
	Range    map[string]ESRange `json:"range,omitempty"`
	_        struct{}
}

type Sort struct {
	TimeStamp  string `json:"@timestamp,omitempty"`
	LogOffset  string `json:"log.offset,omitempty"`
	ActionTime string `json:"action.time,omitempty"`
	UpdateAt   string `json:"update_at,omitempty"`
	_          struct{}
}

type Pipeline struct {
	Processors []Processor `json:"processors"`
	OnFailure  []OnFailure `json:"on_failure"`
	_          struct{}
}

type Processor struct {
	Set Set `json:"set"`
	_   struct{}
}

type Set struct {
	If       string      `json:"if,omitempty"`
	Field    string      `json:"field"`
	Value    interface{} `json:"value"`
	Override bool        `json:"override,omitempty"`
	_        struct{}
}

type OnFailure struct {
	Set Set `json:"set"`
}
