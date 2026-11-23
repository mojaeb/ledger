package enums

type journalStatus struct {
	DRAFT    string
	PENDING  string
	ACCEPTED string
	ABSOLUTE string
	REJECTED string
}

func JournalStatuses() *journalStatus {
	return &journalStatus{
		"draft",
		"pending",
		"accepted",
		"absolute",
		"rejected",
	}
}
