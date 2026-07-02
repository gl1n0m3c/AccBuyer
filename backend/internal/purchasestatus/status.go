package purchasestatus

// Allowed transitions between purchase statuses.
var allowed = map[string]map[string]bool{
	"draft":     {"open": true, "cancelled": true},
	"open":      {"closed": true, "cancelled": true},
	"closed":    {"ordered": true, "cancelled": true},
	"ordered":   {"completed": true},
	"completed": {},
	"cancelled": {},
}

func CanTransition(from, to string) bool {
	next, ok := allowed[from]
	if !ok {
		return false
	}
	return next[to]
}

func Deletable(status string) bool {
	return status == "draft" || status == "cancelled"
}
