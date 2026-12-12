package auth

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type (
	identity struct {
		id       uint64
		agentID  uint64
		memberOf []uint64

		// user acting through this identity; 0 unless impersonating
		impersonatorID uint64

		// auth client the identity's token was issued to; 0 when not from a token
		clientID uint64
	}

	// AgentIdentifiable is implemented by identities that were established
	// for an agent invocation. It carries the agent's ID alongside the user.
	AgentIdentifiable interface {
		AgentID() uint64
	}

	// ImpersonatorIdentifiable is implemented by identities issued to one
	// user for acting as another; ImpersonatorID is the user really acting.
	ImpersonatorIdentifiable interface {
		ImpersonatorID() uint64
	}

	// ClientIdentifiable is implemented by identities established from a
	// token; ClientID is the auth client the token was issued to.
	ClientIdentifiable interface {
		ClientID() uint64
	}
)

// Anonymous constructs and returns new anonymous identity with system anonymous roles
func Anonymous() *identity {
	return &identity{
		memberOf: AnonymousRoles().IDs(),
	}
}

// Authenticated constructs and returns new authenticated identity with assigned roles + system authenticated roles
func Authenticated(id uint64, rr ...uint64) *identity {
	return &identity{
		id:       id,
		memberOf: append(rr, AuthenticatedRoles().IDs()...),
	}
}

// IdentityWithAgent returns a copy of the given identity tagged with the
// agent ID. Used by the agentic runtime so resources created during an
// agent invocation can be attributed back to the agent.
func IdentityWithAgent(i Identifiable, agentID uint64) *identity {
	var impersonatorID, clientID uint64
	if ii, ok := i.(ImpersonatorIdentifiable); ok {
		impersonatorID = ii.ImpersonatorID()
	}
	if ci, ok := i.(ClientIdentifiable); ok {
		clientID = ci.ClientID()
	}

	return &identity{
		id:             i.Identity(),
		agentID:        agentID,
		memberOf:       i.Roles(),
		impersonatorID: impersonatorID,
		clientID:       clientID,
	}
}

func (i identity) Identity() uint64 {
	return i.id
}

func (i identity) AgentID() uint64 {
	return i.agentID
}

func (i identity) ImpersonatorID() uint64 {
	return i.impersonatorID
}

func (i identity) ClientID() uint64 {
	return i.clientID
}

func (i identity) Roles() []uint64 {
	return i.memberOf
}

func (i identity) Valid() bool {
	return i.id > 0
}

func (i identity) String() string {
	return fmt.Sprintf("%d", i.Identity())
}

// SubClaimProviderPrefix starts the part of a serialised user ID that names the
// identity provider the user signed in through
const SubClaimProviderPrefix = "provider:"

// SubClaimProvider is the part of a serialised user ID naming the identity provider
func SubClaimProvider(provider string) string {
	return SubClaimProviderPrefix + url.QueryEscape(provider)
}

// ExtractFromSubClaim returns the user and role IDs of a serialised user ID
func ExtractFromSubClaim(sub string) (userID uint64, rr []uint64) {
	parts := strings.Split(sub, " ")
	rr = make([]uint64, 0, len(parts)-1)
	for p := range parts {
		if strings.HasPrefix(parts[p], SubClaimProviderPrefix) {
			continue
		}

		id, _ := strconv.ParseUint(parts[p], 10, 64)
		if p == 0 {
			userID = id
		} else {
			rr = append(rr, id)
		}
	}

	return
}

// ExtractProviderFromSubClaim returns the identity provider a serialised user ID
// names; empty when it names none
func ExtractProviderFromSubClaim(sub string) string {
	for _, part := range strings.Split(sub, " ") {
		if enc, ok := strings.CutPrefix(part, SubClaimProviderPrefix); ok {
			provider, _ := url.QueryUnescape(enc)
			return provider
		}
	}

	return ""
}
