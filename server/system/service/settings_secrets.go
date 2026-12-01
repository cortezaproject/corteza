package service

import (
	"encoding/json"
	"strings"

	"github.com/crusttech/human/server/system/types"
)

// SecretSettingPlaceholder stands in for the value of a secret setting in
// every API read; written back, it changes nothing
const SecretSettingPlaceholder = "•••••• (set, hidden)"

// IsSecretSetting is whether the setting holds a credential: a sign-in
// provider's client secret, the SAML private key, a connector OAuth app's
// client secret
func IsSecretSetting(name string) bool {
	return strings.HasSuffix(name, ".secret") ||
		strings.HasSuffix(name, ".client-secret") ||
		name == "auth.external.saml.key"
}

// MaskSecretSettings returns the settings with every secret one that holds a
// value replaced by SecretSettingPlaceholder; the originals are not changed
func MaskSecretSettings(vv ...*types.SettingValue) types.SettingValueSet {
	out := make(types.SettingValueSet, 0, len(vv))
	for _, v := range vv {
		if v == nil || !IsSecretSetting(v.Name) || isEmptySettingValue(v) {
			out = append(out, v)
			continue
		}

		c := *v
		c.Value, _ = json.Marshal(SecretSettingPlaceholder)
		out = append(out, &c)
	}

	return out
}

// withoutPlaceholders drops secret settings written back as their placeholder
func withoutPlaceholders(vv types.SettingValueSet) types.SettingValueSet {
	out := vv[:0:0]
	for _, v := range vv {
		if v != nil && IsSecretSetting(v.Name) {
			var s string
			if json.Unmarshal(v.Value, &s) == nil && s == SecretSettingPlaceholder {
				continue
			}
		}
		out = append(out, v)
	}

	return out
}

func isEmptySettingValue(v *types.SettingValue) bool {
	var s string
	if len(v.Value) == 0 || string(v.Value) == "null" {
		return true
	}
	return json.Unmarshal(v.Value, &s) == nil && s == ""
}
