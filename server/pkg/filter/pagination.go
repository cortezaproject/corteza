package filter

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/ast"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/modern-go/reflect2"
)

type (
	// Paging is a helper struct that should be embedded in filter types
	// to help with the paging
	Paging struct {
		// How many items per fetch do we want
		Limit uint `json:"limit,omitempty"`

		// PeakNextPage bool `json:"peakNextPage,omitempty"`

		// Opaque pointer to 1st item on page
		// read-only
		PageCursor *PagingCursor `json:"cursor,omitempty"`

		// Opaque cursor that points to the first item on the next page
		// read-only
		NextPage *PagingCursor `json:"nextPage,omitempty"`

		// Opaque cursor that points to the first item on the previous page
		// value of {cursor} will be copied here
		// read-only
		PrevPage *PagingCursor `json:"prevPage,omitempty"`

		IncPageNavigation bool `json:"incPageNavigation,omitempty"`
		IncTotal          bool `json:"incTotal,omitempty"`

		PageNavigation []*Page `json:"pageNavigation,omitempty"`
		Total          uint    `json:"total,omitempty"`
	}

	Page struct {
		Page   uint          `json:"page"`
		Count  uint          `json:"items"`
		Cursor *PagingCursor `json:"cursor"`
	}

	PagingCursor struct {
		keys     []string
		kk       [][]string
		values   []interface{}
		modifier []string
		desc     []bool

		// sort in desc order
		ROrder bool

		// use < op instead of >
		LThen bool

		// Arb holds arbitrary per-consumer cursor state encoded as JSON.
		Arb json.RawMessage
	}

	pagingCursorValue struct {
		v interface{}
	}

	// copy of the DAL valueGetter so we don't need a reference to pkg/dal
	valueGetter interface {
		GetValue(string, uint) (any, error)
		CountValues() map[string]uint
	}
)

var (
	ErrIncompatibleSort = fmt.Errorf("sort incompatible with cursor; send empty sort")
	ErrInvalidCursor    = fmt.Errorf("invalid page cursor; send the nextPageCursor or prevPageCursor exactly as a previous page returned it")
)

func NewPaging(limit uint, cursor string) (p Paging, err error) {
	p = Paging{Limit: limit}
	if p.PageCursor, err = parseCursor(cursor); err != nil {
		return
	}

	return
}

func (p *Paging) GetLimit() uint {
	return p.Limit
}

func (p *Paging) Clone() *Paging {
	if p == nil {
		return nil
	}

	return &Paging{
		Limit:             p.Limit,
		PageCursor:        p.PageCursor,
		NextPage:          p.NextPage,
		PrevPage:          p.PrevPage,
		IncPageNavigation: p.IncPageNavigation,
		IncTotal:          p.IncTotal,
		PageNavigation:    p.PageNavigation,
		Total:             p.Total,
	}
}

func (p *PagingCursor) Walk(fn func(string, interface{}, bool)) {
	for i, key := range p.keys {
		fn(key, p.values[i], p.desc[i])
	}
}

func (p *PagingCursor) Set(k string, v interface{}, d bool) {
	p.SetModifier(k, v, d, "", k)
}

func (p *PagingCursor) SetModifier(k string, v interface{}, d bool, m string, kk ...string) {
	v = utcTime(v)

	for i, key := range p.keys {
		if key == k {
			p.values[i] = v
			return
		}
	}

	p.keys = append(p.keys, k)
	p.values = append(p.values, v)
	p.kk = append(p.kk, kk)
	p.modifier = append(p.modifier, m)
	p.desc = append(p.desc, d)
}

// utcTime moves a time value to UTC so it survives the cursor's JSON round trip.
//
// RFC3339 writes a zone offset as hours and minutes only. A zone whose offset
// carries seconds — every LMT zone, and so Go's zero time rendered anywhere
// east or west of Greenwich — comes back shifted by those seconds, and the
// cursor's `column = value` test then never matches the row it was built from.
// That test is what walks a block of rows sharing one value, so losing it makes
// paging skip the whole block ascending and repeat it forever descending.
func utcTime(v interface{}) interface{} {
	switch t := v.(type) {
	case time.Time:
		return t.UTC()
	case *time.Time:
		if t == nil {
			return v
		}
		utc := t.UTC()
		return &utc
	}

	return v
}

func (p *PagingCursor) Keys() []string {
	return p.keys
}

func (p *PagingCursor) Values() []interface{} {
	return p.values
}

func (p *PagingCursor) KK() [][]string {
	return p.kk
}

func (p *PagingCursor) Modifiers() []string {
	return p.modifier
}

func (p *PagingCursor) IsLThen() bool {
	return p.LThen
}

func (p *PagingCursor) Desc() []bool {
	return p.desc
}

func (p *PagingCursor) IsROrder() bool {
	return p.ROrder
}

// Stirng to implement Stringer and to get human-readable representation of the cursor
func (p *PagingCursor) String() string {

	var o = "<"

	if p == nil {
		o += "nil"
	} else {
		for i, key := range p.keys {
			o += fmt.Sprintf("%s: %v", key, p.values[i])
			if p.desc[i] {
				o += " DESC"
			}
			o += ", "
		}

		if p.ROrder {
			o += "[REV"
		} else {
			o += "[FWD"
		}

		if p.LThen {
			o += ",<]"
		} else {
			o += ",>]"
		}
	}

	return o + ">"
}

// MarshalJSON serializes cursor struct as JSON and encodes it as base64 + adds quotes to be treated as JSON string
func (p *PagingCursor) MarshalJSON() ([]byte, error) {
	buf, err := json.Marshal(struct {
		K   []string
		KK  [][]string
		V   []interface{}
		M   []string
		D   []bool
		R   bool
		LT  bool
		Arb json.RawMessage `json:",omitempty"`
	}{
		p.keys,
		p.kk,
		p.values,
		p.modifier,
		p.desc,
		p.ROrder,
		p.LThen,
		p.Arb,
	})

	if err != nil {
		return nil, err
	}

	std := base64.StdEncoding
	dbuf := make([]byte, std.EncodedLen(len(buf)))
	std.Encode(dbuf, buf)

	return append([]byte{'"'}, append(dbuf, '"')...), nil
}

func (p *PagingCursor) Encode() string {
	b, _ := p.MarshalJSON()
	return string(b)
}

func (p *PagingCursor) UnmarshalJSON(in []byte) error {
	var (
		aux struct {
			K   []string
			KK  [][]string
			V   []pagingCursorValue
			M   []string
			D   []bool
			R   bool
			LT  bool
			Arb json.RawMessage `json:",omitempty"`
		}

		err error
	)

	if len(in) == 0 {
		return ErrInvalidCursor
	}

	// Decode the the string if it's not a JSON
	if in[0] != byte('{') {
		s := string(in)
		if len(s) >= 2 && s[0] == '"' {
			s = s[1 : len(s)-1]
		}
		in, err = base64.StdEncoding.DecodeString(s)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidCursor, err)
		}
	}

	if err = json.Unmarshal(in, &aux); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidCursor, err)
	}

	// Every key carries a direction, a value, its columns and its modifier; a
	// cursor whose lists disagree was not made here, and reading it past the
	// shortest list would panic.
	n := len(aux.K)
	if len(aux.D) != n || len(aux.V) != n || len(aux.KK) != n || len(aux.M) != n {
		return ErrInvalidCursor
	}

	for i := range aux.K {
		if !knownModifier(aux.M[i], aux.KK[i]) {
			return ErrInvalidCursor
		}
	}

	p.keys = aux.K
	p.kk = aux.KK
	p.modifier = aux.M
	p.desc = aux.D
	p.ROrder = aux.R
	p.LThen = aux.LT
	p.Arb = aux.Arb

	// json.Unmarshal treats uint64 in values ([]interface{}) as float64 and we don't like that.
	p.values = make([]interface{}, len(aux.V))
	for i, v := range aux.V {
		p.values[i] = v.v
	}

	return nil
}

// SetArb encodes v as JSON and stores it in the cursor's Arb field.
func (p *PagingCursor) SetArb(v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	p.Arb = raw
	return nil
}

// GetArb decodes the cursor's Arb field into v. No-op when Arb is empty.
func (p *PagingCursor) GetArb(v any) error {
	if len(p.Arb) == 0 {
		return nil
	}
	return json.Unmarshal(p.Arb, v)
}

func (p *PagingCursor) Decode(cursor string) error {
	b, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return err
	}

	err = p.UnmarshalJSON(b)
	if err != nil {
		return err
	}

	return err
}

// knownModifier reports whether a cursor key's modifier is one a sort can
// carry, with the columns it reads
func knownModifier(m string, kk []string) bool {
	switch strings.ToLower(m) {
	case "":
		return true
	case COALESCE:
		return len(kk) > 0
	case ISNULL:
		return len(kk) == 1
	}

	return false
}

// Sort returns:
//   - sort if cursor is nil
//   - sort from cursor when sort is empty
//   - sort when the cursor was made for it
//   - error if sort & cursor are incompatible
//
// A cursor made for a sort holds the sort's keys, in its order and direction,
// with their modifiers and columns, followed by the primaries the sort lacks:
// the keys a list appends to every sort, in the order it appends them.
func (p *PagingCursor) Sort(sort SortExprSet, primaries ...string) (SortExprSet, error) {
	if p == nil {
		return sort, nil
	}

	if len(p.desc) != len(p.keys) || len(p.kk) != len(p.keys) || len(p.modifier) != len(p.keys) {
		return nil, ErrInvalidCursor
	}

	if len(sort) == 0 {
		// sort empty, create it from cursor
		for k := range p.keys {
			sort = append(sort, &SortExpr{
				Column:     p.keys[k],
				columns:    p.kk[k],
				modifier:   p.modifier[k],
				Descending: p.desc[k],
			})
		}
		return sort, nil
	}

	want := sort.Columns()
	for _, pk := range primaries {
		if !slices.Contains(want, pk) {
			want = append(want, pk)
		}
	}

	if !slices.Equal(p.keys, want) {
		return nil, ErrIncompatibleSort
	}

	for k := range p.keys {
		if k >= len(sort) {
			// an appended primary is the plain column
			if p.modifier[k] != "" || !(len(p.kk[k]) == 0 || slices.Equal(p.kk[k], p.keys[k:k+1])) {
				return nil, ErrIncompatibleSort
			}
			continue
		}

		if p.desc[k] != sort[k].Descending {
			return nil, ErrIncompatibleSort
		}

		switch {
		case p.modifier[k] == "":
			// a plain key, built by a list that sorts on the column alone
			if !(len(p.kk[k]) == 0 || slices.Equal(p.kk[k], p.keys[k:k+1])) {
				return nil, ErrIncompatibleSort
			}

		case !strings.EqualFold(p.modifier[k], sort[k].Modifier()) || !slices.Equal(p.kk[k], sort[k].Columns()):
			return nil, ErrIncompatibleSort
		}
	}

	return sort, nil
}

// ToAST converts the given PagingCursor to a corresponding AST tree
//
// The method should be used as the base for generating filtering expressions
// when working with databases, DAL reports, ...
//
// @todo discuss this one
func (cur *PagingCursor) ToAST(identLookup func(i string) (string, error), castFn func(i string, val any) (expr.TypedValue, error)) (out *ast.ASTNode, err error) {
	var (
		cc = cur.Keys()
		vv = cur.Values()

		value expr.TypedValue
		ident string

		ltOp = map[bool]string{
			true:  "lt",
			false: "gt",
		}

		// constant truth, spelled as a comparison; the expression runners
		// have no boolean literal in common
		boolNode = func(b bool) *ast.ASTNode {
			one := func() *ast.ASTNode { return &ast.ASTNode{Value: ast.MakeValueOf("Integer", 1)} }
			other := one()
			if !b {
				other = &ast.ASTNode{Value: ast.MakeValueOf("Integer", 0)}
			}
			return &ast.ASTNode{Ref: "eq", Args: ast.ASTNodeSet{one(), other}}
		}

		// nullNode tests the field for NULL (or NOT NULL)
		nullNode = func(ident string, isNull bool) *ast.ASTNode {
			ref := "nnull"
			if isNull {
				ref = "null"
			}
			return &ast.ASTNode{Ref: ref, Args: ast.ASTNodeSet{{Symbol: ident}}}
		}

		// cmpNode compares a field that is not NULL to a value that is not
		// NULL; with a NULL value no row compares
		cmpNode = func(op, ident string, v any, value expr.TypedValue) *ast.ASTNode {
			if reflect2.IsNil(v) {
				return boolNode(false)
			}
			return &ast.ASTNode{Ref: "and", Args: ast.ASTNodeSet{
				nullNode(ident, false),
				{Ref: op, Args: ast.ASTNodeSet{{Symbol: ident}, {Value: ast.WrapValue(value)}}},
			}}
		}

		group = func(n *ast.ASTNode) *ast.ASTNode {
			return &ast.ASTNode{Ref: "group", Args: ast.ASTNodeSet{n}}
		}
	)

	if len(cc) == 0 {
		return
	}

	// going from the last key/column to the 1st one, the same shape the SQL
	// cursor condition has:
	//   ((field IS [NOT] NULL AND value is [not] null) OR field < value)
	//   OR (((field IS NULL AND value is null) OR field = value) AND <next key>)
	for i := len(cc) - 1; i >= 0; i-- {
		if identLookup != nil {
			// Get the key context so we know how to format fields and format typecasts
			ident, err = identLookup(cc[i])
			if err != nil {
				return
			}
		} else {
			ident = cc[i]
		}

		if castFn == nil {
			value, err = expr.Typify(vv[i])
		} else {
			value, err = castFn(cc[i], vv[i])
		}
		if err != nil {
			return
		}

		// We need to cut off the values that are before the cursor (when ascending)
		// and vice-versa for descending.
		lt := cur.Desc()[i]
		if cur.IsROrder() {
			lt = !lt
		}

		valueNull := reflect2.IsNil(vv[i])

		// NULL sorts first: before the cursor a NULL field passes a value,
		// after it a set field passes a NULL value
		base := group(&ast.ASTNode{Ref: "or", Args: ast.ASTNodeSet{
			group(&ast.ASTNode{Ref: "and", Args: ast.ASTNodeSet{
				nullNode(ident, lt),
				boolNode(valueNull != lt),
			}}),
			group(cmpNode(ltOp[lt], ident, vv[i], value)),
		}})

		if out == nil {
			out = base
			continue
		}

		equal := group(&ast.ASTNode{Ref: "or", Args: ast.ASTNodeSet{
			group(&ast.ASTNode{Ref: "and", Args: ast.ASTNodeSet{
				nullNode(ident, true),
				boolNode(valueNull),
			}}),
			group(cmpNode("eq", ident, vv[i], value)),
		}})

		out = group(&ast.ASTNode{Ref: "or", Args: ast.ASTNodeSet{
			base,
			group(&ast.ASTNode{Ref: "and", Args: ast.ASTNodeSet{equal, out}}),
		}})
	}

	return
}

// PagingCursorFrom constructs a new paging cursor for the given valueGetter
func PagingCursorFrom(ss SortExprSet, v valueGetter, primaries ...string) (_ *PagingCursor, err error) {
	var (
		cur     = &PagingCursor{LThen: ss.Reversed()}
		pkUsed  = make(map[string]bool)
		pkIndex = make(map[string]bool)

		value any
	)

	// Index all of the primary keys for easier code
	for _, a := range primaries {
		pkIndex[a] = true
	}

	if len(pkIndex) == 0 {
		err = fmt.Errorf("can not construct cursor without primary key attributes")
		return
	}

	for _, s := range ss {
		if ok := pkIndex[s.Column]; ok {
			pkUsed[s.Column] = true
		}

		// @todo multi values?
		value, err = v.GetValue(s.Column, 0)
		if err != nil {
			return
		}

		cur.Set(s.Column, value, s.Descending)
	}

	// Make sure the rest of the unused primary keys are applied
	if len(pkUsed) != len(pkIndex) {
		for _, ident := range primaries {
			if _, ok := pkUsed[ident]; ok {
				continue
			}

			value, err = v.GetValue(ident, 0)
			if err != nil {
				return
			}

			cur.Set(ident, value, false)
		}
	}

	return cur, nil
}

func parseCursor(in string) (p *PagingCursor, err error) {
	if len(in) == 0 {
		return nil, nil
	}

	var buf []byte
	if buf, err = base64.StdEncoding.DecodeString(in); err != nil {
		return nil, fmt.Errorf("could not decode cursor: %w: %v", ErrInvalidCursor, err)
	}

	p = &PagingCursor{}
	if err = p.UnmarshalJSON(buf); err != nil {
		return nil, fmt.Errorf("could not decode cursor: %w", err)
	}

	return p, nil
}

// Making sure uint64 other int* values are properly unmarshaled
func (v *pagingCursorValue) UnmarshalJSON(in []byte) (err error) {
	var (
		u uint64
		i int64
	)

	if string(in) == "null" {
		// if we do not do this we risk conversion to int(0)
		v.v = nil
		return
	}

	if err = json.Unmarshal(in, &u); err == nil {
		// handle big integers properly
		v.v = u
		return
	}

	if err = json.Unmarshal(in, &i); err == nil {
		v.v = i
		return
	}

	return json.Unmarshal(in, &v.v)
}
