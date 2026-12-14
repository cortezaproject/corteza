package types

import (
	"testing"

	"github.com/jmoiron/sqlx/types"
	"github.com/stretchr/testify/require"
)

func TestDecode(t *testing.T) {
	type (
		subdst struct {
			S string `kv:"s"`
			B bool   `kv:"b"`

			Bar struct {
				Foo string `kv:"foo"`
			} `kv:"bar"`
		}

		withHandler struct{}

		dst struct {
			S   string  `kv:"s"`
			B   bool    `kv:"b"`
			N   int     `kv:"n"`
			NAS int     `kv:"numAsString"`
			Pi  float32 `kv:"pi"`

			NoKV string

			WH withHandler

			Ptr *string

			Sub subdst `kv:"sub"`

			Map map[string]string `kv:"sub.map"`
			S2I map[string]int    `kv:"sub.s2i"`

			PrefilledString1 string
			PrefilledString2 string
		}
	)

	var (
		ptr = "point-me"

		aux = dst{
			PrefilledString1: "values",
			PrefilledString2: "values",
		}

		kv = SettingsKV{
			"s":           types.JSONText(`"string"`),
			"b":           types.JSONText("true"),
			"n":           types.JSONText("42"),
			"numAsString": types.JSONText(`"84"`),
			"pi":          types.JSONText(`"3.14"`),
			"sub.s":       types.JSONText(`"string"`),
			"sub.b":       types.JSONText("true"),
			"sub.bar":     nil,
			"sub.bar.foo": types.JSONText(`"foobar"`),

			"noKV": types.JSONText(`"NO-SettingsKV-!"`),
			"ptr":  types.JSONText(`"point-me"`),

			"sub.map.foo": types.JSONText(`"foo"`),
			"sub.map.bar": types.JSONText(`"bar"`),
			"sub.map.baz": types.JSONText(`"baz"`),

			"sub.s2i.one": types.JSONText(`1`),
			"sub.s2i.two": types.JSONText(`2`),

			"prefilledString1": nil,
			"prefilledString2": types.JSONText(`""`),
		}

		eq = dst{
			S:   "string",
			B:   true,
			N:   42,
			NAS: 84,
			Pi:  3.14,

			NoKV: "NO-SettingsKV-!",
			Ptr:  &ptr,

			Sub: subdst{
				S: "string",
				B: true,
			},

			Map: map[string]string{
				"foo": "foo",
				"bar": "bar",
				"baz": "baz",
			},

			S2I: map[string]int{
				"one": 1,
				"two": 2,
			},

			PrefilledString1: "",
			PrefilledString2: "",
		}
	)

	// setting this externally (embedded structs)
	eq.Sub.Bar.Foo = "foobar"

	require.NoError(t, DecodeKV(kv, &aux))
	require.Equal(t, eq, aux)
}

type (
	decodeHandlerBase struct {
		Foo decodeHandlerSub
		Bar *decodeHandlerSub
	}

	decodeHandlerSub struct {
		set int
	}
)

func (b *decodeHandlerSub) DecodeKV(kv SettingsKV, prefix string) error {
	b.set++
	return nil
}

var _ KVDecoder = &decodeHandlerSub{}

func TestDecodeHandler(t *testing.T) {
	var (
		kv = SettingsKV{
			// should panic if DecodeKV is not called:
			//   cannot unmarshal number into Go value of type settings.decodeHandlerSub
			"foo": types.JSONText(`1`),
		}

		aux = decodeHandlerBase{
			Foo: decodeHandlerSub{},
			Bar: &decodeHandlerSub{},
		}
	)
	require.NoError(t, DecodeKV(kv, &aux))
	require.NotNil(t, aux.Foo)
	require.NotNil(t, aux.Bar)
	require.Equal(t, 1, aux.Foo.set)
	require.Equal(t, 1, aux.Bar.set)
}

func TestDecodeKV_WithFinalTag(t *testing.T) {
	type (
		dst struct {
			NotFinal struct {
				Foo string
				Sub struct {
					SubFoo int
				}
			}

			IsFinal struct {
				Foo string
				Sub struct {
					SubFoo int
				}
			} `kv:",final"`
		}
	)

	var (
		r   = require.New(t)
		aux = dst{}
		kv  = SettingsKV{
			"notFinal.foo":        types.JSONText(`"42"`),
			"notFinal.sub.subFoo": types.JSONText(`42`),
			"isFinal":             types.JSONText(`{"Foo":"final42","Sub":{"SubFoo":42}}`),
		}
	)

	r.NoError(DecodeKV(kv, &aux))
	r.Equal(aux.NotFinal.Foo, "42")
	r.Equal(aux.NotFinal.Sub.SubFoo, 42)
	r.Equal(aux.IsFinal.Foo, "final42")
	r.Equal(aux.IsFinal.Sub.SubFoo, 42)
}

func TestDecodeKV_SliceReadWhole(t *testing.T) {
	type (
		item struct {
			Name    string `json:"name"`
			Enabled bool   `json:"enabled"`
		}

		dst struct {
			Items []item `kv:"items"`
		}
	)

	var (
		r   = require.New(t)
		aux = dst{}
	)

	r.NoError(DecodeKV(SettingsKV{"items": types.JSONText(`[{"name":"a","enabled":true}]`)}, &aux))
	r.Equal([]item{{Name: "a", Enabled: true}}, aux.Items)

	r.NoError(DecodeKV(SettingsKV{"items": types.JSONText(`[{"name":"b"}]`)}, &aux))
	r.Equal([]item{{Name: "b"}}, aux.Items, "an entry keeps no field from the one stored before it")

	r.NoError(DecodeKV(SettingsKV{"items": types.JSONText(`null`)}, &aux))
	r.Empty(aux.Items, "null empties the list")

	aux.Items = []item{{Name: "kept"}}
	r.NoError(DecodeKV(SettingsKV{"items": types.JSONText(`"not a list"`)}, &aux))
	r.Equal([]item{{Name: "kept"}}, aux.Items, "a value that does not decode leaves the list as it was")
}

func TestDecodeKV_NullClearsEveryKind(t *testing.T) {
	type (
		dst struct {
			On    bool                 `kv:"on"`
			Final struct{ Foo string } `kv:"final,final"`
			Tags  map[string]string    `kv:"tags,final"`
		}
	)

	var (
		r   = require.New(t)
		aux = dst{}
	)

	r.NoError(DecodeKV(SettingsKV{
		"on":    types.JSONText(`true`),
		"final": types.JSONText(`{"Foo":"kept"}`),
		"tags":  types.JSONText(`{"a":"b"}`),
	}, &aux))
	r.True(aux.On)
	r.Equal("kept", aux.Final.Foo)
	r.Equal("b", aux.Tags["a"])

	r.NoError(DecodeKV(SettingsKV{"on": nil, "final": types.JSONText(`null`), "tags": nil}, &aux))
	r.False(aux.On, "a cleared bool reads false")
	r.Empty(aux.Final.Foo, "a cleared final struct reads empty")
	r.Empty(aux.Tags, "a cleared map reads empty")
}

func TestDecodeKV_FinalReadWhole(t *testing.T) {
	type (
		obj struct {
			On    bool   `json:"on,omitempty"`
			Name  string `json:"name,omitempty"`
			Count *int   `json:"count,omitempty"`
		}

		dst struct {
			Obj  obj               `kv:"obj,final"`
			Tags map[string]string `kv:"tags,final"`
			Ptr  *obj              `kv:"ptr,final"`
		}
	)

	var (
		r   = require.New(t)
		aux = dst{}
	)

	r.NoError(DecodeKV(SettingsKV{
		"obj":  types.JSONText(`{"on":true,"name":"a","count":5}`),
		"tags": types.JSONText(`{"a":"1","b":"2"}`),
		"ptr":  types.JSONText(`{"name":"p","count":3}`),
	}, &aux))
	r.True(aux.Obj.On)
	r.Equal("a", aux.Obj.Name)
	r.Equal(5, *aux.Obj.Count)
	r.Equal("p", aux.Ptr.Name)

	r.NoError(DecodeKV(SettingsKV{
		"obj":  types.JSONText(`{}`),
		"tags": types.JSONText(`{"b":"3"}`),
		"ptr":  types.JSONText(`{"on":true}`),
	}, &aux))
	r.Equal(obj{}, aux.Obj, "a key the new object leaves out reads its zero value")
	r.Equal(map[string]string{"b": "3"}, aux.Tags, "a key the new map leaves out is gone")
	r.Equal(&obj{On: true}, aux.Ptr, "a key the new object leaves out reads its zero value")

	aux.Obj = obj{Name: "kept"}
	r.NoError(DecodeKV(SettingsKV{"obj": types.JSONText(`"not an object"`)}, &aux))
	r.Equal(obj{Name: "kept"}, aux.Obj, "a value that does not decode leaves the field as it was")
}

func TestDecodeKV_MessagingAssistantClearedCount(t *testing.T) {
	var (
		r   = require.New(t)
		aux = AppSettings{}
	)

	r.NoError(DecodeKV(SettingsKV{"messaging.assistant": types.JSONText(`{"disabled":false,"agentID":"","runAs":"","contextMessages":5}`)}, &aux))
	r.NotNil(aux.Messaging.Assistant.ContextMessages)
	r.Equal(5, *aux.Messaging.Assistant.ContextMessages)

	r.NoError(DecodeKV(SettingsKV{"messaging.assistant": types.JSONText(`{"disabled":false,"agentID":"","runAs":""}`)}, &aux))
	r.Nil(aux.Messaging.Assistant.ContextMessages, "a cleared count of earlier messages is unset at once")
}
