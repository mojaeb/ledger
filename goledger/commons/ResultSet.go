package commons

type ResultSet struct {
	Pagination *Pagination  `json:"pagination,omitempty"`
	Filters    *[]Filtering `json:"filtering,omitempty"`
	OrderBy    *Ordering    `json:"sorting,omitempty"`
	Data       interface{}  `json:"data,omitempty"`
}
