package service

import (
	"context"
	"strings"

	internalAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// registerWeblinks teaches weblink to name links to projects and their
// requests, people, roles, groups, applications, auth clients, agents,
// chatbots and Messaging rooms, each through its service and so under the
// asker's access.
func registerWeblinks() {
	weblink.Register("system:project", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		p, err := DefaultProject.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		return firstNonEmpty(p.Meta.Short, p.Handle), "", nil
	})

	weblink.Register("system:project-request", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		r, err := DefaultProjectRequest.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		where := ""
		if p, err := DefaultProject.FindByID(ctx, r.ProjectID); err == nil {
			where = firstNonEmpty(p.Meta.Short, p.Handle)
		}
		return r.Title, where, nil
	})

	weblink.Register("system:user", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		u, err := DefaultUser.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		return firstNonEmpty(u.Name, u.Handle), "", nil
	})

	weblink.Register("system:role", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		r, err := DefaultRole.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		return firstNonEmpty(r.Name, r.Handle), "", nil
	})

	weblink.Register("system:user-group", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		g, err := DefaultUserGroup.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		name := ""
		if g.Meta != nil {
			name = g.Meta.Short
		}
		return firstNonEmpty(name, g.Handle), "", nil
	})

	weblink.Register("system:application", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		a, err := DefaultApplication.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		return a.Name, "", nil
	})

	weblink.Register("system:auth-client", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		c, err := DefaultAuthClient.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		name := ""
		if c.Meta != nil {
			name = c.Meta.Name
		}
		return firstNonEmpty(name, c.Handle), "", nil
	})

	weblink.Register("system:agent", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		a, err := DefaultAgent.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		return firstNonEmpty(a.Meta.Short, a.Handle), "", nil
	})

	weblink.Register("system:chatbot", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		c, err := DefaultChatbot.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		return firstNonEmpty(c.Name, c.Handle), "", nil
	})

	weblink.Register("system:chat-room", weblinkChatRoom)
}

// weblinkChatRoom names a room its asker is in: a room by its name, a private
// conversation by its other people.
func weblinkChatRoom(ctx context.Context, ref weburl.Ref) (string, string, error) {
	r, err := DefaultChat.Room(ctx, ref.ID)
	if err != nil {
		return "", "", err
	}
	if r.Kind != types.ChatRoomKindDirect {
		return r.Name, "", nil
	}

	me := internalAuth.GetIdentityFromContext(ctx).Identity()
	names := []string{}
	for _, m := range r.Members {
		if m.UserID == me {
			continue
		}
		if u, err := store.LookupUserByID(ctx, DefaultStore, m.UserID); err == nil {
			names = append(names, firstNonEmpty(u.Name, u.Handle))
		}
	}
	return strings.Join(names, ", "), "", nil
}
