package commons

/*
*	OrderBy Struct
 */
type Ordering struct {
	FieldName string `json:"fieldName,omitempty"`
	Sort      string `json:"sort,omitempty"`
}

func NewSorting(fieldName string, sort string) *Ordering {
	return &Ordering{FieldName: fieldName, Sort: sort}
}
