package services

import (
	"errors"
	"sort"
	"time"

	"goledger/goledger-core/models"
)

var (
	ErrChequeTransitionNotAllowed = errors.New("cheque status change is not allowed from its current status")
	ErrChequeStatusUnsupported    = errors.New("unsupported target cheque status")
	ErrChequeBatchEmpty           = errors.New("no cheque was selected")
	ErrTrustChequeNoStatusChange  = errors.New("a trust (amanati) cheque has no accounting effect; convert it to a normal cheque first")
)

// chequeTransitions is the single source of truth of which status a cheque may move to.
// Anything that is not listed is rejected. Going back to "received" is the only way to undo a
// step; the service then removes the accounting entries of the undone step (history rollback).
//
//	receivable: received -> bank (deposit) -> passed | returned
//	            received -> passed | given back | spent | returned
//	payable:    received(issued) -> bank -> passed | received -> passed | given back
//
// Payable cheques can never be "returned" (bounced) or "spent": they are issued by us.
var chequeTransitions = map[models.ChequeType]map[models.ChequeStatus][]models.ChequeStatus{
	models.ReceivableCheque: {
		models.ChequeReceived:         {models.ChequeTransferedToBank, models.ChequePassed, models.ChequeGivenBack, models.ChequeSpent, models.ChequeReturned},
		models.ChequeTransferedToBank: {models.ChequePassed, models.ChequeReturned, models.ChequeReceived},
		models.ChequePassed:           {models.ChequeReceived},
		models.ChequeGivenBack:        {models.ChequeReceived},
		models.ChequeSpent:            {models.ChequeReceived},
		models.ChequeReturned:         {models.ChequeReceived},
	},
	models.PayableCheque: {
		models.ChequeReceived:         {models.ChequeTransferedToBank, models.ChequePassed, models.ChequeGivenBack},
		models.ChequeTransferedToBank: {models.ChequePassed, models.ChequeReceived},
		models.ChequePassed:           {models.ChequeReceived},
		models.ChequeGivenBack:        {models.ChequeReceived},
	},
}

// ChequeTransitionAllowed reports whether a cheque of the given type may move from one status to another.
func ChequeTransitionAllowed(chequeType models.ChequeType, from, to models.ChequeStatus) bool {
	for _, target := range chequeTransitions[chequeType][from] {
		if target == to {
			return true
		}
	}
	return false
}

// AllowedChequeTargets lists the statuses a cheque can move to (sorted, for the UI).
func AllowedChequeTargets(chequeType models.ChequeType, from models.ChequeStatus) []models.ChequeStatus {
	targets := append([]models.ChequeStatus(nil), chequeTransitions[chequeType][from]...)
	sort.Slice(targets, func(i, j int) bool { return targets[i] < targets[j] })
	return targets
}

// ChequeStatusChange is the input of a status change (single or batch).
type ChequeStatusChange struct {
	Status           models.ChequeStatus `json:"status"`
	DateTime         *time.Time          `json:"date_time"`
	ExtraAccountCode uint64              `json:"extra_account_code"`
	EntranceType     string              `json:"entrance_type"`
}

// ChequeBatchItemResult is the outcome of one cheque in a batch.
type ChequeBatchItemResult struct {
	ID    uint64 `json:"id"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// ChangeStatus validates the transition against the state machine and runs the matching
// accounting operation. Every operation is its own database transaction.
func (service *ChequeService) ChangeStatus(id uint64, change ChequeStatusChange, tenantId int64) error {
	cheque, err := service.FindById(id, tenantId)
	if err != nil {
		return err
	}
	if cheque == nil || cheque.ID == 0 {
		return errors.New("cheque not found")
	}
	if cheque.IsTrust {
		return ErrTrustChequeNoStatusChange
	}
	if !ChequeTransitionAllowed(cheque.ChequeType, cheque.ChequeStatus, change.Status) {
		return ErrChequeTransitionNotAllowed
	}
	switch change.Status {
	case models.ChequePassed:
		return service.PassCheque(id, change.DateTime, change.ExtraAccountCode, change.EntranceType, tenantId)
	case models.ChequeTransferedToBank:
		return service.PassingProgressCheque(id, change.DateTime, change.ExtraAccountCode, tenantId)
	case models.ChequeGivenBack:
		return service.GiveBackCheque(id, change.DateTime, tenantId)
	case models.ChequeReceived:
		return service.BackToReceiveStatus(id, uint64(tenantId))
	case models.ChequeReturned:
		return service.ReturnCheque(id, change.DateTime, change.ExtraAccountCode, cheque.BookId, tenantId)
	}
	return ErrChequeStatusUnsupported
}

// BatchChangeStatus applies the same change to many cheques. Each cheque is processed in its own
// transaction, so one failing cheque never blocks or rolls back the others; the per-cheque result says
// which succeeded. Duplicate ids are processed once.
func (service *ChequeService) BatchChangeStatus(ids []uint64, change ChequeStatusChange, tenantId int64) ([]ChequeBatchItemResult, error) {
	if len(ids) == 0 {
		return nil, ErrChequeBatchEmpty
	}
	seen := map[uint64]bool{}
	results := make([]ChequeBatchItemResult, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		item := ChequeBatchItemResult{ID: id, OK: true}
		if err := service.ChangeStatus(id, change, tenantId); err != nil {
			item.OK = false
			item.Error = err.Error()
		}
		results = append(results, item)
	}
	return results, nil
}
