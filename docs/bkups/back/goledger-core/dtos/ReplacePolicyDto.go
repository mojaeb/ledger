package dtos

type ReplacePolicyRecordDto struct {
	Object string `json:"object"`
	Action string `json:"action"`
}

type ReplacePolicyDto struct {
	Role     string                   `json:"role"`
	Policies []ReplacePolicyRecordDto `json:"policies"`
}
