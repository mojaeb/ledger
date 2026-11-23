package commons

type (
	FilteringOperator string
)

/*
* Filters struct
 */
type Filtering struct {
	FieldName string            `json:"fieldName"`
	Operator  FilteringOperator `json:"operator"`
	Value     interface{}       `json:"value"`
}

type PreloadCondition struct {
	Key   string
	Value interface{}
}

type PreloadConditions map[string]PreloadCondition

/*
* ParseJsonString input string and create a  new instance of filtering struct and return it.
* in case of panic returns error.
*
 */
//func ParseJsonString(jsonString string) (*Filters, error){
//
//}

/*
*	NewFiltering Creates a new instance of Filters struct
 */
func NewFiltering(fieldName string, operator FilteringOperator, value interface{}) *Filtering {
	return &Filtering{FieldName: fieldName, Operator: operator, Value: value}
}
