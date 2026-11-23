package models

type Permission struct {
	Model
	Role Role   `json:"role,omitempty"`
	Can  bool   `json:"can"`
	User Member `json:"user,omitempty"`
}
