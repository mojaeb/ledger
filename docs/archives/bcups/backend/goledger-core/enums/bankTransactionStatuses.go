package enums

type bankTransactionStatus struct {
	PENDING string
	SUCCESS string
	FAILED  string
}

func BankTransactionStatuses() *bankTransactionStatus {
	return &bankTransactionStatus{
		"pending",
		"success",
		"failed",
	}
}
