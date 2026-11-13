package automation

import (
	"bufio"
	"context"

	. "github.com/crusttech/human/server/pkg/expr"
)

type (
	// iterates from start to stop by step; through includes stop
	sequenceIterator struct {
		counter, cFirst, cLast, cStep int64
		through                       bool
	}
)

func (i *sequenceIterator) More(context.Context, *Vars) (bool, error) {
	return i.more(), nil
}

func (i *sequenceIterator) more() bool {
	sign := signOf(i.cStep)
	if i.through {
		return i.counter*sign <= i.cLast*sign
	}
	return i.counter*sign < i.cLast*sign
}

func (i *sequenceIterator) Start(context.Context, *Vars) error { return nil }

func (i *sequenceIterator) Next(context.Context, *Vars) (*Vars, error) {
	out := &Vars{}
	out.Set("counter", i.counter)
	out.Set("isFirst", i.counter == i.cFirst)
	i.counter = i.counter + i.cStep
	out.Set("isLast", !i.more())
	return out, nil
}

type (
	// iterates from start to stop by step
	conditionIterator struct {
		expr Evaluable
	}
)

func (i *conditionIterator) More(ctx context.Context, scope *Vars) (bool, error) {
	return i.expr.Test(ctx, scope)
}

func (i *conditionIterator) Start(context.Context, *Vars) error { return nil }

func (i *conditionIterator) Next(context.Context, *Vars) (*Vars, error) {
	return &Vars{}, nil
}

type (
	// iterates from start to stop by step
	collectionIterator struct {
		ptr int
		set []TypedValue
	}
)

func (i *collectionIterator) More(context.Context, *Vars) (bool, error) {
	return i.ptr < len(i.set), nil
}

func (i *collectionIterator) Start(context.Context, *Vars) error { i.ptr = 0; return nil }

func (i *collectionIterator) Next(context.Context, *Vars) (out *Vars, err error) {
	out = &Vars{}
	out.Set("item", i.set[i.ptr])
	i.ptr++
	return out, nil
}

type (
	// iterates from start to stop by step
	lineIterator struct {
		s *bufio.Scanner
	}
)

func (i *lineIterator) More(context.Context, *Vars) (bool, error) {
	return i.s.Scan(), nil
}

func (i *lineIterator) Start(context.Context, *Vars) error {
	return nil
}

func (i *lineIterator) Next(context.Context, *Vars) (*Vars, error) {
	if err := i.s.Err(); err != nil {
		return nil, err
	}

	out := &Vars{}
	out.Set("line", i.s.Text())
	return out, nil
}
