package auth

import (
	"sync"
	"time"
)

// revocationHorizon is how long a removal is remembered: longer than any
// access token lives, so no token issued before it is still in use after
const revocationHorizon = 48 * time.Hour

type roleRevocations struct {
	mu sync.RWMutex
	m  map[uint64]map[uint64]time.Time
}

var revoked = &roleRevocations{m: map[uint64]map[uint64]time.Time{}}

// RevokeRole records that the user no longer holds the role: tokens issued
// before now stop carrying it, so a removal takes effect on the next request
// instead of when the token expires
func RevokeRole(userID, roleID uint64) {
	if userID == 0 || roleID == 0 {
		return
	}

	revoked.mu.Lock()
	defer revoked.mu.Unlock()

	cutoff := (*now()).Add(-revocationHorizon)
	for u, rr := range revoked.m {
		for r, at := range rr {
			if at.Before(cutoff) {
				delete(rr, r)
			}
		}
		if len(rr) == 0 {
			delete(revoked.m, u)
		}
	}

	if revoked.m[userID] == nil {
		revoked.m[userID] = map[uint64]time.Time{}
	}
	revoked.m[userID][roleID] = *now()
}

// RestoreRole forgets a removal once the user holds the role again
func RestoreRole(userID, roleID uint64) {
	revoked.mu.Lock()
	defer revoked.mu.Unlock()

	if rr := revoked.m[userID]; rr != nil {
		delete(rr, roleID)
		if len(rr) == 0 {
			delete(revoked.m, userID)
		}
	}
}

// heldRoles drops from a token's roles those the user was removed from after
// the token was issued
func heldRoles(userID uint64, issuedAt time.Time, roles []uint64) []uint64 {
	revoked.mu.RLock()
	defer revoked.mu.RUnlock()

	rr := revoked.m[userID]
	if len(rr) == 0 {
		return roles
	}

	// iat has whole seconds; a removal in the second a token was issued drops
	// the role from it too
	issuedAt = issuedAt.Truncate(time.Second)

	out := make([]uint64, 0, len(roles))
	for _, r := range roles {
		if at, ok := rr[r]; ok && !at.Before(issuedAt) {
			continue
		}
		out = append(out, r)
	}

	return out
}
