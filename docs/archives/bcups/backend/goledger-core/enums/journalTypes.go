package enums

type journalType struct {
	StartJournal  int `json:"start_journal"`
	EndJournal    int `json:"end_journal"`
	NormalJournal int `json:"normal_journal"`
}

func JournalTypes() *journalType {
	return &journalType{
		StartJournal:  1,
		EndJournal:    2,
		NormalJournal: 3,
	}
}
