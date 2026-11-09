package types

import (
	"slices"
	"time"
)

var (
	// DeskApprovalNormalDays are the decision targets a normal change can
	// have, in calendar days; DeskApprovalEmergencyHours an emergency's.
	DeskApprovalNormalDays     = []int{1, 2, 3, 5, 10}
	DeskApprovalEmergencyHours = []int{1, 2, 4, 8}
)

const (
	deskApprovalNormalDays     = 3
	deskApprovalEmergencyHours = 4
)

// Normal is a normal change's decision target in days.
func (s DeskApprovalSettings) Normal() int {
	if s.NormalDays == 0 {
		return deskApprovalNormalDays
	}
	return s.NormalDays
}

// Emergency is an emergency change's decision target in hours.
func (s DeskApprovalSettings) Emergency() int {
	if s.EmergencyHours == 0 {
		return deskApprovalEmergencyHours
	}
	return s.EmergencyHours
}

// Valid reports whether both targets are among the choices; unset is.
func (s DeskApprovalSettings) Valid() bool {
	return slices.Contains(DeskApprovalNormalDays, s.Normal()) &&
		slices.Contains(DeskApprovalEmergencyHours, s.Emergency())
}

// Target is how long a decision on a change of type changeType may take.
func (s DeskApprovalSettings) Target(changeType string) time.Duration {
	if changeType == ChangeTypeEmergency {
		return time.Duration(s.Emergency()) * time.Hour
	}
	return time.Duration(s.Normal()) * 24 * time.Hour
}
