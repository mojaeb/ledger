package dtos

type MemberDTO struct {
	Username string `json:"username"`
	Role     string `json:"role"`
}

type MemberDtoList []MemberDTO
