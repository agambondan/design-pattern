package pkg

import "errors"

// Validate performs basic validation for RunPatternRequest.
func (x *RunPatternRequest) Validate() error {
	if x == nil {
		return errors.New("request is required")
	}
	if x.Context == nil {
		x.Context = &AccountingContext{}
	}
	if x.Context.TenantId == "" {
		x.Context.TenantId = "default-tenant"
	}
	if x.Context.Currency == "" {
		x.Context.Currency = "IDR"
	}
	switch x.Operation {
	case "reverse_entry":
		if x.Posting == nil || x.Posting.DocRef == "" {
			return errors.New("posting.doc_ref is required for reverse_entry")
		}
	case "lock_period", "close_period":
		if x.Period == nil || x.Period.Period == "" {
			return errors.New("period.period is required for lock/close period")
		}
	}
	return nil
}
