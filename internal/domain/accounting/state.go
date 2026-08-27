package accounting

type JournalState string

const (
	StateDraft     JournalState = "draft"
	StateValidated JournalState = "validated"
	StatePosted    JournalState = "posted"
	StateReversed  JournalState = "reversed"
)

func CanTransition(from, to JournalState) bool {
	switch from {
	case StateDraft:
		return to == StateValidated
	case StateValidated:
		return to == StatePosted
	case StatePosted:
		return to == StateReversed
	default:
		return false
	}
}
