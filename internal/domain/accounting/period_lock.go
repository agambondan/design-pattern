package accounting

import "time"

type PeriodLock struct {
	TenantID string
	Period   string
	LockedBy string
	LockedAt time.Time
}
