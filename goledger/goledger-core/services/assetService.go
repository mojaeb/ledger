package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrAssetCodeExists      = errors.New("an asset with this code already exists")
	ErrAssetInvoice         = errors.New("the invoice must be a purchase invoice of this book that is not linked to another asset")
	ErrAssetLocked          = errors.New("after the first depreciation only the name and the location of an asset can be changed")
	ErrAssetHasHistory      = errors.New("an asset with depreciation, repairs or a disposal cannot be deleted")
	ErrAssetNotActive       = errors.New("the asset has been disposed")
	ErrPeriodOutOfOrder     = errors.New("a later period was already depreciated; periods must be run in order")
	ErrDepreciationBehind   = errors.New("run the depreciation of the earlier months before disposing of the asset")
	ErrInvalidPeriod        = errors.New("invalid period: a Jalali year and month 1 to 12 are required")
	ErrAssetGroupInUse      = errors.New("the group still has assets")
	ErrInvalidAssetGroup    = errors.New("an asset group needs a name and its asset, accumulated depreciation and expense accounts")
)

// AssetService manages fixed assets: groups, rates, assets, the monthly depreciation run, repairs and disposal.
type AssetService struct {
	DB *gorm.DB
}

func NewAssetService(db *gorm.DB) *AssetService {
	return &AssetService{DB: db}
}

func stateOf(a *models.FixedAsset, disposal *time.Time) AssetState {
	start := time.Time{}
	if a.PurchaseDate != nil {
		start = *a.PurchaseDate
	}
	return AssetState{Method: a.Method, Cost: a.Cost, Salvage: a.Salvage, LifeMonths: a.LifeMonths, RatePercent: a.RatePercent,
		TotalUnits: a.TotalUnits, Accumulated: a.AccumulatedDepreciation, PeriodsDone: a.PeriodsDone, Start: start, Disposal: disposal}
}

func remainingDepreciable(a *models.FixedAsset) decimal.Decimal {
	return decimal.NewFromFloat(a.Cost).Sub(decimal.NewFromFloat(a.Salvage)).Sub(decimal.NewFromFloat(a.AccumulatedDepreciation))
}

// ---- groups and rates -----------------------------------------------------------------------

func (s *AssetService) ListGroups(tenantID int64, bookID uint64) ([]models.AssetGroup, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var list []models.AssetGroup
	err := tx.Where("book_id = ?", bookID).Order("name asc").Find(&list).Error
	return list, err
}

func (s *AssetService) SaveGroup(tenantID int64, bookID uint64, g *models.AssetGroup) error {
	g.Name = strings.TrimSpace(g.Name)
	if g.Name == "" || g.AssetAccountCode == 0 || g.AccumulatedAccountCode == 0 || g.DepreciationExpenseAccount == 0 {
		return ErrInvalidAssetGroup
	}
	g.BookId = bookID
	tx := schemaHelper.Start(s.DB, tenantID)
	if g.ID != 0 {
		var existing int64
		if err := tx.Model(&models.AssetGroup{}).Where("id = ? AND book_id = ?", g.ID, bookID).Count(&existing).Error; err != nil || existing == 0 {
			schemaHelper.Rollback(tx)
			if err == nil {
				err = gorm.ErrRecordNotFound
			}
			return err
		}
	}
	if err := tx.Save(g).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *AssetService) DeleteGroup(tenantID int64, bookID, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var assets int64
	if err := tx.Model(&models.FixedAsset{}).Where("group_id = ? AND book_id = ?", id, bookID).Count(&assets).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if assets > 0 {
		schemaHelper.Rollback(tx)
		return ErrAssetGroupInUse
	}
	res := tx.Where("id = ? AND book_id = ?", id, bookID).Delete(&models.AssetGroup{})
	if res.Error != nil || res.RowsAffected == 0 {
		schemaHelper.Rollback(tx)
		if res.Error == nil {
			return gorm.ErrRecordNotFound
		}
		return res.Error
	}
	return schemaHelper.Commit(tx).Error
}

func (s *AssetService) ListRates(tenantID int64) ([]models.AssetDepreciationRate, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var list []models.AssetDepreciationRate
	err := tx.Order("title asc").Find(&list).Error
	return list, err
}

func (s *AssetService) SaveRate(tenantID int64, r *models.AssetDepreciationRate) error {
	r.Title = strings.TrimSpace(r.Title)
	if r.Title == "" || r.RatePercent < 0 || r.RatePercent > 100 || r.LifeMonths < 0 {
		return ErrInvalidAsset
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Save(r).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *AssetService) DeleteRate(tenantID int64, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Delete(&models.AssetDepreciationRate{}, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// ---- assets ---------------------------------------------------------------------------------

func (s *AssetService) validateNewAsset(tx *gorm.DB, bookID uint64, a *models.FixedAsset, selfID uint64) error {
	a.Code, a.Name = strings.TrimSpace(a.Code), strings.TrimSpace(a.Name)
	if a.Code == "" || a.Name == "" || a.GroupId == 0 {
		return ErrInvalidAsset
	}
	var group models.AssetGroup
	if err := tx.Where("book_id = ?", bookID).First(&group, a.GroupId).Error; err != nil {
		return err
	}
	if a.Method == "" {
		a.Method = group.DefaultMethod
	}
	if a.LifeMonths == 0 {
		a.LifeMonths = group.DefaultLifeMonths
	}
	if err := stateOf(a, nil).Validate(); err != nil {
		return err
	}
	var same int64
	if err := tx.Model(&models.FixedAsset{}).Where("book_id = ? AND code = ? AND id <> ?", bookID, a.Code, selfID).Count(&same).Error; err != nil {
		return err
	}
	if same > 0 {
		return ErrAssetCodeExists
	}
	if a.InvoiceId > 0 {
		var invoice models.Invoice
		if err := tx.Where("book_id = ?", bookID).First(&invoice, a.InvoiceId).Error; err != nil {
			return ErrAssetInvoice
		}
		var linked int64
		if err := tx.Model(&models.FixedAsset{}).Where("invoice_id = ? AND id <> ?", a.InvoiceId, selfID).Count(&linked).Error; err != nil {
			return err
		}
		if invoice.InvoiceType != models.InvoiceTypePurchase || linked > 0 {
			return ErrAssetInvoice
		}
	}
	return nil
}

func (s *AssetService) CreateAsset(tenantID int64, bookID uint64, a *models.FixedAsset) error {
	if a == nil {
		return ErrInvalidAsset
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := s.validateNewAsset(tx, bookID, a, 0); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	a.ID, a.BookId, a.Status, a.Version = 0, bookID, models.AssetActive, 1
	a.AccumulatedDepreciation, a.PeriodsDone = 0, 0
	if err := tx.Omit("Group").Create(a).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// UpdateAsset changes an asset. Once it has been depreciated only the name and the location can change,
// because the booked depreciation depends on everything else.
func (s *AssetService) UpdateAsset(tenantID int64, bookID, id uint64, changes *models.FixedAsset, version int) (*models.FixedAsset, error) {
	if changes == nil {
		return nil, ErrInvalidAsset
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var asset models.FixedAsset
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ?", bookID).First(&asset, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := CheckVersion(asset.Version, version, false); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if asset.PeriodsDone > 0 || asset.Status == models.AssetDisposed {
		if strings.TrimSpace(changes.Name) == "" {
			schemaHelper.Rollback(tx)
			return nil, ErrInvalidAsset
		}
		if err := tx.Model(&asset).Updates(map[string]interface{}{"name": strings.TrimSpace(changes.Name), "location": changes.Location, "version": asset.Version + 1}).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if err := schemaHelper.Commit(tx).Error; err != nil {
			return nil, err
		}
		asset.Name, asset.Location, asset.Version = strings.TrimSpace(changes.Name), changes.Location, asset.Version+1
		return &asset, nil
	}
	changes.ID = asset.ID
	if err := s.validateNewAsset(tx, bookID, changes, asset.ID); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	changes.BookId, changes.Status, changes.Version = bookID, asset.Status, asset.Version+1
	changes.AccumulatedDepreciation, changes.PeriodsDone = 0, 0
	changes.CreatedAt = asset.CreatedAt
	if err := tx.Omit("Group").Save(changes).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return changes, nil
}

func (s *AssetService) DeleteAsset(tenantID int64, bookID, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var asset models.FixedAsset
	if err := tx.Where("book_id = ?", bookID).First(&asset, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	for _, table := range []interface{}{&models.AssetDepreciation{}, &models.AssetMaintenance{}, &models.AssetDisposal{}} {
		var n int64
		if err := tx.Model(table).Where("asset_id = ?", id).Count(&n).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
		if n > 0 {
			schemaHelper.Rollback(tx)
			return ErrAssetHasHistory
		}
	}
	if err := tx.Delete(&asset).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *AssetService) ListAssets(tenantID int64, bookID uint64, status string) ([]models.FixedAsset, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	query := tx.Preload("Group").Where("book_id = ?", bookID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var list []models.FixedAsset
	err := query.Order("code asc").Limit(1000).Find(&list).Error
	return list, err
}

func (s *AssetService) GetAsset(tenantID int64, bookID, id uint64) (*models.FixedAsset, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var a models.FixedAsset
	if err := tx.Preload("Group").Where("book_id = ?", bookID).First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// ---- depreciation run -----------------------------------------------------------------------

// DepreciationRow is the depreciation of one asset in a run.
type DepreciationRow struct {
	AssetId uint64  `json:"asset_id"`
	Code    string  `json:"code"`
	Name    string  `json:"name"`
	Amount  float64 `json:"amount"`
}

// DepreciationRun is the result (or the preview) of depreciating one Jalali month.
type DepreciationRun struct {
	Period    string            `json:"period"`
	Preview   bool              `json:"preview"`
	Rows      []DepreciationRow `json:"rows"`
	Total     float64           `json:"total"`
	JournalId uint64            `json:"journal_id,omitempty"`
}

// RunDepreciation depreciates every active asset for one Jalali month. An asset is depreciated for a period at
// most once; periods must be run in order. With preview=true nothing is saved. All assets of a run share one journal
// (debit the expense / credit the accumulated depreciation of each group), created in the same transaction as the rows.
func (s *AssetService) RunDepreciation(tenantID int64, bookID uint64, year, month int, preview bool, units map[uint64]float64) (*DepreciationRun, error) {
	if year < 1300 || year > 1600 || month < 1 || month > 12 {
		return nil, ErrInvalidPeriod
	}
	period := PeriodOf(year, month)
	tx := schemaHelper.Start(s.DB, tenantID)

	var later int64
	if err := tx.Model(&models.AssetDepreciation{}).Where("book_id = ? AND period > ?", bookID, period.Key).Count(&later).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if later > 0 {
		schemaHelper.Rollback(tx)
		return nil, ErrPeriodOutOfOrder
	}
	var assets []models.FixedAsset
	query := tx.Preload("Group").Where("book_id = ? AND status = ?", bookID, models.AssetActive)
	if !preview {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if err := query.Order("code asc").Find(&assets).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var done []models.AssetDepreciation
	if err := tx.Where("book_id = ? AND period = ?", bookID, period.Key).Find(&done).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	already := map[uint64]bool{}
	for _, d := range done {
		already[d.AssetId] = true
	}

	run := &DepreciationRun{Period: period.Key, Preview: preview}
	perGroup := map[uint64]decimal.Decimal{}
	var groupOrder []uint64
	type pending struct {
		asset  *models.FixedAsset
		amount float64
		units  float64
	}
	var todo []pending
	for i := range assets {
		a := &assets[i]
		if already[a.ID] || a.PurchaseDate == nil || a.PurchaseDate.After(period.End) {
			continue
		}
		amount, err := NextPeriodDepreciation(stateOf(a, nil), period, units[a.ID])
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, fmt.Errorf("asset %s: %w", a.Code, err)
		}
		if amount <= 0 {
			continue
		}
		if a.Group == nil || a.Group.DepreciationExpenseAccount == 0 || a.Group.AccumulatedAccountCode == 0 {
			schemaHelper.Rollback(tx)
			return nil, fmt.Errorf("asset %s: %w", a.Code, ErrMissingAccountSetup)
		}
		if _, ok := perGroup[a.GroupId]; !ok {
			groupOrder = append(groupOrder, a.GroupId)
		}
		perGroup[a.GroupId] = perGroup[a.GroupId].Add(decimal.NewFromFloat(amount))
		run.Total = AddPayed(run.Total, amount)
		run.Rows = append(run.Rows, DepreciationRow{AssetId: a.ID, Code: a.Code, Name: a.Name, Amount: amount})
		todo = append(todo, pending{asset: a, amount: amount, units: units[a.ID]})
	}
	if preview || len(todo) == 0 {
		schemaHelper.Rollback(tx)
		return run, nil
	}

	var lines []treasuryLine
	groups := map[uint64]*models.AssetGroup{}
	for _, p := range todo {
		groups[p.asset.GroupId] = p.asset.Group
	}
	for _, gid := range groupOrder {
		g := groups[gid]
		l, err := depreciationLines(perGroup[gid].InexactFloat64(), g.DepreciationExpenseAccount, g.AccumulatedAccountCode, PeriodMemo(period))
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		lines = append(lines, l...)
	}
	end := period.End
	journal, err := postTreasuryJournal(tx, tenantID, bookID, &end, PeriodMemo(period), lines, map[string]interface{}{"asset_depreciation": period.Key})
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	run.JournalId = journal.ID
	for _, p := range todo {
		row := models.AssetDepreciation{AssetId: p.asset.ID, Period: period.Key, PeriodEnd: &end, Amount: p.amount, UnitsUsed: p.units, JournalId: journal.ID, BookId: bookID}
		if err := tx.Create(&row).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		p.asset.AccumulatedDepreciation = AddPayed(p.asset.AccumulatedDepreciation, p.amount)
		p.asset.PeriodsDone++
		status := models.AssetActive
		if !remainingDepreciable(p.asset).IsPositive() {
			status = models.AssetFullyDepreciated
		}
		if err := tx.Model(p.asset).Updates(map[string]interface{}{
			"accumulated_depreciation": p.asset.AccumulatedDepreciation, "periods_done": p.asset.PeriodsDone, "status": status, "version": p.asset.Version + 1,
		}).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return run, nil
}

// ---- repairs --------------------------------------------------------------------------------

// MaintenanceInput describes a repair.
type MaintenanceInput struct {
	Date               *time.Time
	Cost               float64
	IsCapital          bool
	Description        string
	CounterAccountCode uint64 // where the money came from: cash, bank or a payable
	CounterExtraCode   uint64
}

// AddMaintenance books a repair. A capital repair raises the cost of the asset (so the remaining life carries a
// higher depreciation); an ordinary one is an expense. Both create a journal in the same transaction.
func (s *AssetService) AddMaintenance(tenantID int64, bookID, assetID uint64, in MaintenanceInput) (*models.AssetMaintenance, error) {
	if !validAmount(in.Cost) || in.CounterAccountCode == 0 {
		return nil, ErrInvalidAsset
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var asset models.FixedAsset
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Group").Where("book_id = ?", bookID).First(&asset, assetID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if asset.Status == models.AssetDisposed {
		schemaHelper.Rollback(tx)
		return nil, ErrAssetNotActive
	}
	if in.IsCapital && asset.Method == MethodSumOfYears {
		schemaHelper.Rollback(tx)
		return nil, ErrCapitalNotSupported
	}
	if asset.Group == nil {
		schemaHelper.Rollback(tx)
		return nil, ErrMissingAccountSetup
	}
	lines, err := maintenanceLines(in.IsCapital, in.Cost, asset.Group.AssetAccountCode, asset.Group.MaintenanceExpenseAccount, in.CounterAccountCode, in.CounterExtraCode)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	date := nowIfNil(in.Date)
	journal, err := postTreasuryJournal(tx, tenantID, bookID, date, "تعمیر و نگهداری "+asset.Name, lines, map[string]interface{}{"asset_id": asset.ID})
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	record := &models.AssetMaintenance{AssetId: asset.ID, Date: date, Cost: in.Cost, IsCapital: in.IsCapital, Description: in.Description, JournalId: journal.ID, BookId: bookID}
	if err := tx.Create(record).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if in.IsCapital {
		asset.Cost = AddPayed(asset.Cost, in.Cost)
		status := models.AssetActive
		if err := tx.Model(&asset).Updates(map[string]interface{}{"cost": asset.Cost, "status": status, "version": asset.Version + 1}).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return record, nil
}

// ---- disposal -------------------------------------------------------------------------------

// DisposalInput describes the sale or scrapping of an asset.
type DisposalInput struct {
	Date                *time.Time
	Type                string // sale | scrap
	Proceeds            float64
	ProceedsAccountCode uint64 // cash/bank (or a person's receivable) receiving the money
	ProceedsExtraCode   uint64
}

func previousPeriodKey(p Period) string {
	return PeriodOfDate(p.Start.AddDate(0, 0, -1)).Key
}

// DisposeAsset removes an asset. First the depreciation of the disposal month is booked up to the disposal date
// (so an asset leaving mid-month is depreciated for the days it was in service), then the removal journal
// books the proceeds, reverses the accumulated depreciation, and records the gain or loss. The earlier months must
// already be depreciated. Everything happens in one transaction.
func (s *AssetService) DisposeAsset(tenantID int64, bookID, assetID uint64, in DisposalInput) (*models.AssetDisposal, error) {
	if in.Date == nil || (in.Type != "sale" && in.Type != "scrap") || in.Proceeds < 0 || (in.Type == "scrap" && in.Proceeds != 0) {
		return nil, ErrInvalidDisposal
	}
	date := dateOnly(*in.Date)
	tx := schemaHelper.Start(s.DB, tenantID)
	var asset models.FixedAsset
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Group").Where("book_id = ?", bookID).First(&asset, assetID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if asset.Status == models.AssetDisposed {
		schemaHelper.Rollback(tx)
		return nil, ErrAssetNotActive
	}
	if asset.PurchaseDate == nil || date.Before(dateOnly(*asset.PurchaseDate)) || asset.Group == nil {
		schemaHelper.Rollback(tx)
		return nil, ErrInvalidDisposal
	}
	setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
	if err != nil || setting == nil {
		schemaHelper.Rollback(tx)
		if err == nil {
			err = ErrMissingAccountSetup
		}
		return nil, err
	}

	period := PeriodOfDate(date)
	startKey := PeriodOfDate(*asset.PurchaseDate).Key
	if startKey < period.Key && asset.Status == models.AssetActive {
		var last []models.AssetDepreciation
		if err := tx.Where("asset_id = ?", asset.ID).Order("period desc").Limit(1).Find(&last).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if len(last) == 0 || last[0].Period < previousPeriodKey(period) {
			schemaHelper.Rollback(tx)
			return nil, ErrDepreciationBehind
		}
	}
	// depreciation of the disposal month, up to the disposal date
	var thisMonth int64
	if err := tx.Model(&models.AssetDepreciation{}).Where("asset_id = ? AND period = ?", asset.ID, period.Key).Count(&thisMonth).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if thisMonth == 0 && asset.Status == models.AssetActive {
		amount, err := NextPeriodDepreciation(stateOf(&asset, &date), period, 0)
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if amount > 0 {
			lines, err := depreciationLines(amount, asset.Group.DepreciationExpenseAccount, asset.Group.AccumulatedAccountCode, PeriodMemo(period))
			if err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}
			journal, err := postTreasuryJournal(tx, tenantID, bookID, &date, PeriodMemo(period)+" (تا تاریخ خروج)", lines, map[string]interface{}{"asset_depreciation": period.Key})
			if err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}
			end := period.End
			if err := tx.Create(&models.AssetDepreciation{AssetId: asset.ID, Period: period.Key, PeriodEnd: &end, Amount: amount, JournalId: journal.ID, BookId: bookID}).Error; err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}
			asset.AccumulatedDepreciation = AddPayed(asset.AccumulatedDepreciation, amount)
			asset.PeriodsDone++
		}
	}

	result, err := ComputeDisposal(asset.Cost, asset.AccumulatedDepreciation, in.Proceeds)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	lines, err := disposalLines(asset.Cost, asset.AccumulatedDepreciation, in.Proceeds, in.ProceedsAccountCode, in.ProceedsExtraCode,
		asset.Group.AssetAccountCode, asset.Group.AccumulatedAccountCode, uint64(setting.AssetDisposalGainAccountCode), uint64(setting.AssetDisposalLossAccountCode))
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	journal, err := postTreasuryJournal(tx, tenantID, bookID, &date, "خروج دارایی "+asset.Name, lines, map[string]interface{}{"asset_id": asset.ID})
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	record := &models.AssetDisposal{AssetId: asset.ID, Date: &date, Type: in.Type, Proceeds: in.Proceeds, AccumulatedAtDisposal: asset.AccumulatedDepreciation,
		BookValueAtDisposal: result.BookValue, GainLoss: result.GainLoss, JournalId: journal.ID, BookId: bookID}
	if err := tx.Create(record).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := tx.Model(&asset).Updates(map[string]interface{}{
		"status": models.AssetDisposed, "accumulated_depreciation": asset.AccumulatedDepreciation, "periods_done": asset.PeriodsDone, "version": asset.Version + 1,
	}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return record, nil
}

// ---- statement ------------------------------------------------------------------------------

// AssetStatementRow is one asset in the statement.
type AssetStatementRow struct {
	AssetId     uint64  `json:"asset_id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Group       string  `json:"group"`
	Cost        float64 `json:"cost"`
	Accumulated float64 `json:"accumulated"`
	BookValue   float64 `json:"book_value"`
	Status      string  `json:"status"`
}

// AssetStatement is the asset statement as of a date: cost, accumulated depreciation and book value of every
// asset in service on that date, with totals.
type AssetStatement struct {
	AsOf             time.Time           `json:"as_of"`
	Rows             []AssetStatementRow `json:"rows"`
	TotalCost        float64             `json:"total_cost"`
	TotalAccumulated float64             `json:"total_accumulated"`
	TotalBookValue   float64             `json:"total_book_value"`
}

// Statement lists the assets bought on or before asOf and not disposed before it. The cost is the current one
// (capital repairs after asOf are not removed); the accumulated depreciation is summed up to asOf.
func (s *AssetService) Statement(tenantID int64, bookID uint64, asOf time.Time) (*AssetStatement, error) {
	asOf = dateOnly(asOf)
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var assets []models.FixedAsset
	if err := tx.Preload("Group").Where("book_id = ? AND purchase_date < ?", bookID, asOf.AddDate(0, 0, 1)).Order("code asc").Find(&assets).Error; err != nil {
		return nil, err
	}
	var disposals []models.AssetDisposal
	if err := tx.Where("book_id = ?", bookID).Find(&disposals).Error; err != nil {
		return nil, err
	}
	disposedOn := map[uint64]time.Time{}
	for _, d := range disposals {
		if d.Date != nil {
			disposedOn[d.AssetId] = dateOnly(*d.Date)
		}
	}
	var sums []struct {
		AssetId uint64
		Total   float64
	}
	if err := tx.Model(&models.AssetDepreciation{}).Select("asset_id, COALESCE(SUM(amount),0) AS total").
		Where("book_id = ? AND period_end < ?", bookID, asOf.AddDate(0, 0, 1)).Group("asset_id").Scan(&sums).Error; err != nil {
		return nil, err
	}
	accumulated := map[uint64]float64{}
	for _, r := range sums {
		accumulated[r.AssetId] = r.Total
	}
	statement := &AssetStatement{AsOf: asOf}
	for _, a := range assets {
		if when, ok := disposedOn[a.ID]; ok && !when.After(asOf) {
			continue // already gone on that date
		}
		acc := accumulated[a.ID]
		// a disposal-month depreciation ends on the month end but belongs to the days before the disposal date
		if acc > a.AccumulatedDepreciation {
			acc = a.AccumulatedDepreciation
		}
		book := decimal.NewFromFloat(a.Cost).Sub(decimal.NewFromFloat(acc))
		group := ""
		if a.Group != nil {
			group = a.Group.Name
		}
		statement.Rows = append(statement.Rows, AssetStatementRow{AssetId: a.ID, Code: a.Code, Name: a.Name, Group: group,
			Cost: a.Cost, Accumulated: acc, BookValue: book.InexactFloat64(), Status: a.Status})
		statement.TotalCost = AddPayed(statement.TotalCost, a.Cost)
		statement.TotalAccumulated = AddPayed(statement.TotalAccumulated, acc)
		statement.TotalBookValue = AddPayed(statement.TotalBookValue, book.InexactFloat64())
	}
	return statement, nil
}
