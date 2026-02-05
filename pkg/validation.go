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
	return nil
}
