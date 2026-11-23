package dtos

import (
	"goledger/goledger-core/models"
	"time"
)

type TemplateGroupDTO struct {
	Datetime      time.Time              `json:"datetime"`
	BookId        uint64                 `json:"book_id"`
	Memo          string                 `json:"memo"`
	TemplateDatas []*models.TemplateData `json:"templates"`
}
