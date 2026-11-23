package commons

type ApiResponse struct {
	Data            interface{}  `json:"data,omitempty"`
	Message         interface{}  `json:"message,omitempty"`
	OriginalMessage string       `json:"originalMessage,omitempty"`
	ResponseCode    int32        `json:"responseCode,omitempty"`
	Pagination      *Pagination  `json:"pagination,omitempty"`
	Filters         *[]Filtering `json:"filters,omitempty"`
	OrderBy         *Ordering    `json:"orderBy,omitempty"`
}
