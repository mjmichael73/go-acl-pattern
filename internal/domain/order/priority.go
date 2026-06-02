package order

import pkgerrors "github.com/mjmichael73/go-acl-pattern/pkg/errors"

// Priority represents the shipping priority of an order
type Priority string

const (
	PriorityStandard  Priority = "STANDARD"
	PriorityExpress   Priority = "EXPRESS"
	PriorityOvernight Priority = "OVERNIGHT"
)

// IsValid checks if the priority value is valid
func (p Priority) IsValid() bool {
	switch p {
	case PriorityStandard, PriorityExpress, PriorityOvernight:
		return true
	}
	return false
}

// String returns the string representation of the priority
func (p Priority) String() string {
	return string(p)
}

// EstimatedDeliveryDays returns an estimated number of business days for delivery
func (p Priority) EstimatedDeliveryDays() int {
	switch p {
	case PriorityStandard:
		return 5
	case PriorityExpress:
		return 2
	case PriorityOvernight:
		return 1
	}
	return 5
}

// ParsePriority parses a string into a Priority value object
func ParsePriority(s string) (Priority, error) {
	priority := Priority(s)
	if !priority.IsValid() {
		return "", pkgerrors.New(pkgerrors.ErrInvalidInput, "invalid order priority: "+s)
	}
	return priority, nil
}
