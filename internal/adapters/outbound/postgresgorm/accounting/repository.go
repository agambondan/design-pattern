package accounting

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	acc "github.com/agambondan/design-pattern/internal/domain/accounting"
	"gorm.io/gorm"
)

type accountModel struct {
	TenantID      string `gorm:"primaryKey"`
	Code          string `gorm:"primaryKey"`
	Name          string
	Type          string
	NormalBalance string
	IsActive      bool
}

type draftModel struct {
	TenantID    string `gorm:"primaryKey"`
	DraftID     string `gorm:"primaryKey"`
	DocRef      string
	JournalType string
	Period      string
	Status      string
	LinesJSON   []byte
}

type entryModel struct {
	TenantID  string `gorm:"primaryKey"`
	DocRef    string `gorm:"primaryKey"`
	JournalNo string
	Period    string
	PostedAt  time.Time
	LinesJSON []byte
}

type ledgerModel struct {
	TenantID    string `gorm:"primaryKey"`
	Period      string `gorm:"primaryKey"`
	AccountCode string `gorm:"primaryKey"`
	Debit       float64
	Credit      float64
}

type Repository struct{ db *gorm.DB }

func New(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Migrate() error {
	if err := r.db.AutoMigrate(&accountModel{}, &draftModel{}, &entryModel{}, &ledgerModel{}); err != nil {
		return err
	}
	return r.MigrateExtra()
}

func (r *Repository) GetByCode(ctx context.Context, tenantID, code string) (acc.Account, error) {
	var m accountModel
	if err := r.db.WithContext(ctx).First(&m, "tenant_id = ? AND code = ?", tenantID, code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return acc.Account{}, errors.New("account not found")
		}
		return acc.Account{}, err
	}
	return acc.Account{Code: m.Code, Name: m.Name, Type: m.Type, NormalBalance: m.NormalBalance, IsActive: m.IsActive}, nil
}

func (r *Repository) Upsert(ctx context.Context, tenantID string, account acc.Account) error {
	m := accountModel{TenantID: tenantID, Code: account.Code, Name: account.Name, Type: account.Type, NormalBalance: account.NormalBalance, IsActive: account.IsActive}
	return r.db.WithContext(ctx).Save(&m).Error
}

func (r *Repository) SaveDraft(ctx context.Context, d acc.JournalDraft) error {
	lines, _ := json.Marshal(d.Lines)
	m := draftModel{TenantID: d.TenantID, DraftID: d.DraftID, DocRef: d.DocRef, JournalType: d.JournalType, Period: d.Period, Status: d.Status, LinesJSON: lines}
	return r.db.WithContext(ctx).Save(&m).Error
}

func (r *Repository) GetDraft(ctx context.Context, tenantID, draftID string) (acc.JournalDraft, error) {
	var m draftModel
	if err := r.db.WithContext(ctx).First(&m, "tenant_id = ? AND draft_id = ?", tenantID, draftID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return acc.JournalDraft{}, errors.New("draft not found")
		}
		return acc.JournalDraft{}, err
	}
	var lines []acc.JournalLine
	_ = json.Unmarshal(m.LinesJSON, &lines)
	return acc.JournalDraft{TenantID: tenantID, DraftID: m.DraftID, DocRef: m.DocRef, JournalType: m.JournalType, Period: m.Period, Status: m.Status, Lines: lines}, nil
}

func (r *Repository) SaveEntry(ctx context.Context, e acc.JournalEntry) error {
	lines, _ := json.Marshal(e.Lines)
	m := entryModel{TenantID: e.TenantID, DocRef: e.DocRef, JournalNo: e.JournalNo, Period: e.Period, PostedAt: e.PostedAt, LinesJSON: lines}
	return r.db.WithContext(ctx).Save(&m).Error
}

func (r *Repository) GetEntryByDocRef(ctx context.Context, tenantID, docRef string) (acc.JournalEntry, bool, error) {
	var m entryModel
	if err := r.db.WithContext(ctx).First(&m, "tenant_id = ? AND doc_ref = ?", tenantID, docRef).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return acc.JournalEntry{}, false, nil
		}
		return acc.JournalEntry{}, false, err
	}
	var lines []acc.JournalLine
	_ = json.Unmarshal(m.LinesJSON, &lines)
	return acc.JournalEntry{TenantID: tenantID, DocRef: docRef, JournalNo: m.JournalNo, Period: m.Period, PostedAt: m.PostedAt, Lines: lines}, true, nil
}

func (r *Repository) ApplyEntry(ctx context.Context, e acc.JournalEntry) error {
	for _, l := range e.Lines {
		m := ledgerModel{TenantID: e.TenantID, Period: e.Period, AccountCode: l.AccountCode}
		if err := r.db.WithContext(ctx).FirstOrCreate(&m, m).Error; err != nil {
			return err
		}
		m.Debit += l.Debit
		m.Credit += l.Credit
		if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) TrialBalance(ctx context.Context, tenantID, period string) ([]acc.LedgerBalance, error) {
	var models []ledgerModel
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND period = ?", tenantID, period).Order("account_code asc").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]acc.LedgerBalance, 0, len(models))
	for _, m := range models {
		out = append(out, acc.LedgerBalance{AccountCode: m.AccountCode, Period: m.Period, Debit: m.Debit, Credit: m.Credit})
	}
	return out, nil
}

func (r *Repository) Movements(ctx context.Context, tenantID, period, accountCode string) ([]acc.JournalLine, error) {
	var entries []entryModel
	if err := r.db.WithContext(ctx).Where("tenant_id = ? AND period = ?", tenantID, period).Find(&entries).Error; err != nil {
		return nil, err
	}
	lines := []acc.JournalLine{}
	for _, e := range entries {
		var ls []acc.JournalLine
		if err := json.Unmarshal(e.LinesJSON, &ls); err != nil {
			return nil, err
		}
		for _, l := range ls {
			if accountCode == "" || l.AccountCode == accountCode {
				lines = append(lines, l)
			}
		}
	}
	return lines, nil
}
