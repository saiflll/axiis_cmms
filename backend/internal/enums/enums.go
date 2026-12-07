// Package enums memetakan enum Java (disimpan sebagai ordinal INTEGER
// di PostgreSQL) ke string yang dipakai di JSON API.
package enums

// WorkOrder Status: OPEN=0, IN_PROGRESS=1, ON_HOLD=2, COMPLETE=3,
// DRAFT=4, APPROVED=5, PLANNED=6, SCHEDULED=7, VERIFIED=8, CLOSED=9,
// REJECTED=10, CANCELLED=11
var WorkOrderStatusToString = map[int]string{
	0:  "OPEN",
	1:  "IN_PROGRESS",
	2:  "ON_HOLD",
	3:  "COMPLETE",
	4:  "DRAFT",
	5:  "APPROVED",
	6:  "PLANNED",
	7:  "SCHEDULED",
	8:  "VERIFIED",
	9:  "CLOSED",
	10: "REJECTED",
	11: "CANCELLED",
}

var WorkOrderStatusToInt = map[string]int{
	"OPEN":        0,
	"IN_PROGRESS": 1,
	"ON_HOLD":     2,
	"COMPLETE":    3,
	"DRAFT":       4,
	"APPROVED":    5,
	"PLANNED":     6,
	"SCHEDULED":   7,
	"VERIFIED":    8,
	"CLOSED":      9,
	"REJECTED":    10,
	"CANCELLED":   11,
}

// Priority: NONE=0, LOW=1, MEDIUM=2, HIGH=3
var PriorityToString = map[int]string{
	0: "NONE",
	1: "LOW",
	2: "MEDIUM",
	3: "HIGH",
}

var PriorityToInt = map[string]int{
	"NONE":   0,
	"LOW":    1,
	"MEDIUM": 2,
	"HIGH":   3,
}

// AssetStatus: OPERATIONAL=0, DOWN=1, MODERNIZATION=2, STANDBY=3,
// INSPECTION_SCHEDULED=4, COMMISSIONING=5, EMERGENCY_SHUTDOWN=6
var AssetStatusToString = map[int]string{
	0: "OPERATIONAL",
	1: "DOWN",
	2: "MODERNIZATION",
	3: "STANDBY",
	4: "INSPECTION_SCHEDULED",
	5: "COMMISSIONING",
	6: "EMERGENCY_SHUTDOWN",
}

var AssetStatusToInt = map[string]int{
	"OPERATIONAL":          0,
	"DOWN":                 1,
	"MODERNIZATION":        2,
	"STANDBY":              3,
	"INSPECTION_SCHEDULED": 4,
	"COMMISSIONING":        5,
	"EMERGENCY_SHUTDOWN":   6,
}

// ApprovalStatus: APPROVED=0, REJECTED=1, PENDING=2
var ApprovalStatusToString = map[int]string{
	0: "APPROVED",
	1: "REJECTED",
	2: "PENDING",
}

var ApprovalStatusToInt = map[string]int{
	"APPROVED": 0,
	"REJECTED": 1,
	"PENDING":  2,
}

// StringOrInt mengubah nilai DB (int/NULL) menjadi string enum.
func StringOrInt(m map[int]string, v *int, fallback string) string {
	if v == nil {
		return fallback
	}
	if s, ok := m[*v]; ok {
		return s
	}
	return fallback
}

// IntOrString mengubah string enum menjadi ordinal int untuk DB.
func IntOrString(m map[string]int, s string, fallback int) int {
	if i, ok := m[s]; ok {
		return i
	}
	return fallback
}
