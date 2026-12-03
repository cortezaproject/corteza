package types

import (
	"regexp"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
)

type (
	DalConnectionFilter struct {
		DalConnectionID []string `json:"connectionID"`
		Handle          string   `json:"handle"`
		Type            string   `json:"type"`
		Query           string   `json:"query"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*DalConnection) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Paging
		filter.Sorting
	}
)

var (
	// Used to identify the primary DAL connection instead of an extra flag
	DalPrimaryConnectionResourceType = "corteza::system:primary-dal-connection"
	DalPrimaryConnectionHandle       = "primary-database"
)

func (c DalConnection) HasIssues() bool {
	return len(c.Issues) > 0
}

// Masked is the connection as a caller reads it: the credentials of its
// params masked.
func (r DalConnection) Masked() *DalConnection {
	dup := r.Clone()
	if dup.Config.DAL != nil {
		dup.Config.DAL.Params = MaskConnectionParams(dup.Config.DAL.Params)
	}
	return dup
}

// WithoutSecrets masks the credentials of the connection's params, as an
// export leaves them out
func (r *DalConnection) WithoutSecrets() {
	if r.Config.DAL != nil {
		r.Config.DAL.Params = MaskConnectionParams(r.Config.DAL.Params)
	}
}

// KeepSecrets gives every credential the connection's params carry masked
// the value stored holds for it
func (r *DalConnection) KeepSecrets(stored *DalConnection) {
	if r.Config.DAL != nil && stored != nil && stored.Config.DAL != nil {
		r.Config.DAL.Params = UnmaskConnectionParams(r.Config.DAL.Params, stored.Config.DAL.Params)
	}
}

// DiffState is the connection as the action log keeps it: the credentials of
// its params masked.
func (r DalConnection) DiffState() any {
	type plain DalConnection
	return (*plain)(r.Masked())
}

// dsnMask stands in for a credential inside a DSN or URL, as url.Redacted
// writes it.
const dsnMask = "xxxxx"

// connectionSecretAuthParams are the auth params of a REST connection that
// hold a credential, lower-cased as the DAL reads them; accesstoken and
// refreshtoken are written there by the credential registry.
var connectionSecretAuthParams = map[string]bool{
	"password":     true,
	"token":        true,
	"apikey":       true,
	"clientsecret": true,
	"private_key":  true,
	"accesstoken":  true,
	"refreshtoken": true,
}

// dsnUserinfo is the user:password@ in front of a DSN's host, URL-shaped or
// not (user:password@tcp(host:3306)/db).
var dsnUserinfo = regexp.MustCompile(`^([a-zA-Z][a-zA-Z0-9+.\-]*://)?([^:/?#@\s]*):([^/?#\s]*)@`)

// dsnSecretParam is a credential passed as key=value: a URL query param, a
// keyword DSN's pair or an ADO-style ;key=value.
var dsnSecretParam = regexp.MustCompile(`(?i)(^|[\s;&?])(password|pwd|sslpassword|token|access_token|refresh_token|apikey|api_key|client_secret|clientsecret|secret)=('[^']*'|[^\s;&#]*)`)

// MaskConnectionParams is a copy of a DAL connection's params with the
// credentials of its DSN or URL masked as dsnMask and every credential of its
// auth params as maskedCredential.
func MaskConnectionParams(pp map[string]any) map[string]any {
	if pp == nil {
		return nil
	}

	out := cloneConnectionParams(pp)
	for _, k := range []string{"dsn", "url"} {
		if v, ok := out[k].(string); ok {
			out[k] = maskDSN(v)
		}
	}

	for k, v := range authParams(out) {
		if connectionSecretAuthParams[strings.ToLower(k)] && v != "" && v != nil {
			authParams(out)[k] = maskedCredential
		}
	}

	return out
}

// UnmaskConnectionParams is a copy of sent with every masked credential that
// stored holds put back, so params a caller read masked and saved keep their
// credentials.
func UnmaskConnectionParams(sent, stored map[string]any) map[string]any {
	if sent == nil || stored == nil {
		return sent
	}

	out := cloneConnectionParams(sent)
	for _, k := range []string{"dsn", "url"} {
		s, sok := out[k].(string)
		st, stok := stored[k].(string)
		if sok && stok {
			out[k] = unmaskDSN(s, st)
		}
	}

	storedAuth := make(map[string]any)
	for k, v := range authParams(stored) {
		storedAuth[strings.ToLower(k)] = v
	}
	for k, v := range authParams(out) {
		lk := strings.ToLower(k)
		if v != maskedCredential || !connectionSecretAuthParams[lk] {
			continue
		}
		if st, ok := storedAuth[lk]; ok {
			authParams(out)[k] = st
		}
	}

	return out
}

// cloneConnectionParams copies params deep enough to change a DSN, a URL or
// an auth param without touching the original.
func cloneConnectionParams(pp map[string]any) map[string]any {
	out := make(map[string]any, len(pp))
	for k, v := range pp {
		out[k] = v
	}

	auth, ok := pp["auth"].(map[string]any)
	if !ok {
		return out
	}
	authDup := make(map[string]any, len(auth))
	for k, v := range auth {
		authDup[k] = v
	}
	if params, ok := auth["params"].(map[string]any); ok {
		paramsDup := make(map[string]any, len(params))
		for k, v := range params {
			paramsDup[k] = v
		}
		authDup["params"] = paramsDup
	}
	out["auth"] = authDup
	return out
}

// authParams is the auth params map of a connection's params, or nil.
func authParams(pp map[string]any) map[string]any {
	auth, _ := pp["auth"].(map[string]any)
	params, _ := auth["params"].(map[string]any)
	return params
}

// maskDSN hides the password in front of a DSN's host and the value of every
// credential it passes as key=value.
func maskDSN(dsn string) string {
	if m := dsnUserinfo.FindStringSubmatchIndex(dsn); m != nil && m[7] > m[6] {
		dsn = dsn[:m[6]] + dsnMask + dsn[m[7]:]
	}

	return dsnSecretParam.ReplaceAllStringFunc(dsn, func(s string) string {
		sm := dsnSecretParam.FindStringSubmatch(s)
		if sm[3] == "" || sm[3] == "''" {
			return s
		}
		return sm[1] + sm[2] + "=" + dsnMask
	})
}

// unmaskDSN puts stored's password and key=value credentials back wherever
// sent carries dsnMask in their place.
func unmaskDSN(sent, stored string) string {
	if m := dsnUserinfo.FindStringSubmatchIndex(sent); m != nil && sent[m[6]:m[7]] == dsnMask {
		if sm := dsnUserinfo.FindStringSubmatch(stored); sm != nil {
			sent = sent[:m[6]] + sm[3] + sent[m[7]:]
		}
	}

	storedVals := make(map[string]string)
	for _, sm := range dsnSecretParam.FindAllStringSubmatch(stored, -1) {
		if k := strings.ToLower(sm[2]); storedVals[k] == "" {
			storedVals[k] = sm[3]
		}
	}

	return dsnSecretParam.ReplaceAllStringFunc(sent, func(s string) string {
		sm := dsnSecretParam.FindStringSubmatch(s)
		if v := storedVals[strings.ToLower(sm[2])]; sm[3] == dsnMask && v != "" {
			return sm[1] + sm[2] + "=" + v
		}
		return s
	})
}
