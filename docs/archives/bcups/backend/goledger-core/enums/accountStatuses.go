package enums

type accountStatus struct {
	ACTIVE    string
	IN_ACTIVE string
}

func AccountStatuses() *accountStatus {
	return &accountStatus{
		"active",
		"in_active",
	}
}
