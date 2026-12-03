package types

import "strings"

// dmlSecretAuthParams are the auth params of a REST connection that hold a
// credential, lower-cased as the DAL reads them.
var dmlSecretAuthParams = map[string]bool{
	"password":     true,
	"token":        true,
	"apikey":       true,
	"clientsecret": true,
	"private_key":  true,
}

// Masked is the connection as a caller reads it: the password of its DSN or
// URL and every secret of its auth params masked.
func (r DmlConnection) Masked() *DmlConnection {
	dup := r.Clone()
	pp := dup.Params.Params
	if pp == nil {
		return dup
	}

	for _, k := range []string{"dsn", "url"} {
		if v, ok := pp[k].(string); ok {
			pp[k] = maskDSN(v)
		}
	}

	if auth, ok := pp["auth"].(map[string]any); ok {
		authDup := make(map[string]any, len(auth))
		for k, v := range auth {
			authDup[k] = v
		}
		if params, ok := auth["params"].(map[string]any); ok {
			paramsDup := make(map[string]any, len(params))
			for k, v := range params {
				if dmlSecretAuthParams[strings.ToLower(k)] {
					v = maskedCredential
				}
				paramsDup[k] = v
			}
			authDup["params"] = paramsDup
		}
		pp["auth"] = authDup
	}

	return dup
}
