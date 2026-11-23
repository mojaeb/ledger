package enums

type historyType struct {
	CREDIT string
	UPDATE string
	DELETE string
}

func HistoryTypes() *historyType {
	return &historyType{
		"credit",
		"update",
		"delete",
	}
}
