package rest

import (
	"context"

	"github.com/crusttech/human/server/federation/rest/request"
	"github.com/crusttech/human/server/federation/service"
	"github.com/crusttech/human/server/federation/types"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	nodeServicer interface {
		Search(ctx context.Context, f types.NodeFilter) (types.NodeSet, types.NodeFilter, error)
		Create(ctx context.Context, n *types.Node) (*types.Node, error)
		CreateFromPairingURI(ctx context.Context, uri string) (*types.Node, error)
		FindByID(ctx context.Context, ID uint64) (*types.Node, error)
		Update(ctx context.Context, n *types.Node) (*types.Node, error)
		DeleteByID(ctx context.Context, ID uint64) error
		UndeleteByID(ctx context.Context, ID uint64) error

		Pair(ctx context.Context, nodeID uint64) error
		HandshakeConfirm(ctx context.Context, nodeID uint64) error
		HandshakeComplete(ctx context.Context, nodeID uint64, token string) error

		RegenerateNodeURI(ctx context.Context, nodeID uint64) (string, error)
		Invitation(ctx context.Context, nodeID uint64) (string, string, error)
		Invite(ctx context.Context, nodeID uint64, email string) error
	}

	Node struct {
		node nodeServicer
	}

	moduleSetPayload struct {
		Filter types.NodeFilter `json:"filter"`
		Set    []*nodePayload   `json:"set"`
	}

	nodePayload struct {
		*types.Node

		CanManageNode   bool `json:"canManageNode"`
		CanCreateModule bool `json:"canCreateModule"`
	}
)

func (Node) New() *Node {
	return &Node{
		node: service.DefaultNode,
	}
}

// makeFilter builds the search filter for the hand-written Search controller.
func (ctrl Node) makeFilter(ctx context.Context, r *request.NodeSearch) (types.NodeFilter, error) {
	var (
		err error
		f   = types.NodeFilter{
			Query:   r.Query,
			Status:  r.Status,
			Deleted: filter.State(r.Deleted),
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

// beforeCreate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The create api is genSkipped (the
// hand-written Create branches on pairingURI), so this hook is part of the
// generated-controller contract but currently unused.
func (ctrl Node) beforeCreate(ctx context.Context, res *types.Node, r *request.NodeCreate) error {
	return nil
}

// beforeUpdate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Update controller
// already mapped the plain-value params (and ID).
func (ctrl Node) beforeUpdate(ctx context.Context, res *types.Node, r *request.NodeUpdate) error {
	return nil
}

func (ctrl Node) Search(ctx context.Context, r *request.NodeSearch) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, f, err := ctrl.node.Search(ctx, f)

	return ctrl.makeFilterPayload(ctx, set, f, err)
}

func (ctrl Node) Create(ctx context.Context, r *request.NodeCreate) (interface{}, error) {
	if r.PairingURI != "" {
		return ctrl.node.CreateFromPairingURI(ctx, r.PairingURI)
	} else {
		n := &types.Node{
			BaseURL: r.BaseURL,
			Name:    r.Name,
			Contact: r.Contact,
		}

		n, err := ctrl.node.Create(ctx, n)
		return ctrl.makePayload(ctx, n, err)
	}
}

func (ctrl Node) GenerateURI(ctx context.Context, r *request.NodeGenerateURI) (interface{}, error) {
	return ctrl.node.RegenerateNodeURI(ctx, r.NodeID)
}

// Invitation is the pairing invitation email as it would be sent now.
func (ctrl Node) Invitation(ctx context.Context, r *request.NodeInvitation) (interface{}, error) {
	subject, html, err := ctrl.node.Invitation(ctx, r.NodeID)
	if err != nil {
		return nil, err
	}

	return map[string]string{"subject": subject, "html": html}, nil
}

func (ctrl Node) Invite(ctx context.Context, r *request.NodeInvite) (interface{}, error) {
	return api.OK(), ctrl.node.Invite(ctx, r.NodeID, r.Email)
}

func (ctrl Node) Pair(ctx context.Context, r *request.NodePair) (interface{}, error) {
	return api.OK(), ctrl.node.Pair(ctx, r.NodeID)
}

func (ctrl Node) HandshakeConfirm(ctx context.Context, r *request.NodeHandshakeConfirm) (interface{}, error) {
	return api.OK(), ctrl.node.HandshakeConfirm(ctx, r.NodeID)
}

func (ctrl Node) HandshakeComplete(ctx context.Context, r *request.NodeHandshakeComplete) (interface{}, error) {
	return api.OK(), ctrl.node.HandshakeComplete(ctx, r.NodeID, r.AuthToken)
}

func (ctrl Node) makePayload(ctx context.Context, m *types.Node, err error) (*nodePayload, error) {
	if err != nil || m == nil {
		return nil, err
	}

	return &nodePayload{
		Node: m,

		CanCreateModule: service.DefaultAccessControl.CanCreateModuleOnNode(ctx, m),
		CanManageNode:   service.DefaultAccessControl.CanManageNode(ctx, m),
	}, nil
}

func (ctrl Node) makeFilterPayload(ctx context.Context, nn types.NodeSet, f types.NodeFilter, err error) (*moduleSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &moduleSetPayload{Filter: f, Set: make([]*nodePayload, len(nn))}

	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return msp, nil
}
