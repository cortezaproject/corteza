package automation

import (
	"context"
	"fmt"
	"strconv"
	"time"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/types"

	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/wfexec"
	"github.com/spf13/cast"
)

type (
	constructSvc interface {
		AddFunctions(ff ...atypes.ConstructFunction)
		AddTriggers(tt ...atypes.ConstructTrigger)
	}

	typeRegistry interface {
		Type(ref string) expr.Type
	}

	ngRecordsHandler struct {
		reg  constructSvc
		tReg typeRegistry
		ns   namespaceService
		mod  moduleService
		rec  recordService
		att  attachmentService
	}
)

func NgRecordsHandler(reg constructSvc, tReg typeRegistry, ns namespaceService, mod moduleService, rec recordService, att attachmentService) *ngRecordsHandler {
	h := &ngRecordsHandler{
		reg:  reg,
		tReg: tReg,
		ns:   ns,
		mod:  mod,
		rec:  rec,
		att:  att,
	}

	h.register()
	return h
}

func (h ngRecordsHandler) register() {
	h.reg.AddFunctions(
		h.Lookup(),
		h.Create(),
		h.Each(),
		h.Delete(),
		h.First(),
		h.Last(),
		h.Update(),
		h.Clone(),
		h.AttachFile(),
	)
}

func (h ngRecordsHandler) Lookup() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "composeRecordsLookup",
		Kind:   "function",
		Groups: []string{"Records"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Find Record",
			Description: "Lookup record by ID",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "search"},
		},

		Labels: map[string]string{"compose": "step,workflow", "record": "step,workflow"},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "namespace",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeNamespace"}, Required: true,
			},
			{
				ArgumentName: "module",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeModule"}, Required: true,
				Meta: &atypes.ParamMeta{
					Label:       "Module to set record type",
					Description: "Even with unique record ID across all modules, module needs to be known\nbefore doing any record operations. Mainly because records of different\nmodules can be located in different stores.",
				},
			},
			{
				ArgumentName: "record",
				Name:         "",
				Types:        []string{"ID", "ComposeRecord"}, Required: true,
			},
		},

		Results: []*atypes.Param{

			{
				ArgumentName: "record",
				Name:         "",
				Types:        []string{"ComposeRecord"},
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "NamespaceSelector",
						Label:    "Namespace",
						Argument: "namespace",
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "ModuleSelector",
						Label:    "Module",
						Argument: "module",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
							},
						},
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "RecordSelector",
						Label:    "Record",
						Argument: "record",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
								"moduleID":    "module",
							},
						},
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var (
				args = &recordsLookupArgs{
					hasNamespace: in.Has("namespace"),
					hasModule:    in.Has("module"),
					hasRecord:    in.Has("record"),
				}
			)

			if err = in.Decode(args); err != nil {
				return
			}

			// Converting Namespace argument
			if args.hasNamespace {
				aux := expr.Must(expr.Select(in, "namespace"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.namespaceID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.namespaceHandle = aux.Get().(string)
				case h.tReg.Type("ComposeNamespace").Type():
					args.namespaceRes = aux.Get().(*types.Namespace)
				}
			}

			// Converting Module argument
			if args.hasModule {
				aux := expr.Must(expr.Select(in, "module"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.moduleID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.moduleHandle = aux.Get().(string)
				case h.tReg.Type("ComposeModule").Type():
					args.moduleRes = aux.Get().(*types.Module)
				}
			}

			// Converting Record argument
			if args.hasRecord {
				aux := expr.Must(expr.Select(in, "record"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.recordID = aux.Get().(uint64)
				case h.tReg.Type("ComposeRecord").Type():
					args.recordRes = aux.Get().(*types.Record)
				}
			}

			var results *recordsLookupResults
			if results, err = h.lookup(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}

			{
				// converting results.Record (*types.Record) to ComposeRecord
				var (
					tval expr.TypedValue
				)

				if tval, err = h.tReg.Type("ComposeRecord").Cast(results.Record); err != nil {
					return
				} else if err = expr.Assign(out, "record", tval); err != nil {
					return
				}
			}

			return
		},
	}
}

type (
	ngRecordsCreateArgs struct {
		hasNamespace    bool
		Namespace       interface{}
		namespaceID     uint64
		namespaceHandle string
		namespaceRes    *types.Namespace

		hasModule    bool
		Module       interface{}
		moduleID     uint64
		moduleHandle string
		moduleRes    *types.Module

		hasValues  bool
		Values     interface{}
		ValuesKV   map[string]string
		ValuesKVV  map[string][]string
		ValuesVars *expr.Vars
	}
)

func (a ngRecordsCreateArgs) GetNamespace() (bool, uint64, string, *types.Namespace) {
	return a.hasNamespace, a.namespaceID, a.namespaceHandle, a.namespaceRes
}

func (a ngRecordsCreateArgs) GetModule() (bool, uint64, string, *types.Module) {
	return a.hasModule, a.moduleID, a.moduleHandle, a.moduleRes
}

func (h ngRecordsHandler) Create() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "composeRecordsCreate",
		Kind:   "function",
		Labels: map[string]string{"compose": "step,workflow", "create": "step", "record": "step,workflow"},
		Groups: []string{"Records"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Create Record",
			Description: "Add new record to module",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "plus"},
		},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "namespace",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeNamespace"}, Required: true,
			},
			{
				ArgumentName: "module",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeModule"}, Required: true,
				Meta: &atypes.ParamMeta{
					Label:       "Module to set record type",
					Description: "Even with unique record ID across all modules, module needs to be known\nbefore doing any record operations. Mainly because records of different\nmodules can be located in different stores.",
				},
			},

			{
				ArgumentName: "values",
				Name:         "",
				Types:        []string{"KV", "KVV", "Any"}, Required: true,
				Aggregate: true,
			},
		},

		Results: []*atypes.Param{

			{
				ArgumentName: "record",
				Name:         "",
				Types:        []string{"ComposeRecord"},
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "NamespaceSelector",
						Label:    "Namespace",
						Argument: "namespace",
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "ModuleSelector",
						Label:    "Module",
						Argument: "module",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
							},
						},
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "FieldValueMap",
						Label:    "Values",
						Argument: "values",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
								"moduleID":    "module",
							},
							ListFields: true,
						},
					},
				}},
			}},
		}},

		ArgsMerger: func(_ context.Context, args atypes.ExprSet, raw []expr.TypedValue) (*expr.Vars, error) {
			return h.mergeRecordArgs(args, raw)
		},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var (
				args = &ngRecordsCreateArgs{
					hasNamespace: in.Has("namespace"),
					hasModule:    in.Has("module"),
					hasValues:    in.Has("values"),
				}
			)

			if err = in.Decode(in); err != nil {
				return
			}

			// Converting Namespace argument
			if args.hasNamespace {
				aux := expr.Must(expr.Select(in, "namespace"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.namespaceID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.namespaceHandle = aux.Get().(string)
				case h.tReg.Type("ComposeNamespace").Type():
					args.namespaceRes = aux.Get().(*types.Namespace)
				}
			}

			// Converting Module argument
			if args.hasModule {
				aux := expr.Must(expr.Select(in, "module"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.moduleID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.moduleHandle = aux.Get().(string)
				case h.tReg.Type("ComposeModule").Type():
					args.moduleRes = aux.Get().(*types.Module)
				}
			}

			// Converting Values argument
			if args.hasValues {
				aux := expr.Must(expr.Select(in, "values"))
				switch aux.Type() {
				case h.tReg.Type("KV").Type():
					args.ValuesKV = aux.Get().(map[string]string)
				case h.tReg.Type("KVV").Type():
					args.ValuesKVV = aux.Get().(map[string][]string)
				}
			}

			var results *recordsCreateResults
			if results, err = h.create(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}

			{
				// converting results.Record (*types.Record) to ComposeRecord
				var (
					tval expr.TypedValue
				)

				if tval, err = h.tReg.Type("ComposeRecord").Cast(results.Record); err != nil {
					return
				} else if err = expr.Assign(out, "record", tval); err != nil {
					return
				}
			}

			return
		},
	}
}

func (h ngRecordsHandler) create(ctx context.Context, args *ngRecordsCreateArgs) (results *recordsCreateResults, err error) {
	results = &recordsCreateResults{}

	namespace, module, err := h.loadCombo(ctx, args)
	if err != nil {
		return nil, err
	}

	// @todo kvv
	values := make(types.RecordValueSet, 0, len(args.ValuesKV))
	for k, v := range args.ValuesKV {
		values = append(values, &types.RecordValue{
			Name:  k,
			Value: v,
		})
	}

	for k, vv := range args.ValuesKVV {
		for i, v := range vv {
			values = append(values, &types.RecordValue{
				Name:  k,
				Place: uint(i),
				Value: v,
			})
		}
	}

	record := &types.Record{
		NamespaceID: namespace.ID,
		ModuleID:    module.ID,
		Values:      values,
	}

	results.Record, err = wrapRecordValueErrorSet(h.rec.Create(ctx, record))

	return
}

func (h ngRecordsHandler) lookup(ctx context.Context, args *recordsLookupArgs) (results *recordsLookupResults, err error) {
	results = &recordsLookupResults{}
	results.Record, err = h.lookupRecord(ctx, args)
	return
}

func (h ngRecordsHandler) lookupRecord(ctx context.Context, args recordLookup) (record *types.Record, err error) {
	var (
		namespace *types.Namespace
		module    *types.Module
		recordID  uint64
	)

	if _, recordID, record = args.GetRecord(); record != nil {
		return
	}

	if namespace, module, err = h.loadCombo(ctx, args); err != nil {
		return
	}

	record, _, err = h.rec.FindByID(ctx, namespace.ID, module.ID, recordID)
	return
}

func (h ngRecordsHandler) Each() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "composeRecordsEach",
		Kind:   "iterator",
		Groups: []string{"Loops"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Each Record",
			Description: "Iterate over records matching a query",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "table"},
		},

		Labels: map[string]string{"compose": "step,workflow", "record": "step,workflow"},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "namespace",
				Types:        []string{"ID", "Handle", "ComposeNamespace"}, Required: true,
			},
			{
				ArgumentName: "module",
				Types:        []string{"ID", "Handle", "ComposeModule"}, Required: true,
				Meta: &atypes.ParamMeta{
					Label:       "Module to iterate records from",
					Description: "Records are fetched from the specified module.",
				},
			},
			{
				ArgumentName: "query",
				Types:        []string{"String"},
				Meta: &atypes.ParamMeta{
					Label:       "Filter query",
					Description: "Optional filter string to match records.",
				},
			},
			{
				ArgumentName: "sort",
				Types:        []string{"String"},
				Meta: &atypes.ParamMeta{
					Label:       "Sort",
					Description: "Sort expression (e.g. \"createdAt DESC\").",
				},
			},
			{
				ArgumentName: "limit",
				Types:        []string{"Integer"},
				Meta: &atypes.ParamMeta{
					Label:       "Limit",
					Description: "Maximum number of records to iterate.",
				},
			},
		},

		Results: []*atypes.Param{
			{
				ArgumentName: "record",
				Types:        []string{"ComposeRecord"},
			},
			{
				ArgumentName: "index",
				Types:        []string{"Integer"},
			},
			{
				ArgumentName: "total",
				Types:        []string{"Integer"},
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "NamespaceSelector",
						Label:    "Namespace",
						Argument: "namespace",
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "ModuleSelector",
						Label:    "Module",
						Argument: "module",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
							},
						},
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:        "String",
						Label:       "Query",
						Argument:    "query",
						Placeholder: "Filter expression",
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:        "String",
						Label:       "Sort",
						Argument:    "sort",
						Placeholder: "createdAt DESC",
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:        "Number",
						Label:       "Limit",
						Argument:    "limit",
						Placeholder: "0 (no limit)",
					},
				}},
			}},
		}},

		Iterator: func(ctx context.Context, in *expr.Vars) (wfexec.IteratorHandler, error) {
			var (
				i = &recordSetIterator{}
				f = types.RecordFilter{}
			)

			// Resolve namespace + module
			type nsModArgs struct {
				hasNamespace    bool
				namespaceID     uint64
				namespaceHandle string
				namespaceRes    *types.Namespace

				hasModule    bool
				moduleID     uint64
				moduleHandle string
				moduleRes    *types.Module
			}
			args := &nsModArgs{
				hasNamespace: in.Has("namespace"),
				hasModule:    in.Has("module"),
			}

			if args.hasNamespace {
				aux := expr.Must(expr.Select(in, "namespace"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.namespaceID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.namespaceHandle = aux.Get().(string)
				case h.tReg.Type("ComposeNamespace").Type():
					args.namespaceRes = aux.Get().(*types.Namespace)
				}
			}

			if args.hasModule {
				aux := expr.Must(expr.Select(in, "module"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.moduleID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.moduleHandle = aux.Get().(string)
				case h.tReg.Type("ComposeModule").Type():
					args.moduleRes = aux.Get().(*types.Module)
				}
			}

			// Resolve namespace
			var namespace *types.Namespace
			if args.namespaceRes != nil {
				namespace = args.namespaceRes
			} else if args.namespaceID > 0 {
				ns, err := h.ns.FindByID(ctx, args.namespaceID)
				if err != nil {
					return nil, fmt.Errorf("could not load namespace: %w", err)
				}
				namespace = ns
			} else if args.namespaceHandle != "" {
				ns, err := h.ns.FindByHandle(ctx, args.namespaceHandle)
				if err != nil {
					return nil, fmt.Errorf("could not load namespace: %w", err)
				}
				namespace = ns
			} else {
				return nil, fmt.Errorf("namespace is required")
			}

			// Resolve module
			var module *types.Module
			if args.moduleRes != nil {
				module = args.moduleRes
			} else if args.moduleID > 0 {
				mod, err := h.mod.FindByID(ctx, namespace.ID, args.moduleID)
				if err != nil {
					return nil, fmt.Errorf("could not load module: %w", err)
				}
				module = mod
			} else if args.moduleHandle != "" {
				mod, err := h.mod.FindByHandle(ctx, namespace.ID, args.moduleHandle)
				if err != nil {
					return nil, fmt.Errorf("could not load module: %w", err)
				}
				module = mod
			} else {
				return nil, fmt.Errorf("module is required")
			}

			f.ModuleID = module.ID
			f.NamespaceID = namespace.ID
			f.IncTotal = true

			// Optional: query
			if in.Has("query") {
				v := expr.Must(expr.Select(in, "query"))
				s, err := expr.CastToString(v.Get())
				if err != nil {
					return nil, fmt.Errorf("each: invalid query: %w", err)
				}
				f.Query = s
			}

			// Optional: sort
			if in.Has("sort") {
				v := expr.Must(expr.Select(in, "sort"))
				s, err := expr.CastToString(v.Get())
				if err != nil {
					return nil, fmt.Errorf("each: invalid sort: %w", err)
				}
				if err = f.Sort.Set(s); err != nil {
					return nil, fmt.Errorf("each: invalid sort expression: %w", err)
				}
			}

			// Optional: limit
			if in.Has("limit") {
				v := expr.Must(expr.Select(in, "limit"))
				lim, err := expr.CastToInteger(v.Get())
				if err != nil {
					return nil, fmt.Errorf("each: invalid limit: %w", err)
				}
				if lim > 0 {
					i.useIterLimit = true
					i.iterLimit = uint(lim)
					f.Limit = uint(lim)
					if lim > int64(wfexec.MaxIteratorBufferSize) {
						f.Limit = wfexec.MaxIteratorBufferSize
					}
				}
			}

			if f.Limit == 0 {
				f.Limit = wfexec.MaxIteratorBufferSize
			}

			i.filter = f
			i.loader = func() (err error) {
				if i.filter.PageCursor != nil && i.filter.NextPage == nil {
					return
				}

				i.total += i.ptr
				i.ptr = 0

				i.filter.PageCursor = i.filter.NextPage
				i.filter.NextPage = nil
				i.buffer, i.filter, err = h.rec.Search(ctx, i.filter)

				return
			}

			// Initial load
			return i, i.loader()
		},
	}
}

// ngRecordSetIterator wraps recordSetIterator to use the Ng type registry
// (reuses the existing recordSetIterator from the old workflow system)

// mergeRecordArgs reads a record step's arguments by name and gathers its
// values arguments, in whatever order they come, into one KVV under values
func (h ngRecordsHandler) mergeRecordArgs(args atypes.ExprSet, raw []expr.TypedValue) (*expr.Vars, error) {
	var (
		aux       = make(map[string]any, len(args))
		vals      = make(map[string][]string)
		hasValues bool
	)

	for i, a := range args {
		if a.ArgumentName != "values" {
			aux[a.ArgumentName] = raw[i]
			continue
		}

		hasValues = true
		switch rv := raw[i]; rv.Type() {
		case h.tReg.Type("KV").Type():
			for k, v := range rv.Get().(map[string]string) {
				vals[k] = append(vals[k], v)
			}
		case h.tReg.Type("KVV").Type():
			for k, v := range rv.Get().(map[string][]string) {
				vals[k] = append(vals[k], v...)
			}
		default:
			v, err := expr.CastToString(rv.Get())
			if err != nil {
				return nil, err
			}
			vals[a.Target] = append(vals[a.Target], v)
		}
	}

	if hasValues {
		kvv, err := expr.NewKVV(vals)
		if err != nil {
			return nil, err
		}
		aux["values"] = kvv
	}

	return expr.NewVars(aux)
}

// setValues makes the values given for a field all of that field's values
func setValues(set types.RecordValueSet, kv map[string]string, kvv map[string][]string) types.RecordValueSet {
	for k, v := range kv {
		set = set.Replace(k, v)
	}
	for k, vv := range kvv {
		set = set.Replace(k, vv...)
	}
	return set
}

func (h ngRecordsHandler) loadCombo(ctx context.Context, args interface{}) (namespace *types.Namespace, module *types.Module, err error) {
	if lkp, is := args.(namespaceLookup); is {
		if namespace, err = lookupNamespace(ctx, h.ns, lkp); err != nil {
			err = fmt.Errorf("could not load namespace: %w", err)
			return
		}
	} else {
		err = fmt.Errorf("could not extract namespace lookup arguments")
		return
	}

	if lkp, is := args.(moduleLookup); is {
		if module, err = lookupModule(ctx, h.ns, h.mod, lkp); err != nil {
			err = fmt.Errorf("could not load module: %w", err)
			return
		}
	} else {
		err = fmt.Errorf("could not extract module lookup arguments")
		return
	}

	return
}

func (h ngRecordsHandler) Delete() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "composeRecordsDelete",
		Kind:   "function",
		Groups: []string{"Records"},
		Labels: map[string]string{"compose": "step,workflow", "delete": "step", "record": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Delete Record",
			Description: "Delete a record by ID",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "trash"},
		},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "module",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeModule"},
				Meta: &atypes.ParamMeta{
					Label:       "Module to set record type",
					Description: "Even with unique record ID across all modules, module needs to be known\nbefore doing any record operations. Mainly because records of different\nmodules can be located in different stores.",
				},
			},
			{
				ArgumentName: "namespace",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeNamespace"},
			},
			{
				ArgumentName: "record",
				Name:         "",
				Types:        []string{"ID", "ComposeRecord"}, Required: true,
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "NamespaceSelector",
						Label:    "Namespace",
						Argument: "namespace",
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "ModuleSelector",
						Label:    "Module",
						Argument: "module",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
							},
						},
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "RecordSelector",
						Label:    "Record",
						Argument: "record",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
								"moduleID":    "module",
							},
						},
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var (
				args = &recordsDeleteArgs{
					hasModule:    in.Has("module"),
					hasNamespace: in.Has("namespace"),
					hasRecord:    in.Has("record"),
				}
			)

			if err = in.Decode(args); err != nil {
				return
			}

			// Converting Module argument
			if args.hasModule {
				aux := expr.Must(expr.Select(in, "module"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.moduleID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.moduleHandle = aux.Get().(string)
				case h.tReg.Type("ComposeModule").Type():
					args.moduleRes = aux.Get().(*types.Module)
				}
			}

			// Converting Namespace argument
			if args.hasNamespace {
				aux := expr.Must(expr.Select(in, "namespace"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.namespaceID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.namespaceHandle = aux.Get().(string)
				case h.tReg.Type("ComposeNamespace").Type():
					args.namespaceRes = aux.Get().(*types.Namespace)
				}
			}

			// Converting Record argument
			if args.hasRecord {
				aux := expr.Must(expr.Select(in, "record"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.recordID = aux.Get().(uint64)
				case h.tReg.Type("ComposeRecord").Type():
					args.recordRes = aux.Get().(*types.Record)
				}
			}

			return out, h.delete(ctx, args)
		},
	}
}

type (
	ngRecordsUpdateArgs struct {
		hasNamespace    bool
		Namespace       interface{}
		namespaceID     uint64
		namespaceHandle string
		namespaceRes    *types.Namespace

		hasModule    bool
		Module       interface{}
		moduleID     uint64
		moduleHandle string
		moduleRes    *types.Module

		hasRecord bool
		Record    interface{}
		recordID  uint64
		recordRes *types.Record

		hasValues  bool
		Values     interface{}
		ValuesKV   map[string]string
		ValuesKVV  map[string][]string
		ValuesVars *expr.Vars
	}
)

func (a ngRecordsUpdateArgs) GetNamespace() (bool, uint64, string, *types.Namespace) {
	return a.hasNamespace, a.namespaceID, a.namespaceHandle, a.namespaceRes
}

func (a ngRecordsUpdateArgs) GetModule() (bool, uint64, string, *types.Module) {
	return a.hasModule, a.moduleID, a.moduleHandle, a.moduleRes
}

func (a ngRecordsUpdateArgs) GetRecord() (bool, uint64, *types.Record) {
	return a.hasRecord, a.recordID, a.recordRes
}

func (h ngRecordsHandler) update(ctx context.Context, args *ngRecordsUpdateArgs) (results *recordsUpdateResults, err error) {
	results = &recordsUpdateResults{}

	_, _, record := args.GetRecord()
	if record == nil {
		namespace, module, lerr := h.loadCombo(ctx, args)
		if lerr != nil {
			return nil, lerr
		}
		if args.recordID == 0 {
			return nil, fmt.Errorf("record is required")
		}
		record, _, err = h.rec.FindByID(ctx, namespace.ID, module.ID, args.recordID)
		if err != nil {
			return nil, fmt.Errorf("could not load record: %w", err)
		}
	}

	record.Values = setValues(record.Values, args.ValuesKV, args.ValuesKVV)

	results.Record, err = wrapRecordValueErrorSet(h.rec.Update(ctx, record))
	return
}

func (h ngRecordsHandler) Update() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "composeRecordsUpdate",
		Kind:   "function",
		Groups: []string{"Records"},
		Labels: map[string]string{"compose": "step,workflow", "record": "step,workflow", "update": "step"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Update Record",
			Description: "Update an existing record",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "pencil"},
		},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "namespace",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeNamespace"}, Required: true,
			},
			{
				ArgumentName: "module",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeModule"}, Required: true,
				Meta: &atypes.ParamMeta{
					Label:       "Module to set record type",
					Description: "Even with unique record ID across all modules, module needs to be known\nbefore doing any record operations. Mainly because records of different\nmodules can be located in different stores.",
				},
			},
			{
				ArgumentName: "record",
				Name:         "",
				Types:        []string{"ID", "ComposeRecord"}, Required: true,
			},
			{
				ArgumentName: "values",
				Name:         "",
				Types:        []string{"KV", "KVV", "Any"}, Required: true,
				Aggregate: true,
			},
		},

		Results: []*atypes.Param{
			{
				ArgumentName: "record",
				Name:         "",
				Types:        []string{"ComposeRecord"},
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "NamespaceSelector",
						Label:    "Namespace",
						Argument: "namespace",
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "ModuleSelector",
						Label:    "Module",
						Argument: "module",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
							},
						},
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "RecordSelector",
						Label:    "Record",
						Argument: "record",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
								"moduleID":    "module",
							},
						},
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "FieldValueMap",
						Label:    "Values",
						Argument: "values",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
								"moduleID":    "module",
							},
						},
					},
				}},
			}},
		}},

		ArgsMerger: func(_ context.Context, args atypes.ExprSet, raw []expr.TypedValue) (*expr.Vars, error) {
			return h.mergeRecordArgs(args, raw)
		},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var (
				args = &ngRecordsUpdateArgs{
					hasNamespace: in.Has("namespace"),
					hasModule:    in.Has("module"),
					hasRecord:    in.Has("record"),
					hasValues:    in.Has("values"),
				}
			)

			// Converting Namespace argument
			if args.hasNamespace {
				aux := expr.Must(expr.Select(in, "namespace"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.namespaceID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.namespaceHandle = aux.Get().(string)
				case h.tReg.Type("ComposeNamespace").Type():
					args.namespaceRes = aux.Get().(*types.Namespace)
				}
			}

			// Converting Module argument
			if args.hasModule {
				aux := expr.Must(expr.Select(in, "module"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.moduleID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.moduleHandle = aux.Get().(string)
				case h.tReg.Type("ComposeModule").Type():
					args.moduleRes = aux.Get().(*types.Module)
				}
			}

			// Converting Record argument
			if args.hasRecord {
				aux := expr.Must(expr.Select(in, "record"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.recordID = aux.Get().(uint64)
				case h.tReg.Type("ComposeRecord").Type():
					args.recordRes = aux.Get().(*types.Record)
				}
			}

			// Converting Values argument
			if args.hasValues {
				aux := expr.Must(expr.Select(in, "values"))
				switch aux.Type() {
				case h.tReg.Type("KV").Type():
					args.ValuesKV = aux.Get().(map[string]string)
				case h.tReg.Type("KVV").Type():
					args.ValuesKVV = aux.Get().(map[string][]string)
				}
			}

			var results *recordsUpdateResults
			if results, err = h.update(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}

			{
				// converting results.Record (*types.Record) to ComposeRecord
				var (
					tval expr.TypedValue
				)

				if tval, err = h.tReg.Type("ComposeRecord").Cast(results.Record); err != nil {
					return
				} else if err = expr.Assign(out, "record", tval); err != nil {
					return
				}
			}

			return
		},
	}
}

// AttachFile puts an attachment onto a record's file field. It re-materialises
// the attachment as a record attachment bound to the target record, then sets
// the field to the new attachment's ID, so the file serves like any uploaded
// record file.
func (h ngRecordsHandler) AttachFile() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "composeRecordsAttachFile",
		Kind:   "function",
		Groups: []string{"Records"},
		Labels: map[string]string{"compose": "step,workflow", "record": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Attach File to Record",
			Description: "Put an attachment onto a record's file field",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "paperclip"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "namespace", Types: []string{"ID", "Handle", "ComposeNamespace"}, Required: true},
			{ArgumentName: "module", Types: []string{"ID", "Handle", "ComposeModule"}, Required: true},
			{ArgumentName: "record", Types: []string{"ID", "ComposeRecord"}, Required: true},
			{ArgumentName: "field", Types: []string{"String"}, Required: true},
			{ArgumentName: "attachment", Types: []string{"ID", "Attachment"}, Required: true},
		},

		Results: []*atypes.Param{
			{ArgumentName: "record", Types: []string{"ComposeRecord"}},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{Type: "NamespaceSelector", Label: "Namespace", Argument: "namespace"},
				}, {
					Input: atypes.SectionElementInput{Type: "ModuleSelector", Label: "Module", Argument: "module", Context: atypes.SectionElementInputContext{DependsOn: map[string]string{"namespaceID": "namespace"}}},
				}, {
					Input: atypes.SectionElementInput{Type: "RecordSelector", Label: "Record", Argument: "record", Context: atypes.SectionElementInputContext{DependsOn: map[string]string{"namespaceID": "namespace", "moduleID": "module"}}},
				}, {
					Input: atypes.SectionElementInput{Type: "FileFieldSelector", Label: "Field", Argument: "field", Context: atypes.SectionElementInputContext{DependsOn: map[string]string{"moduleID": "module"}}},
				}, {
					Input: atypes.SectionElementInput{Type: "Expression", Label: "Attachment", Argument: "attachment"},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			args := &ngRecordsUpdateArgs{
				hasNamespace: in.Has("namespace"),
				hasModule:    in.Has("module"),
				hasRecord:    in.Has("record"),
				hasValues:    true,
			}

			if args.hasNamespace {
				aux := expr.Must(expr.Select(in, "namespace"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.namespaceID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.namespaceHandle = aux.Get().(string)
				case h.tReg.Type("ComposeNamespace").Type():
					args.namespaceRes = aux.Get().(*types.Namespace)
				}
			}

			if args.hasModule {
				aux := expr.Must(expr.Select(in, "module"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.moduleID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.moduleHandle = aux.Get().(string)
				case h.tReg.Type("ComposeModule").Type():
					args.moduleRes = aux.Get().(*types.Module)
				}
			}

			if args.hasRecord {
				aux := expr.Must(expr.Select(in, "record"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.recordID = aux.Get().(uint64)
				case h.tReg.Type("ComposeRecord").Type():
					args.recordRes = aux.Get().(*types.Record)
				}
			}

			var field string
			if in.Has("field") {
				if field, err = expr.CastToString(expr.Must(expr.Select(in, "field")).Get()); err != nil {
					return
				}
			}
			if field == "" {
				return nil, fmt.Errorf("field is required")
			}

			// The attachment comes as an ID or as an Attachment handed down from an
			// earlier step.
			var attachmentID uint64
			if in.Has("attachment") {
				switch v := expr.Must(expr.Select(in, "attachment")).Get().(type) {
				case *types.Attachment:
					attachmentID = v.ID
				default:
					if s, cerr := expr.CastToString(v); cerr == nil {
						attachmentID = cast.ToUint64(s)
					}
				}
			}
			if attachmentID == 0 {
				return nil, fmt.Errorf("attachment is required")
			}
			if h.att == nil {
				return nil, fmt.Errorf("attachment service is not configured")
			}

			// Resolve the target record so the new attachment is bound to it.
			rec, rerr := h.lookupRecord(ctx, args)
			if rerr != nil {
				return nil, rerr
			}
			args.recordRes = rec
			args.hasRecord = true

			// Re-materialise the attachment as a record attachment on the field, so
			// it serves like any uploaded record file.
			src, serr := h.att.FindByID(ctx, 0, attachmentID)
			if serr != nil {
				return nil, serr
			}
			rc, oerr := h.att.OpenOriginal(src)
			if oerr != nil {
				return nil, oerr
			}
			defer rc.Close()

			newAtt, cerr := h.att.CreateRecordAttachment(
				ctx,
				rec.NamespaceID,
				src.Name,
				src.Meta.Original.Size,
				rc,
				rec.ModuleID,
				rec.ID,
				field,
			)
			if cerr != nil {
				return nil, cerr
			}

			args.ValuesKV = map[string]string{field: strconv.FormatUint(newAtt.ID, 10)}

			var results *recordsUpdateResults
			if results, err = h.update(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}
			if tval, cerr := h.tReg.Type("ComposeRecord").Cast(results.Record); cerr == nil {
				_ = expr.Assign(out, "record", tval)
			}
			return
		},
	}
}

func (h ngRecordsHandler) first(ctx context.Context, args *recordsFirstArgs) (results *recordsFirstResults, err error) {
	r, err := h.fetchEdge(ctx, args, true)
	if err != nil {
		return nil, err
	}

	return &recordsFirstResults{
		Record: r,
	}, nil
}

func (h ngRecordsHandler) fetchEdge(ctx context.Context, args interface{}, first bool) (*types.Record, error) {
	f := types.RecordFilter{}

	if first {
		f.Sort.Set("createdAt ASC")
	} else {
		f.Sort.Set("createdAt DESC")
	}

	f.Limit = 1

	if ns, mod, err := h.loadCombo(ctx, args); err != nil {
		return nil, err
	} else {
		f.ModuleID = mod.ID
		f.NamespaceID = ns.ID
	}

	rr, _, err := h.rec.Search(ctx, f)
	if err != nil {
		return nil, err
	}
	if len(rr) == 0 {
		return nil, fmt.Errorf("could not fetch records: no records found")
	}
	return rr[0], nil
}

func (h ngRecordsHandler) First() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "composeRecordsFirst",
		Kind:   "function",
		Groups: []string{"Records"},
		Labels: map[string]string{"compose": "step,workflow", "record": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Find Oldest Record",
			Description: "Find the oldest record in a module",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "sort-amount-up-alt"},
		},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "namespace",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeNamespace"}, Required: true,
			},
			{
				ArgumentName: "module",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeModule"}, Required: true,
				Meta: &atypes.ParamMeta{
					Label:       "Module to set record type",
					Description: "Even with unique record ID across all modules, module needs to be known\nbefore doing any record operations. Mainly because records of different\nmodules can be located in different stores.",
				},
			},
		},

		Results: []*atypes.Param{
			{
				ArgumentName: "record",
				Name:         "",
				Types:        []string{"ComposeRecord"},
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "NamespaceSelector",
						Label:    "Namespace",
						Argument: "namespace",
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "ModuleSelector",
						Label:    "Module",
						Argument: "module",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
							},
						},
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var (
				args = &recordsFirstArgs{
					hasNamespace: in.Has("namespace"),
					hasModule:    in.Has("module"),
				}
			)

			if err = in.Decode(args); err != nil {
				return
			}

			// Converting Namespace argument
			if args.hasNamespace {
				aux := expr.Must(expr.Select(in, "namespace"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.namespaceID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.namespaceHandle = aux.Get().(string)
				case h.tReg.Type("ComposeNamespace").Type():
					args.namespaceRes = aux.Get().(*types.Namespace)
				}
			}

			// Converting Module argument
			if args.hasModule {
				aux := expr.Must(expr.Select(in, "module"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.moduleID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.moduleHandle = aux.Get().(string)
				case h.tReg.Type("ComposeModule").Type():
					args.moduleRes = aux.Get().(*types.Module)
				}
			}

			var results *recordsFirstResults
			if results, err = h.first(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}

			{
				// converting results.Record (*types.Record) to ComposeRecord
				var (
					tval expr.TypedValue
				)

				if tval, err = h.tReg.Type("ComposeRecord").Cast(results.Record); err != nil {
					return
				} else if err = expr.Assign(out, "record", tval); err != nil {
					return
				}
			}

			return
		},
	}
}

func (h ngRecordsHandler) last(ctx context.Context, args *recordsLastArgs) (results *recordsLastResults, err error) {
	r, err := h.fetchEdge(ctx, args, false)
	if err != nil {
		return nil, err
	}

	return &recordsLastResults{
		Record: r,
	}, nil
}

func (h ngRecordsHandler) Last() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "composeRecordsLast",
		Kind:   "function",
		Groups: []string{"Records"},
		Labels: map[string]string{"compose": "step,workflow", "record": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Find Newest Record",
			Description: "Find the newest record in a module",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "sort-amount-down"},
		},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "namespace",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeNamespace"}, Required: true,
			},
			{
				ArgumentName: "module",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeModule"}, Required: true,
				Meta: &atypes.ParamMeta{
					Label:       "Module to set record type",
					Description: "Even with unique record ID across all modules, module needs to be known\nbefore doing any record operations. Mainly because records of different\nmodules can be located in different stores.",
				},
			},
		},

		Results: []*atypes.Param{
			{
				ArgumentName: "record",
				Name:         "",
				Types:        []string{"ComposeRecord"},
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "NamespaceSelector",
						Label:    "Namespace",
						Argument: "namespace",
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "ModuleSelector",
						Label:    "Module",
						Argument: "module",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
							},
						},
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var (
				args = &recordsLastArgs{
					hasNamespace: in.Has("namespace"),
					hasModule:    in.Has("module"),
				}
			)

			if err = in.Decode(args); err != nil {
				return
			}

			// Converting Namespace argument
			if args.hasNamespace {
				aux := expr.Must(expr.Select(in, "namespace"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.namespaceID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.namespaceHandle = aux.Get().(string)
				case h.tReg.Type("ComposeNamespace").Type():
					args.namespaceRes = aux.Get().(*types.Namespace)
				}
			}

			// Converting Module argument
			if args.hasModule {
				aux := expr.Must(expr.Select(in, "module"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.moduleID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.moduleHandle = aux.Get().(string)
				case h.tReg.Type("ComposeModule").Type():
					args.moduleRes = aux.Get().(*types.Module)
				}
			}

			var results *recordsLastResults
			if results, err = h.last(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}

			{
				// converting results.Record (*types.Record) to ComposeRecord
				var (
					tval expr.TypedValue
				)

				if tval, err = h.tReg.Type("ComposeRecord").Cast(results.Record); err != nil {
					return
				} else if err = expr.Assign(out, "record", tval); err != nil {
					return
				}
			}

			return
		},
	}
}

func (h ngRecordsHandler) delete(ctx context.Context, args *recordsDeleteArgs) error {
	if rec, err := h.lookupRecord(ctx, args); err != nil {
		return err
	} else {
		return h.rec.DeleteByID(ctx, rec.NamespaceID, rec.ModuleID, rec.ID)
	}
}

type (
	ngRecordsCloneArgs struct {
		hasNamespace    bool
		Namespace       interface{}
		namespaceID     uint64
		namespaceHandle string
		namespaceRes    *types.Namespace

		hasModule    bool
		Module       interface{}
		moduleID     uint64
		moduleHandle string
		moduleRes    *types.Module

		hasRecord bool
		Record    interface{}
		recordID  uint64
		recordRes *types.Record

		hasValues bool
		ValuesKV  map[string]string
		ValuesKVV map[string][]string
	}
)

func (a ngRecordsCloneArgs) GetNamespace() (bool, uint64, string, *types.Namespace) {
	return a.hasNamespace, a.namespaceID, a.namespaceHandle, a.namespaceRes
}

func (a ngRecordsCloneArgs) GetModule() (bool, uint64, string, *types.Module) {
	return a.hasModule, a.moduleID, a.moduleHandle, a.moduleRes
}

func (a ngRecordsCloneArgs) GetRecord() (bool, uint64, *types.Record) {
	return a.hasRecord, a.recordID, a.recordRes
}

func (h ngRecordsHandler) clone(ctx context.Context, args *ngRecordsCloneArgs) (*recordsCloneResults, error) {
	results := &recordsCloneResults{}

	rec, err := h.lookupRecord(ctx, args)
	if err != nil {
		return nil, err
	}

	cloned := rec.Clone()
	cloned.ID = 0
	cloned.CreatedAt = time.Time{}
	cloned.UpdatedAt = nil
	cloned.DeletedAt = nil

	// Apply value overrides
	if args.hasValues {
		cloned.Values = setValues(cloned.Values, args.ValuesKV, args.ValuesKVV)
	}

	results.Record, err = wrapRecordValueErrorSet(h.rec.Create(ctx, cloned))
	return results, err
}

func (h ngRecordsHandler) Clone() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "composeRecordsClone",
		Kind:   "function",
		Groups: []string{"Records"},
		Labels: map[string]string{"compose": "step,workflow", "record": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Clone Record",
			Description: "Creates a copy of an existing record",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "clone"},
		},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "namespace",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeNamespace"}, Required: true,
			},
			{
				ArgumentName: "module",
				Name:         "",
				Types:        []string{"ID", "Handle", "ComposeModule"}, Required: true,
				Meta: &atypes.ParamMeta{
					Label:       "Module to set record type",
					Description: "Even with unique record ID across all modules, module needs to be known\nbefore doing any record operations. Mainly because records of different\nmodules can be located in different stores.",
				},
			},
			{
				ArgumentName: "record",
				Name:         "",
				Types:        []string{"ID", "ComposeRecord"}, Required: true,
			},
			{
				ArgumentName: "values",
				Name:         "",
				Types:        []string{"KV", "KVV", "Any"},
				Aggregate:    true,
			},
		},

		Results: []*atypes.Param{
			{
				ArgumentName: "record",
				Name:         "",
				Types:        []string{"ComposeRecord"},
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "NamespaceSelector",
						Label:    "Namespace",
						Argument: "namespace",
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "ModuleSelector",
						Label:    "Module",
						Argument: "module",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
							},
						},
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "RecordSelector",
						Label:    "Record",
						Argument: "record",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
								"moduleID":    "module",
							},
						},
					},
				}, {
					Input: atypes.SectionElementInput{
						Type:     "FieldValueMap",
						Label:    "Override Values",
						Argument: "values",
						Context: atypes.SectionElementInputContext{
							DependsOn: map[string]string{
								"namespaceID": "namespace",
								"moduleID":    "module",
							},
						},
					},
				}},
			}},
		}},

		ArgsMerger: func(_ context.Context, args atypes.ExprSet, raw []expr.TypedValue) (*expr.Vars, error) {
			return h.mergeRecordArgs(args, raw)
		},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var (
				args = &ngRecordsCloneArgs{
					hasNamespace: in.Has("namespace"),
					hasModule:    in.Has("module"),
					hasRecord:    in.Has("record"),
					hasValues:    in.Has("values"),
				}
			)

			if err = in.Decode(args); err != nil {
				return
			}

			// Converting Namespace argument
			if args.hasNamespace {
				aux := expr.Must(expr.Select(in, "namespace"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.namespaceID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.namespaceHandle = aux.Get().(string)
				case h.tReg.Type("ComposeNamespace").Type():
					args.namespaceRes = aux.Get().(*types.Namespace)
				}
			}

			// Converting Module argument
			if args.hasModule {
				aux := expr.Must(expr.Select(in, "module"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.moduleID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.moduleHandle = aux.Get().(string)
				case h.tReg.Type("ComposeModule").Type():
					args.moduleRes = aux.Get().(*types.Module)
				}
			}

			// Converting Record argument
			if args.hasRecord {
				aux := expr.Must(expr.Select(in, "record"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.recordID = aux.Get().(uint64)
				case h.tReg.Type("ComposeRecord").Type():
					args.recordRes = aux.Get().(*types.Record)
				}
			}

			// Converting Values argument
			if args.hasValues {
				aux := expr.Must(expr.Select(in, "values"))
				switch aux.Type() {
				case h.tReg.Type("KV").Type():
					args.ValuesKV = aux.Get().(map[string]string)
				case h.tReg.Type("KVV").Type():
					args.ValuesKVV = aux.Get().(map[string][]string)
				}
			}

			var results *recordsCloneResults
			if results, err = h.clone(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}

			{
				// converting results.Record (*types.Record) to ComposeRecord
				var (
					tval expr.TypedValue
				)

				if tval, err = h.tReg.Type("ComposeRecord").Cast(results.Record); err != nil {
					return
				} else if err = expr.Assign(out, "record", tval); err != nil {
					return
				}
			}

			return
		},
	}
}
