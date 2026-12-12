package valueobjects

// FreeTierMaxClients is the active-client ceiling for the free plan and the
// safe fallback MaxClients returns for unrecognized plan names.
const FreeTierMaxClients = 3

var planMaxClients = map[string]int{
	"free":     FreeTierMaxClients,
	"starter":  10,
	"pro":      25,
	"business": 50,
	"elite":    75,
}

// MaxClients returns the maximum number of active clients allowed for the given
// plan. Unrecognized plan names fall back to FreeTierMaxClients so that a
// future Stripe price (or a config mismatch that surfaces an unknown plan
// string) cannot silently lock paid trainers out by collapsing their limit to
// zero. Callers that want to detect the fallback can use PlanExists.
func MaxClients(plan string) int {
	if limit, ok := planMaxClients[plan]; ok {
		return limit
	}
	return FreeTierMaxClients
}

// PlanExists returns true if the plan name is recognized.
func PlanExists(plan string) bool {
	_, ok := planMaxClients[plan]
	return ok
}
