package service

import (
	"context"
	"crypto/subtle"
	"fmt"
	stdhtml "html"
	"io"
	"net/http"
	netmail "net/mail"
	"net/url"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/federation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/mail"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	gomail "gopkg.in/mail.v2"
)

const (
	TokenLength = 32

	// The shipped template pair of the pairing invitation email.
	inviteTemplate = "federation_node_invite"
)

type (
	tokenIssuer func(context.Context, auth.Identifiable) (token []byte, err error)

	nodeServices struct {
		sysUser     service.UserService
		tokenIssuer tokenIssuer
		name        string
		host        string
		baseURL     string
		handshaker  nodeHandshaker

		// The template renderer and mail sender of the invitation email;
		// system's DefaultRenderer and mail.Send when nil.
		renderer inviteRenderer
		sendMail func(*gomail.Message) error
	}

	inviteRenderer interface {
		FindByHandle(ctx context.Context, handle string) (*sysTypes.Template, error)
		Render(ctx context.Context, templateID uint64, dstType string, variables map[string]interface{}, options map[string]string, aux sysTypes.TemplateRenderAux) (io.ReadSeeker, error)
	}

	nodeAccessController interface {
		CanPair(ctx context.Context) bool
		CanSearchNodes(ctx context.Context) bool
		CanCreateNode(ctx context.Context) bool
		CanManageNode(ctx context.Context, r *types.Node) bool
	}

	nodeUpdateHandler func(ctx context.Context, n *types.Node) error

	nodeHandshaker interface {
		Init(ctx context.Context, n *types.Node, authToken string) error
		Complete(ctx context.Context, n *types.Node, authToken string) error
	}
)

func Node(s store.Storer, u service.UserService, al actionlog.Recorder, th tokenIssuer, options options.FederationOpt, sopt options.HttpServerOpt, ac nodeAccessController) *node {
	return &node{
		store:     s,
		actionlog: al,
		ac:        ac,
		services: &nodeServices{
			sysUser:     u,
			tokenIssuer: th,
			name:        options.Label,
			host:        options.Host,
			baseURL:     fmt.Sprintf("%s/federation", strings.TrimRight(sopt.ApiBaseUrl, "/")),
			handshaker:  HttpHandshake(http.DefaultClient),
		},
	}
}

func (svc *node) SetHandshaker(h nodeHandshaker) {
	svc.services.handshaker = h
}

// onSearch implements the actual search logic
func (svc *node) onSearch(ctx context.Context, filter types.NodeFilter, aProps *nodeActionProps) (types.NodeSet, types.NodeFilter, error) {
	filter.Check = func(res *types.Node) (bool, error) {
		if !svc.ac.CanManageNode(ctx, res) {
			return false, NodeErrNotAllowedToManage()
		}
		return true, nil
	}

	return store.SearchFederationNodes(ctx, svc.store, filter)
}

// onCreate implements the actual create logic
func (svc *node) onCreate(ctx context.Context, new *types.Node) error {
	return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		n := &types.Node{
			ID:        nextID(),
			Name:      new.Name,
			BaseURL:   new.BaseURL,
			Contact:   new.Contact,
			Status:    types.NodeStatusPending,
			CreatedAt: *now(),
		}

		*new = *n

		return store.CreateFederationNode(ctx, s, new)
	})
}

// onUpdate hook: called inside the gen Update after guard/staleness checks, before field copy and store.Update
func (svc *node) onUpdate(ctx context.Context, s store.Storer, upd *types.Node, res *types.Node, aProps *nodeActionProps, before func() error, after func() error) error {
	res.Name = upd.Name
	res.BaseURL = upd.BaseURL
	res.Contact = upd.Contact
	// Stamp upd so the generated field-copy (res.UpdatedBy = upd.UpdatedBy) that
	// runs after this hook applies it; stamping res would be overwritten with 0.
	upd.UpdatedBy = auth.GetIdentityFromContext(ctx).Identity()
	return nil
}

// guard runs before update, delete and undelete: nodes are managed only by
// users allowed to manage them
func (svc *node) guard(ctx context.Context, res *types.Node) error {
	if !svc.ac.CanManageNode(ctx, res) {
		return NodeErrNotAllowedToManage()
	}

	return nil
}

// onDelete soft-deletes the node
func (svc *node) onDelete(ctx context.Context, s store.Storer, res *types.Node, aProps *nodeActionProps) error {
	res.DeletedAt = now()
	res.DeletedBy = auth.GetIdentityFromContext(ctx).Identity()
	return store.UpdateFederationNode(ctx, s, res)
}

// onUndelete restores a soft-deleted node
func (svc *node) onUndelete(ctx context.Context, s store.Storer, res *types.Node, aProps *nodeActionProps) error {
	res.DeletedAt = nil
	res.DeletedBy = 0
	return store.UpdateFederationNode(ctx, s, res)
}

// onRead loads and checks access to a node
func (svc *node) onRead(ctx context.Context, aProps *nodeActionProps, ID uint64) (*types.Node, error) {
	n, err := loadNode(ctx, svc.store, ID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanManageNode(ctx, n) {
		return nil, NodeErrNotAllowedToManage()
	}

	aProps.setNode(n)
	return n, nil
}

// onCreateFromPairingURI decodes a pairing URI and creates/updates a node
func (svc *node) onCreateFromPairingURI(ctx context.Context, aProps *nodeActionProps, uri string) (*types.Node, error) {
	n, err := svc.decodePairingURI(uri)
	if err != nil {
		return nil, err
	}

	aProps.setPairingURI(uri)

	existing, err := store.LookupFederationNodeByBaseURLSharedNodeID(ctx, svc.store, n.BaseURL, n.SharedNodeID)
	if err == nil {
		aProps.setNode(existing)
	}

	if err != nil && !isStoreNotFound(err) {
		return nil, err
	}

	if isStoreNotFound(err) {
		if !svc.ac.CanCreateNode(ctx) {
			return n, NodeErrNotAllowedToCreate()
		}

		n.ID = nextID()
		n.CreatedAt = *now()
		n.UpdatedBy = auth.GetIdentityFromContext(ctx).Identity()
		n.Status = types.NodeStatusPending

		return n, store.CreateFederationNode(ctx, svc.store, n)
	}

	if !svc.ac.CanManageNode(ctx, n) {
		return n, NodeErrNotAllowedToManage()
	}

	existing.Status = types.NodeStatusPending
	existing.AuthToken = ""
	existing.PairToken = n.PairToken
	existing.UpdatedBy = auth.GetIdentityFromContext(ctx).Identity()
	existing.UpdatedAt = now()
	return existing, store.UpdateFederationNode(ctx, svc.store, existing)
}

// onRegenerateNodeURI regenerates the pairing token and returns the new URI
func (svc *node) onRegenerateNodeURI(ctx context.Context, aProps *nodeActionProps, nodeID uint64) (string, error) {
	var uri string

	_, err := svc.updater(
		ctx,
		nodeID,
		NodeActionOttRegenerated,
		func(ctx context.Context, n *types.Node) error {
			// a new pairing URI lets its holder pair with this node
			if err := svc.guard(ctx, n); err != nil {
				return err
			}

			n.PairToken = string(rand.Bytes(TokenLength))
			return nil
		},
		func(ctx context.Context, n *types.Node) error {
			uri = svc.makePairingURI(n)
			return nil
		},
	)

	return uri, err
}

// onInvitation renders the pairing invitation for the node's current pairing link.
func (svc *node) onInvitation(ctx context.Context, aProps *nodeActionProps, nodeID uint64) (string, string, error) {
	_, payload, err := svc.invitationPayload(ctx, aProps, nodeID)
	if err != nil {
		return "", "", err
	}

	return svc.renderInvitation(ctx, payload)
}

// onInvite emails the pairing invitation for the node's current pairing link.
func (svc *node) onInvite(ctx context.Context, aProps *nodeActionProps, nodeID uint64, email string) error {
	aProps.setEmail(email)

	addr, err := netmail.ParseAddress(strings.TrimSpace(email))
	if err != nil {
		return NodeErrInviteFailed().Wrap(err)
	}

	_, payload, err := svc.invitationPayload(ctx, aProps, nodeID)
	if err != nil {
		return err
	}
	payload["EmailAddress"] = addr.Address

	subject, html, err := svc.renderInvitation(ctx, payload)
	if err != nil {
		return NodeErrInviteFailed().Wrap(err)
	}

	msg := mail.New()
	msg.SetAddressHeader("To", addr.Address, "")
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", html)

	send := svc.services.sendMail
	if send == nil {
		send = func(m *gomail.Message) error { return mail.Send(m) }
	}

	if err = send(msg); err != nil {
		return NodeErrInviteFailed().Wrap(err)
	}

	return nil
}

// invitationPayload loads the node, checks it may be managed and has a pairing
// link, and returns what the invitation templates read.
func (svc *node) invitationPayload(ctx context.Context, aProps *nodeActionProps, nodeID uint64) (*types.Node, map[string]interface{}, error) {
	n, err := loadNode(ctx, svc.store, nodeID)
	if err != nil {
		return nil, nil, err
	}

	aProps.setNode(n)

	if err = svc.guard(ctx, n); err != nil {
		return nil, nil, err
	}

	if n.PairToken == "" {
		return nil, nil, NodeErrPairingLinkMissing()
	}

	return n, map[string]interface{}{
		"URL":        svc.makePairingURI(n),
		"ServerName": svc.services.name,
		"NodeName":   n.Name,
		"SenderName": svc.senderName(ctx),
	}, nil
}

// senderName is how the invitation names the signed-in user: their name, or
// their email when they have none.
func (svc *node) senderName(ctx context.Context) string {
	if svc.services.sysUser == nil {
		return ""
	}

	suCtx := auth.SetIdentityToContext(ctx, auth.ServiceUser())
	u, err := svc.services.sysUser.FindByID(suCtx, auth.GetIdentityFromContext(ctx).Identity())
	if err != nil || u == nil {
		return ""
	}

	if u.Name != "" {
		return u.Name
	}

	return u.Email
}

// renderInvitation renders the invitation's subject and HTML body from the
// shipped templates, as the service user so that rendering needs no template
// permissions.
func (svc *node) renderInvitation(ctx context.Context, payload map[string]interface{}) (subject, html string, err error) {
	r := svc.services.renderer
	if r == nil {
		r = service.DefaultRenderer
	}

	suCtx := auth.SetIdentityToContext(ctx, auth.ServiceUser())
	render := func(handle string, payload map[string]interface{}) (string, error) {
		t, err := r.FindByHandle(suCtx, handle)
		if err != nil {
			return "", fmt.Errorf("template %s: %w", handle, err)
		}

		out, err := r.Render(suCtx, t.ID, "text/plain", payload, nil, sysTypes.TemplateRenderAux{})
		if err != nil {
			return "", fmt.Errorf("template %s: %w", handle, err)
		}

		b, err := io.ReadAll(out)
		return string(b), err
	}

	if subject, err = render(inviteTemplate+"_subject", payload); err != nil {
		return
	}

	// The renderer prints values as they are, so the body gets them escaped.
	escaped := make(map[string]interface{}, len(payload))
	for k, v := range payload {
		if str, ok := v.(string); ok {
			v = stdhtml.EscapeString(str)
		}
		escaped[k] = v
	}

	html, err = render(inviteTemplate+"_content", escaped)
	return strings.TrimSpace(subject), html, err
}

// onPair sends a pairing request to the remote node
func (svc *node) onPair(ctx context.Context, aProps *nodeActionProps, nodeID uint64) error {
	ctx = auth.SetIdentityToContext(ctx, auth.FederationUser())

	_, err := svc.updater(
		ctx,
		nodeID,
		NodeActionPair,
		func(ctx context.Context, n *types.Node) error {
			u, err := svc.fetchFederatedUser(ctx, n)
			if err != nil {
				return err
			}

			accessToken, err := svc.services.tokenIssuer(ctx, u)
			if err != nil {
				return err
			}

			n.UpdatedBy = auth.GetIdentityFromContext(ctx).Identity()
			n.UpdatedAt = now()

			if err = svc.services.handshaker.Init(ctx, n, string(accessToken)); err != nil {
				return err
			}

			n.Status = types.NodeStatusPairRequested
			return nil
		},
		nil,
	)

	return err
}

// onHandshakeInit handles the incoming pairing request on server A
func (svc *node) onHandshakeInit(ctx context.Context, aProps *nodeActionProps, nodeID uint64, pairToken string, sharedNodeID uint64, authToken string) error {
	_, err := svc.updater(
		ctx,
		sharedNodeID,
		NodeActionHandshakeInit,
		func(ctx context.Context, n *types.Node) error {
			// nodes without generated pair token must not be paired with an empty one
			if n.PairToken == "" || subtle.ConstantTimeCompare([]byte(n.PairToken), []byte(pairToken)) != 1 {
				return NodeErrPairingTokenInvalid()
			}

			n.SharedNodeID = sharedNodeID
			n.AuthToken = authToken
			n.UpdatedBy = auth.GetIdentityFromContext(ctx).Identity()
			n.UpdatedAt = now()
			n.Status = types.NodeStatusPairRequested
			return nil
		},
		func(ctx context.Context, n *types.Node) error {
			return nil
		},
	)

	return err
}

// onHandshakeConfirm confirms the handshake on server A
func (svc *node) onHandshakeConfirm(ctx context.Context, aProps *nodeActionProps, nodeID uint64) error {
	_, err := svc.updater(ctx, nodeID, NodeActionHandshakeConfirm, func(ctx context.Context, n *types.Node) error {
		u, err := svc.fetchFederatedUser(ctx, n)
		if err != nil {
			return err
		}

		var accessToken []byte
		if accessToken, err = svc.services.tokenIssuer(ctx, u); err != nil {
			return fmt.Errorf("could not confirm handshake: %w", err)
		}

		n.UpdatedBy = auth.GetIdentityFromContext(ctx).Identity()
		n.UpdatedAt = now()

		if err = svc.services.handshaker.Complete(ctx, n, string(accessToken)); err != nil {
			return err
		}

		// the pairing token is single use: once paired, a leaked pairing
		// URI must not be able to start the handshake over
		n.PairToken = ""
		n.Status = types.NodeStatusPaired
		return nil
	}, nil)

	return err
}

// onHandshakeComplete handles the handshake completion on server B
func (svc *node) onHandshakeComplete(ctx context.Context, aProps *nodeActionProps, sharedNodeID uint64, token string) error {
	n, err := store.LookupFederationNodeBySharedNodeID(ctx, svc.store, sharedNodeID)
	if err != nil {
		return err
	}

	_, err = svc.updater(ctx, n.ID, NodeActionHandshakeComplete, func(ctx context.Context, n *types.Node) error {
		n.AuthToken = token
		n.PairToken = ""
		n.Status = types.NodeStatusPaired
		n.UpdatedBy = auth.GetIdentityFromContext(ctx).Identity()
		n.UpdatedAt = now()
		return nil
	}, nil)

	return err
}

func (svc node) updater(ctx context.Context, nodeID uint64, action func(...*nodeActionProps) *nodeAction, fn, afterFn nodeUpdateHandler) (*types.Node, error) {
	var (
		err    error
		n      *types.Node
		aProps = &nodeActionProps{node: &types.Node{ID: nodeID}}
	)

	err = func() error {
		n, err = loadNode(ctx, svc.store, nodeID)

		if err != nil {
			return err
		}

		aProps.setNode(n)

		if err = fn(ctx, n); err != nil {
			return err
		}

		if err = store.UpdateFederationNode(ctx, svc.store, n); err != nil {
			return err
		}

		if afterFn != nil {
			if err = afterFn(ctx, n); err != nil {
				return err
			}
		}

		return nil
	}()

	return n, svc.recordAction(ctx, aProps, action, err)
}

func (svc node) FindBySharedNodeID(ctx context.Context, sharedNodeID uint64) (*types.Node, error) {
	n, err := store.LookupFederationNodeBySharedNodeID(ctx, svc.store, sharedNodeID)

	if n != nil && !svc.ac.CanManageNode(ctx, n) {
		return nil, NodeErrNotAllowedToManage()
	}

	if n != nil {
		// all federated users share the same role, make sure they only get to their own node
		// matched by email since users can change their own handle
		u, _ := store.LookupUserByID(ctx, svc.store, auth.GetIdentityFromContext(ctx).Identity())
		if u != nil && strings.HasSuffix(u.Email, federatedUserEmailSuffix) && u.Email != federatedUserEmail(n) {
			return nil, NodeErrNotAllowedToManage()
		}
	}

	return n, err
}

const (
	federatedUserHandlePrefix = "federation_"
	federatedUserEmailSuffix  = "@federation.human"
)

// FederatedUserIDs lists the users that federation acts as on this server,
// read from the store rather than through the caller's permissions
func FederatedUserIDs(ctx context.Context, s store.Users) ([]uint64, error) {
	uu, _, err := store.SearchUsers(ctx, s, sysTypes.UserFilter{})
	if err != nil {
		return nil, err
	}

	ids := []uint64{auth.FederationUser().ID}
	for _, u := range uu {
		if strings.HasSuffix(u.Email, federatedUserEmailSuffix) {
			ids = append(ids, u.ID)
		}
	}

	return ids, nil
}

func federatedUserHandle(n *types.Node) string {
	return fmt.Sprintf("%s%d", federatedUserHandlePrefix, n.ID)
}

func federatedUserEmail(n *types.Node) string {
	return fmt.Sprintf("%d%s", n.ID, federatedUserEmailSuffix)
}

func (svc node) FindByID(ctx context.Context, nodeID uint64) (n *types.Node, err error) {
	if n, err = loadNode(ctx, svc.store, nodeID); err != nil {
		return
	}

	if !svc.ac.CanManageNode(ctx, n) {
		return nil, NodeErrNotAllowedToManage()
	}

	return
}

// Looks for existing user or creates a new one
func (svc node) fetchFederatedUser(ctx context.Context, n *types.Node) (*sysTypes.User, error) {
	uHandle := federatedUserHandle(n)

	u, err := svc.services.sysUser.FindByHandle(ctx, uHandle)
	if err == nil {
		return u, nil
	}

	if service.UserErrNotFound().Is(err) {
		user := &sysTypes.User{
			Email:  federatedUserEmail(n),
			Handle: uHandle,
		}

		AddFederationLabel(user, "federation", n.BaseURL)

		r, err := store.LookupRoleByHandle(ctx, service.DefaultStore, "federation")
		if err != nil {
			return nil, err
		}

		ctxfed := auth.SetIdentityToContext(ctx, auth.FederationUser())

		// The node's account has a made-up address: nobody to invite.
		u, err = svc.services.sysUser.Create(service.WithoutInvite(ctxfed), user)
		if err != nil {
			return nil, err
		}

		if err = service.DefaultRole.MemberAdd(ctxfed, r.ID, u.ID); err != nil {
			return nil, err
		}

		u.SetRoles(append(u.Roles(), r.ID)...)

		return u, nil
	}

	return nil, err
}

// decodePairingURI decodes URI (string) to federation node
func (node) decodePairingURI(uri string) (*types.Node, error) {
	var (
		n = &types.Node{}
	)

	return n, func() error {
		parsedURI, err := url.Parse(uri)
		if err != nil {
			return NodeErrPairingURIInvalid().Wrap(err)
		}

		n.PairToken, _ = parsedURI.User.Password()
		if len(n.PairToken) != TokenLength {
			return NodeErrPairingURITokenInvalid()
		}

		n.SharedNodeID, err = strconv.ParseUint(parsedURI.User.Username(), 10, 64)
		if err != nil || n.SharedNodeID == 0 {
			return NodeErrPairingURISourceIDInvalid().Wrap(err)
		}

		n.Name = parsedURI.Query().Get("name")
		n.BaseURL = fmt.Sprintf("%s://%s/%s", parsedURI.Scheme, parsedURI.Host, strings.Trim(parsedURI.Path, "/"))
		return nil
	}()
}

// makePairingURI encodes details about this deployment and pairing token into sharable URI
func (svc node) makePairingURI(n *types.Node) string {
	uri := url.URL{
		Scheme: "https",
		User:   url.UserPassword(strconv.FormatUint(n.ID, 10), n.PairToken),
		Host:   svc.services.host,
		Path:   svc.services.baseURL,
	}

	qs := url.Values{}
	if len(svc.services.name) > 0 {
		qs.Add("name", svc.services.name)
	}

	if len(qs) > 0 {
		uri.RawQuery = qs.Encode()
	}

	return uri.String()
}

// isStoreNotFound checks if error is a not-found sentinel from the store
func isStoreNotFound(err error) bool {
	return err == store.ErrNotFound
}
