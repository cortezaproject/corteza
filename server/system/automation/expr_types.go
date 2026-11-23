package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
)

type (
	renderedDocument struct {
		Document io.Reader
		Name     string
		Type     string
	}
)

// AttachmentContent is the rendered document as an email attachment.
func (d *renderedDocument) AttachmentContent() (io.Reader, string, string) {
	return d.content(), d.Name, d.Type
}

// content is the document's reader rewound to its start, so the same document
// can be read whole more than once (attached to every email a loop sends). A
// reader that cannot seek is read into memory once and kept as one that can.
func (d *renderedDocument) content() io.Reader {
	if d.Document == nil {
		return nil
	}

	s, ok := d.Document.(io.Seeker)
	if !ok {
		raw, err := io.ReadAll(d.Document)
		if err != nil {
			return bytes.NewReader(nil)
		}
		r := bytes.NewReader(raw)
		d.Document, s = r, r
	}

	if _, err := s.Seek(0, io.SeekStart); err != nil {
		return bytes.NewReader(nil)
	}
	return d.Document
}

func CastToUser(val interface{}) (out *types.User, err error) {
	switch val := val.(type) {
	case expr.Iterator:
		out = &types.User{}
		return out, val.Each(func(k string, v expr.TypedValue) error {
			return assignToUser(out, k, v)
		})
	}

	switch val := expr.UntypedValue(val).(type) {
	case *types.User:
		if val == nil {
			val = &types.User{}
		}
		return val, nil
	case map[string]interface{}:
		out = &types.User{}
		m, _ := json.Marshal(val)
		_ = json.Unmarshal(m, out)
		return out, nil
	case nil:
		return &types.User{}, nil
	default:
		return nil, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

func CastToRole(val interface{}) (out *types.Role, err error) {
	switch val := val.(type) {
	case expr.Iterator:
		out = &types.Role{}
		return out, val.Each(func(k string, v expr.TypedValue) error {
			return assignToRole(out, k, v)
		})
	}

	switch val := expr.UntypedValue(val).(type) {
	case *types.Role:
		if val == nil {
			val = &types.Role{}
		}
		return val, nil
	case map[string]interface{}:
		out = &types.Role{}
		m, _ := json.Marshal(val)
		_ = json.Unmarshal(m, out)
		return out, nil
	case nil:
		return &types.Role{}, nil
	default:
		return nil, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}
func CastToReminder(val interface{}) (out *types.Reminder, err error) {
	switch val := val.(type) {
	case expr.Iterator:
		out = &types.Reminder{}
		return out, val.Each(func(k string, v expr.TypedValue) error {
			return assignToReminder(out, k, v)
		})
	}

	switch val := expr.UntypedValue(val).(type) {
	case *types.Reminder:
		return val, nil
	case map[string]interface{}:
		out = &types.Reminder{}
		// m, _ := json.Marshal(val)
		// _ = json.Unmarshal(m, out)
		for k, v := range val {
			if err = assignToReminder(out, k, v); err != nil {
				return nil, err
			}
		}
		return out, nil
	case nil:
		return &types.Reminder{}, nil
	default:
		return nil, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

func CastToTemplate(val interface{}) (out *types.Template, err error) {
	switch val := val.(type) {
	case expr.Iterator:
		out = &types.Template{}
		return out, val.Each(func(k string, v expr.TypedValue) error {
			return assignToTemplate(out, k, v)
		})
	}

	switch val := expr.UntypedValue(val).(type) {
	case *types.Template:
		if val == nil {
			val = &types.Template{}
		}
		return val, nil
	case map[string]interface{}:
		out = &types.Template{}
		m, _ := json.Marshal(val)
		_ = json.Unmarshal(m, out)
		return out, nil
	case nil:
		return &types.Template{}, nil
	default:
		return nil, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

func CastToTemplateMeta(val interface{}) (out types.TemplateMeta, err error) {
	switch val := val.(type) {
	case expr.Iterator:
		out = types.TemplateMeta{}
		return out, val.Each(func(k string, v expr.TypedValue) error {
			return assignToTemplateMeta(&out, k, v)
		})
	}

	switch val := expr.UntypedValue(val).(type) {
	case types.TemplateMeta:
		return val, nil
	case map[string]interface{}:
		out = types.TemplateMeta{}
		m, _ := json.Marshal(val)
		_ = json.Unmarshal(m, &out)
		return out, nil
	case nil:
		return types.TemplateMeta{}, nil
	default:
		return types.TemplateMeta{}, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

var _ expr.DeepFieldAssigner = &Template{}

// AssignFieldValue implements expr.DeepFieldAssigner
//
// Meta is a value struct; assigning to its fields through the generated
// selector would modify a copy, so we reroute it to the template's own meta
func (t *Template) AssignFieldValue(p expr.Pather, val expr.TypedValue) (err error) {
	t.mux.Lock()
	defer t.mux.Unlock()

	if p.Get() != "meta" || p.IsLast() {
		return assignToTemplate(t.value, p.Get(), val)
	}

	if err = p.Next(); err != nil {
		return
	}

	return assignToTemplateMeta(&t.value.Meta, p.Get(), val)
}

func CastToAgent(val interface{}) (out *types.Agent, err error) {
	switch val := val.(type) {
	case expr.Iterator:
		out = &types.Agent{}
		return out, val.Each(func(k string, v expr.TypedValue) error {
			return assignToAgent(out, k, v)
		})
	}

	switch val := expr.UntypedValue(val).(type) {
	case *types.Agent:
		if val == nil {
			val = &types.Agent{}
		}
		return val, nil
	case map[string]interface{}:
		out = &types.Agent{}
		m, _ := json.Marshal(val)
		_ = json.Unmarshal(m, out)
		return out, nil
	case nil:
		return &types.Agent{}, nil
	default:
		return nil, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

func CastToAgentMeta(val interface{}) (out types.AgentMeta, err error) {
	switch val := val.(type) {
	case expr.Iterator:
		out = types.AgentMeta{}
		return out, val.Each(func(k string, v expr.TypedValue) error {
			return assignToAgentMeta(&out, k, v)
		})
	}

	switch val := expr.UntypedValue(val).(type) {
	case types.AgentMeta:
		return val, nil
	case map[string]interface{}:
		out = types.AgentMeta{}
		m, _ := json.Marshal(val)
		_ = json.Unmarshal(m, &out)
		return out, nil
	case nil:
		return types.AgentMeta{}, nil
	default:
		return types.AgentMeta{}, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

// SelectGVal implements gval's Selector for *types.Agent.
//
// The generated selector hands "meta" to gval as a plain struct, which gval can
// only read by Go field name; a typed value lets an expression reach
// agent.meta.short the way the field is documented.
func (t *Agent) SelectGVal(_ context.Context, k string) (interface{}, error) {
	t.mux.RLock()
	defer t.mux.RUnlock()

	if t.value != nil && k == "meta" {
		return NewAgentMeta(t.value.Meta)
	}

	return agentGValSelector(t.value, k)
}

// SelectGVal implements gval's Selector for *types.Template, so an expression
// reaches template.meta.short through a typed value rather than a plain struct.
func (t *Template) SelectGVal(_ context.Context, k string) (interface{}, error) {
	t.mux.RLock()
	defer t.mux.RUnlock()

	if t.value != nil && k == "meta" {
		return NewTemplateMeta(t.value.Meta)
	}

	return templateGValSelector(t.value, k)
}

var _ expr.DeepFieldAssigner = &Agent{}

// AssignFieldValue implements expr.DeepFieldAssigner
//
// Meta is a value struct; assigning to its fields through the generated
// selector would modify a copy, so we reroute it to the agent's own meta
func (t *Agent) AssignFieldValue(p expr.Pather, val expr.TypedValue) (err error) {
	t.mux.Lock()
	defer t.mux.Unlock()

	if p.Get() != "meta" || p.IsLast() {
		return assignToAgent(t.value, p.Get(), val)
	}

	if err = p.Next(); err != nil {
		return
	}

	return assignToAgentMeta(&t.value.Meta, p.Get(), val)
}

func CastToRenderedDocument(val interface{}) (out *renderedDocument, err error) {
	switch val := val.(type) {
	case expr.Iterator:
		out = &renderedDocument{}
		return out, val.Each(func(k string, v expr.TypedValue) error {
			return assignToRenderedDocument(out, k, v)
		})
	}

	switch val := expr.UntypedValue(val).(type) {
	case *renderedDocument:
		return val, nil
	default:
		return nil, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

func CastToDocumentType(val interface{}) (out types.DocumentType, err error) {
	switch val := val.(type) {
	case string:
		return types.DocumentType(val), nil
	case *expr.String:
		return types.DocumentType(val.GetValue()), nil
	default:
		return "", fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

func CastToRenderOptions(val interface{}) (out map[string]string, err error) {
	switch val := expr.UntypedValue(val).(type) {
	case map[string]string:
		return val, nil
	case nil:
		return make(map[string]string), nil
	default:
		out, err = cast.ToStringMapStringE(val)
		if err != nil {
			return nil, fmt.Errorf("unable to cast type %T to %T", val, out)
		}
		return out, nil
	}
}

func (t *RenderOptions) AssignFieldValue(key string, val expr.TypedValue) error {
	if t.value == nil {
		t.value = make(map[string]string)
	}

	str, err := cast.ToStringE(expr.UntypedValue(val))
	t.value[key] = str
	return err
}

func CastToQueueMessage(val interface{}) (out *types.QueueMessage, err error) {
	switch val := val.(type) {
	case expr.Iterator:
		out = &types.QueueMessage{}
		return out, val.Each(func(k string, v expr.TypedValue) error {
			return assignToQueueMessage(out, k, v)
		})
	}

	switch val := expr.UntypedValue(val).(type) {
	case *types.QueueMessage:
		return val, nil
	case nil:
		return &types.QueueMessage{}, nil
	default:
		return &types.QueueMessage{}, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

func (doc renderedDocument) String() string {
	aux, _ := ioutil.ReadAll((&doc).content())
	return string(aux)
}

func CastToRbacResource(val interface{}) (out rbac.Resource, err error) {
	switch val := expr.UntypedValue(val).(type) {
	case rbac.Resource:
		return val, nil
	case RbacResource:
		return val.value, nil
	case string:
		return rbac.NewResource(val), nil
	default:
		return nil, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

func CastToAction(val interface{}) (out *actionlog.Action, err error) {
	switch val := expr.UntypedValue(val).(type) {
	case *actionlog.Action:
		return val, nil
	default:
		return nil, fmt.Errorf("unable to cast type %T to %T", val, out)
	}
}

func (v *Action) Clone() (expr.TypedValue, error) {
	aux := *v.value
	return NewAction(&aux)
}

func (v *DocumentType) Clone() (expr.TypedValue, error) {
	return NewDocumentType(v.value)
}

func (v *QueueMessage) Clone() (expr.TypedValue, error) {
	aux := *v.value
	return NewQueueMessage(&aux)
}

func (v *RbacResource) Clone() (expr.TypedValue, error) {
	return NewRbacResource(v.value)
}

func (v *RenderOptions) Clone() (expr.TypedValue, error) {
	aux := make(map[string]string)
	for k, v := range v.value {
		aux[k] = v
	}

	return NewRenderOptions(aux)
}

func (v *RenderedDocument) Clone() (expr.TypedValue, error) {
	aux := *v.value
	return NewRenderedDocument(&aux)
}

func (v *Reminder) Clone() (expr.TypedValue, error) {
	if v.value == nil {
		return NewReminder(nil)
	}
	aux := *v.value
	return NewReminder(&aux)
}

func (v *Agent) Clone() (expr.TypedValue, error) {
	aux := v.value.Clone()
	return NewAgent(aux)
}

func (v *AgentMeta) Clone() (expr.TypedValue, error) {
	return NewAgentMeta(v.value)
}

func (v *Role) Clone() (expr.TypedValue, error) {
	aux := v.value.Clone()
	return NewRole(aux)
}

func (v *Template) Clone() (expr.TypedValue, error) {
	aux := v.value.Clone()
	return NewTemplate(aux)
}

func (v *TemplateMeta) Clone() (expr.TypedValue, error) {
	return NewTemplateMeta(v.value)
}

func (v *User) Clone() (expr.TypedValue, error) {
	aux := v.value.Clone()
	return NewUser(aux)
}
