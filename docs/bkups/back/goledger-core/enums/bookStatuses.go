package enums

type bookStatus struct {
	ACTIVE    string
	IN_ACTIVE string
}

func BookStatuses() *bookStatus {
	return &bookStatus{
		"active",
		"inactive",
	}
}
