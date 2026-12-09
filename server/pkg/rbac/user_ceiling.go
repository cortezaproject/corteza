package rbac

import (
	"context"
	"strconv"
	"strings"
)

type (
	// Checker is what a component's access control asks RBAC
	Checker interface {
		Can(Session, string, Resource) bool
		Trace(Session, string, Resource) *Trace
		Grant(context.Context, ...*Rule) error
		FindRulesByRoleID(roleID uint64) (rr RuleSet)
	}

	userCeilingChecker struct {
		Checker
	}
)

// userCeilingOps are the operations on a person that act as them or change
// what they can do; reading a person is not one
var userCeilingOps = map[string]bool{
	"update":             true,
	"delete":             true,
	"suspend":            true,
	"unsuspend":          true,
	"impersonate":        true,
	"credentials.manage": true,
}

const userResourcePrefix = "corteza::system:user/"

// WithUserCeiling answers as c does, except that an operation acting on
// another person (update, delete, suspend, unsuspend, impersonate, manage
// credentials) is also refused when that person's roles give something the
// caller lacks. Every component's access control is built with it, so a
// run-as, the payload flags and the service checks agree. Trace does not
// apply it
func WithUserCeiling(c Checker) Checker {
	if s, ok := c.(*service); c == nil || (ok && s == nil) {
		return c
	}

	return userCeilingChecker{Checker: c}
}

// Unwrap is the checker the ceiling wraps
func (c userCeilingChecker) Unwrap() Checker {
	return c.Checker
}

func (c userCeilingChecker) Can(ses Session, op string, res Resource) bool {
	if !c.Checker.Can(ses, op, res) {
		return false
	}

	userID := actedOnUser(op, res)
	if userID == 0 {
		return true
	}

	return enforceUserCeiling(ses, userID) == nil
}

// actedOnUser is the person an operation acts on, or 0 when the ceiling does
// not apply to it
func actedOnUser(op string, res Resource) uint64 {
	if !userCeilingOps[op] || res == nil {
		return 0
	}

	r := res.RbacResource()
	if !strings.HasPrefix(r, userResourcePrefix) {
		return 0
	}

	id, err := strconv.ParseUint(r[len(userResourcePrefix):], 10, 64)
	if err != nil {
		return 0
	}

	return id
}
