package envoy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"gopkg.in/yaml.v3"
)

// A TAQ's steps, triggers and paths are written to YAML under the names the
// API gives them, and read back through the same JSON decoding the store uses.

// taqPartIDs are the keys of a step, trigger or path that hold an ID
var taqPartIDs = map[string]bool{"stepid": true, "triggerid": true, "parentid": true, "childid": true}

func (e YamlEncoder) encodeNgAutomationStepsC(ctx context.Context, p envoyx.EncodeParams, tt envoyx.Traverser, n *envoyx.Node, res *types.NgAutomation, steps types.NgAutomationStepSet) (any, error) {
	return encodeTAQPart(steps)
}

func (e YamlEncoder) encodeNgAutomationTriggersC(ctx context.Context, p envoyx.EncodeParams, tt envoyx.Traverser, n *envoyx.Node, res *types.NgAutomation, triggers types.NgAutomationTriggerSet) (any, error) {
	return encodeTAQPart(triggers)
}

func (e YamlEncoder) encodeNgAutomationPathsC(ctx context.Context, p envoyx.EncodeParams, tt envoyx.Traverser, n *envoyx.Node, res *types.NgAutomation, paths types.NgAutomationPathSet) (any, error) {
	return encodeTAQPart(paths)
}

// encodeTAQPart gives a part of a TAQ the shape its JSON has
func encodeTAQPart(part any) (out any, err error) {
	raw, err := json.Marshal(part)
	if err != nil {
		return nil, err
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err = dec.Decode(&out); err != nil {
		return nil, err
	}
	return plainNumbers(out), nil
}

// plainNumbers turns the numbers of a decoded JSON value into ones YAML
// writes as numbers
func plainNumbers(v any) any {
	switch c := v.(type) {
	case json.Number:
		if i, err := c.Int64(); err == nil {
			return i
		}
		if f, err := c.Float64(); err == nil {
			return f
		}
		return c.String()
	case map[string]any:
		for k, e := range c {
			c[k] = plainNumbers(e)
		}
	case []any:
		for i, e := range c {
			c[i] = plainNumbers(e)
		}
	}
	return v
}

// decodeTAQPart reads a list of steps, triggers or paths. An ID may be a
// number or text, and idKey also answers to a plain "id".
func decodeTAQPart(n *yaml.Node, idKey string, target any) error {
	var raw any
	if err := n.Decode(&raw); err != nil {
		return err
	}

	list, ok := jsonKeys(raw).([]any)
	if raw != nil && !ok {
		return fmt.Errorf("expecting a list")
	}
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for k, v := range m {
			lk := strings.ToLower(k)
			if lk == "id" && idKey != "" {
				delete(m, k)
				k, lk = idKey, strings.ToLower(idKey)
				m[k] = v
			}
			if taqPartIDs[lk] {
				switch v.(type) {
				case string:
				default:
					m[k] = fmt.Sprint(v)
				}
			}
		}
	}

	bb, err := json.Marshal(list)
	if err != nil {
		return err
	}
	return json.Unmarshal(bb, target)
}

// jsonKeys gives every map of a decoded YAML value text keys
func jsonKeys(v any) any {
	switch c := v.(type) {
	case map[any]any:
		out := make(map[string]any, len(c))
		for k, e := range c {
			out[fmt.Sprint(k)] = jsonKeys(e)
		}
		return out
	case map[string]any:
		for k, e := range c {
			c[k] = jsonKeys(e)
		}
	case []any:
		for i, e := range c {
			c[i] = jsonKeys(e)
		}
	}
	return v
}
