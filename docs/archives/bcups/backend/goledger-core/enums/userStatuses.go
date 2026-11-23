package enums

type userStatus struct {
	ACTIVE    string
	SUSPENDED string
	BLOCKED   string
}

func UserStatuses() *userStatus {
	return &userStatus{
		"active",
		"suspended",
		"blocked",
	}
}
