package automation

import (
	"context"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/system/types"
)

type (
	ngUsersHandler struct {
		reg  constructSvc
		tReg typeRegistry
		h    *usersHandler
	}
)

func NgUsersHandler(reg constructSvc, tReg typeRegistry, uSvc userService, rSvc roleService) *ngUsersHandler {
	ngh := &ngUsersHandler{
		reg:  reg,
		tReg: tReg,
		h: &usersHandler{
			uSvc: uSvc,
			rSvc: rSvc,
		},
	}

	ngh.register()
	return ngh
}

func (h ngUsersHandler) register() {
	h.reg.AddFunctions(
		// h.Lookup(),
		h.Create(),
		h.Update(),
		h.Delete(),
		h.Suspend(),
		// h.Unsuspend(),
	)
}

func (h ngUsersHandler) Lookup() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "usersLookup",
		Kind:   "function",
		Groups: []string{"Users"},
		Labels: map[string]string{"users": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Find User",
			Description: "Look up a user by ID, email, or handle",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "search"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "lookup", Types: []string{"ID", "Handle", "String", "User"}, Required: true},
		},

		Results: []*atypes.Param{
			{ArgumentName: "user", Types: []string{"User"}},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "UserSelector",
						Label:    "User",
						Argument: "lookup",
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &usersLookupArgs{
				hasLookup: in.Has("lookup"),
			}

			if err = in.Decode(args); err != nil {
				return
			}

			if args.hasLookup {
				aux := expr.Must(expr.Select(in, "lookup"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.lookupID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.lookupHandle = aux.Get().(string)
				case h.tReg.Type("String").Type():
					args.lookupEmail = aux.Get().(string)
				case h.tReg.Type("User").Type():
					args.lookupRes = aux.Get().(*types.User)
				}
			}

			var results *usersLookupResults
			if results, err = h.h.lookup(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}
			if tval, err := h.tReg.Type("User").Cast(results.User); err == nil {
				_ = expr.Assign(out, "user", tval)
			}
			return
		},
	}
}

func (h ngUsersHandler) Create() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "usersCreate",
		Kind:   "function",
		Groups: []string{"Users"},
		Labels: map[string]string{"users": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Create User",
			Description: "Create a new user account",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "user-plus"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "email", Types: []string{"String"}, Required: true},
			{ArgumentName: "name", Types: []string{"String"}},
			{ArgumentName: "handle", Types: []string{"String"}},
			{ArgumentName: "username", Types: []string{"String"}},
		},

		Results: []*atypes.Param{
			{ArgumentName: "user", Types: []string{"User"}},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Email", Argument: "email"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Name", Argument: "name"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Handle", Argument: "handle"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Username", Argument: "username"}},
				},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &usersCreateArgs{
				hasUser: true,
				User: &types.User{
					Kind: types.NormalUser,
				},
			}

			if in.Has("email") {
				aux := expr.Must(expr.Select(in, "email"))
				args.User.Email, _ = expr.CastToString(aux.Get())
			}
			if in.Has("name") {
				aux := expr.Must(expr.Select(in, "name"))
				args.User.Name, _ = expr.CastToString(aux.Get())
			}
			if in.Has("handle") {
				aux := expr.Must(expr.Select(in, "handle"))
				args.User.Handle, _ = expr.CastToString(aux.Get())
			}
			if in.Has("username") {
				aux := expr.Must(expr.Select(in, "username"))
				args.User.Username, _ = expr.CastToString(aux.Get())
			}

			var results *usersCreateResults
			if results, err = h.h.create(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}
			if tval, err := h.tReg.Type("User").Cast(results.User); err == nil {
				_ = expr.Assign(out, "user", tval)
			}
			return
		},
	}
}

func (h ngUsersHandler) Update() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "usersUpdate",
		Kind:   "function",
		Groups: []string{"Users"},
		Labels: map[string]string{"users": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Update User",
			Description: "Update an existing user account",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "user-edit"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "user", Types: []string{"ID", "Handle", "String", "User"}, Required: true},
			{ArgumentName: "email", Types: []string{"String"}},
			{ArgumentName: "name", Types: []string{"String"}},
			{ArgumentName: "handle", Types: []string{"String"}},
			{ArgumentName: "username", Types: []string{"String"}},
		},

		Results: []*atypes.Param{
			{ArgumentName: "user", Types: []string{"User"}},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "UserSelector",
						Label:    "User",
						Argument: "user",
					},
				},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Email", Argument: "email"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Name", Argument: "name"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Handle", Argument: "handle"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Username", Argument: "username"}},
				},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &usersUpdateArgs{
				hasUser: in.Has("user"),
			}

			// Resolve user from ID/Handle/String/User
			if args.hasUser {
				aux := expr.Must(expr.Select(in, "user"))
				switch aux.Type() {
				case h.tReg.Type("User").Type():
					args.User = aux.Get().(*types.User)
				case h.tReg.Type("ID").Type():
					args.User, err = h.h.uSvc.FindByID(ctx, aux.Get().(uint64))
				case h.tReg.Type("Handle").Type():
					args.User, err = h.h.uSvc.FindByHandle(ctx, aux.Get().(string))
				case h.tReg.Type("String").Type():
					args.User, err = h.h.uSvc.FindByEmail(ctx, aux.Get().(string))
				}
				if err != nil {
					return
				}
			}

			// Apply field overrides
			if args.User != nil {
				if in.Has("email") {
					aux := expr.Must(expr.Select(in, "email"))
					args.User.Email, _ = expr.CastToString(aux.Get())
				}
				if in.Has("name") {
					aux := expr.Must(expr.Select(in, "name"))
					args.User.Name, _ = expr.CastToString(aux.Get())
				}
				if in.Has("handle") {
					aux := expr.Must(expr.Select(in, "handle"))
					args.User.Handle, _ = expr.CastToString(aux.Get())
				}
				if in.Has("username") {
					aux := expr.Must(expr.Select(in, "username"))
					args.User.Username, _ = expr.CastToString(aux.Get())
				}
			}

			var results *usersUpdateResults
			if results, err = h.h.update(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}
			if tval, err := h.tReg.Type("User").Cast(results.User); err == nil {
				_ = expr.Assign(out, "user", tval)
			}
			return
		},
	}
}

func (h ngUsersHandler) Delete() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "usersDelete",
		Kind:   "function",
		Groups: []string{"Users"},
		Labels: map[string]string{"delete": "step", "users": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Delete User",
			Description: "Delete a user account",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "user-minus"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "lookup", Types: []string{"ID", "Handle", "String", "User"}, Required: true},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "UserSelector",
						Label:    "User",
						Argument: "lookup",
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &usersDeleteArgs{
				hasLookup: in.Has("lookup"),
			}

			if err = in.Decode(args); err != nil {
				return
			}

			if args.hasLookup {
				aux := expr.Must(expr.Select(in, "lookup"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.lookupID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.lookupHandle = aux.Get().(string)
				case h.tReg.Type("String").Type():
					args.lookupEmail = aux.Get().(string)
				case h.tReg.Type("User").Type():
					args.lookupRes = aux.Get().(*types.User)
				}
			}

			return out, h.h.delete(ctx, args)
		},
	}
}

func (h ngUsersHandler) Suspend() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "usersSuspend",
		Kind:   "function",
		Groups: []string{"Users"},
		Labels: map[string]string{"suspend": "step", "users": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Suspend User",
			Description: "Suspend a user account",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "ban"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "lookup", Types: []string{"ID", "Handle", "String", "User"}, Required: true},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "UserSelector",
						Label:    "User",
						Argument: "lookup",
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &usersSuspendArgs{
				hasLookup: in.Has("lookup"),
			}

			if err = in.Decode(args); err != nil {
				return
			}

			if args.hasLookup {
				aux := expr.Must(expr.Select(in, "lookup"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.lookupID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.lookupHandle = aux.Get().(string)
				case h.tReg.Type("String").Type():
					args.lookupEmail = aux.Get().(string)
				case h.tReg.Type("User").Type():
					args.lookupRes = aux.Get().(*types.User)
				}
			}

			return out, h.h.suspend(ctx, args)
		},
	}
}

func (h ngUsersHandler) Unsuspend() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "usersUnsuspend",
		Kind:   "function",
		Groups: []string{"Users"},
		Labels: map[string]string{"unsuspend": "step", "users": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Unsuspend User",
			Description: "Reactivate a suspended user account",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "check-circle"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "lookup", Types: []string{"ID", "Handle", "String", "User"}, Required: true},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "UserSelector",
						Label:    "User",
						Argument: "lookup",
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &usersUnsuspendArgs{
				hasLookup: in.Has("lookup"),
			}

			if err = in.Decode(args); err != nil {
				return
			}

			if args.hasLookup {
				aux := expr.Must(expr.Select(in, "lookup"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.lookupID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.lookupHandle = aux.Get().(string)
				case h.tReg.Type("String").Type():
					args.lookupEmail = aux.Get().(string)
				case h.tReg.Type("User").Type():
					args.lookupRes = aux.Get().(*types.User)
				}
			}

			return out, h.h.unsuspend(ctx, args)
		},
	}
}
