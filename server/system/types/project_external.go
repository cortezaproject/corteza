package types

// What External Forms and Progressive web apps share: software built outside
// @Human that a project version's end-users reach, opened by anyone or after
// signing in, with security controls, a maintainer and a source, and four
// requirements to meet before it goes live.

const (
	ExternalAccessPublic = "public"
	ExternalAccessSignIn = "signin"

	ExternalMaintainerAI     = "ai"
	ExternalMaintainerPerson = "person"
	ExternalMaintainerOrg    = "org"
)

type (
	// ExternalControl is a security control and the access it is required
	// for: "all", or only public or only sign-in software.
	ExternalControl struct{ Key, When string }

	// ProjectExternalRequirement is one of the four things external software
	// needs before it can go live, and whether it is met: an auth client it
	// may use ("auth"), being secure by design ("sec"), its source ("code")
	// and a maintainer ("maint").
	ProjectExternalRequirement struct {
		Key string `json:"key"`
		Met bool   `json:"met"`
		// Why an unmet auth client is unmet: "missing", or "machine" for a
		// client no person signs in through where one is needed.
		Reason string `json:"reason,omitempty"`
		// The required controls not in place.
		Missing []string `json:"missing,omitempty"`
		// The stores kept unencrypted, by name; "sec" of a PWA only.
		Plain []string `json:"plain,omitempty"`
		// Whether no store is declared; "sec" of a PWA only.
		NoStores bool `json:"noStores,omitempty"`
	}
)

func isControl(cc []ExternalControl, key string) bool {
	for _, c := range cc {
		if c.Key == key {
			return true
		}
	}
	return false
}

// requiredControls are the controls of cc that access requires.
func requiredControls(cc []ExternalControl, access string) []string {
	out := []string{}
	for _, c := range cc {
		if c.When == "all" || c.When == access {
			out = append(out, c.Key)
		}
	}
	return out
}

// missingControls are the required controls not held.
func missingControls(required, held []string) (out []string) {
	has := map[string]bool{}
	for _, k := range held {
		has[k] = true
	}
	for _, k := range required {
		if !has[k] {
			out = append(out, k)
		}
	}
	return
}

// authRequirement is met by a client, and, when a person has to sign in
// through it, only by one people sign in through.
func authRequirement(client *AuthClient, needsSignIn bool) ProjectExternalRequirement {
	r := ProjectExternalRequirement{Key: "auth", Met: true}
	switch {
	case client == nil:
		r.Met, r.Reason = false, "missing"
	case needsSignIn && client.ValidGrant != "authorization_code":
		r.Met, r.Reason = false, "machine"
	}
	return r
}

// Saved reports whether the source names its version, repository and the
// tag or commit pinning it.
func (s ProjectExternalSource) Saved() bool {
	return s.Version != "" && s.Repo != "" && s.Ref != ""
}

// Named reports whether the maintainer is named: a person picked, or an AI or
// an organisation by name.
func (m ProjectExternalMaintainer) Named() bool {
	switch m.Type {
	case ExternalMaintainerPerson:
		return m.UserID != 0
	case ExternalMaintainerAI, ExternalMaintainerOrg:
		return m.Name != ""
	}
	return false
}

func codeRequirement(s ProjectExternalSource) ProjectExternalRequirement {
	return ProjectExternalRequirement{Key: "code", Met: s.Saved()}
}

func maintRequirement(m ProjectExternalMaintainer) ProjectExternalRequirement {
	return ProjectExternalRequirement{Key: "maint", Met: m.Named()}
}
