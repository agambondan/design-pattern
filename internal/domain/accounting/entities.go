package accounting

import (
	"errors"
	"fmt"
	"math"
	"time"
)

type Account struct {
	Code          string
	Name          string
	Type          string
	NormalBalance string
	IsActive      bool
}

type JournalLine struct {
	AccountCode string
	Debit       float64
	Credit      float64
	Memo        string
}

type JournalDraft struct {
	DraftID     string
	TenantID    string
	DocRef      string
	JournalType string
	Period      string
	Lines       []JournalLine
	Status      string
	CreatedAt   time.Time
}

type JournalEntry struct {
	JournalNo string
	TenantID  string
	DocRef    string
	Period    string
	Lines     []JournalLine
	PostedAt  time.Time
}

type LedgerBalance struct {
	AccountCode string
	Period      string
	Debit       float64
	Credit      float64
}

func (d JournalDraft) ValidateBalance() error {
	if len(d.Lines) == 0 {
		return errors.New("journal lines are required")
	}
	var debit, credit float64
	for _, l := range d.Lines {
		if l.AccountCode == "" {
			return errors.New("account code is required")
		}
		if l.Debit < 0 || l.Credit < 0 {
			return errors.New("debit and credit cannot be negative")
		}
		if l.Debit > 0 && l.Credit > 0 {
			return fmt.Errorf("line %s cannot have debit and credit simultaneously", l.AccountCode)
		}
		debit += l.Debit
		credit += l.Credit
	}
	if math.Abs(debit-credit) > 0.0001 {
		return fmt.Errorf("journal unbalanced: debit=%.2f credit=%.2f", debit, credit)
	}
	return nil
}
