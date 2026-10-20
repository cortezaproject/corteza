package websocket

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"sync"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/slice"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type (
	tokenValidator func(context.Context, string) (auth.Identifiable, error)

	server struct {
		config options.WebsocketOpt
		logger *zap.Logger

		// user id => session id => session
		sessions map[uint64]map[uint64]io.Writer

		// keep lock on session map changes
		l sync.RWMutex

		// who has which resource open
		presence *presence

		// display names for the people in a presence broadcast
		namer UserNamer

		tokenValidator tokenValidator
	}
)

var (
	// upgrader handles websocket requests from peers
	upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,

		// Allow connections from any Origin
		CheckOrigin: func(r *http.Request) bool { return true },
	}
)

func Server(logger *zap.Logger, config options.WebsocketOpt, tv tokenValidator) *server {
	if !config.LogEnabled {
		logger = zap.NewNop()
	}

	return &server{
		config:         config,
		logger:         logger.Named("websocket"),
		sessions:       make(map[uint64]map[uint64]io.Writer),
		presence:       newPresence(),
		tokenValidator: tv,
	}
}

func (ws *server) Open(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	conn, err := upgrader.Upgrade(w, r, nil)
	if _, ok := err.(websocket.HandshakeError); ok {
		errors.ProperlyServeHTTP(w, r, errors.Internal("need a websocket handshake"), false)
		return
	} else if err != nil {
		errors.ProperlyServeHTTP(w, r, errors.Internal("failed to upgrade connection").Wrap(err), false)
		return
	}

	// init new session
	//
	// session will add itself back to server's session map when
	// ready (if user authenticates itself)
	ses := Session(ctx, ws, conn)

	if err = ses.Handle(); err != nil {
		ws.logger.Warn("websocket session handler error", zap.Error(err))
	}
}

// Send delivers payload to one, more or all users
//
// Omit userIDs to deliver to ALL users
func (ws *server) Send(t string, payload interface{}, userIDs ...uint64) error {
	pb, err := MarshalPayload(t, payload)
	if err != nil {
		return err
	}

	var (
		sendToAll = len(userIDs) == 0
		uMap      = slice.ToUint64BoolMap(userIDs)
	)

	ws.l.RLock()
	defer ws.l.RUnlock()

	for uid := range ws.sessions {
		if sendToAll || (!sendToAll && uMap[uid]) {
			for _, s := range ws.sessions[uid] {
				_, err = s.Write(pb)
			}
		}
	}

	return nil
}

func (ws *server) StoreSession(s *session) {
	ws.l.Lock()
	defer ws.l.Unlock()
	if i := s.Identity(); i != nil {
		ws.storeSession(s, i.Identity(), s.id)
	}
}

func (ws *server) storeSession(w io.Writer, uid, sid uint64) {
	if ws.sessions[uid] == nil {
		ws.sessions[uid] = make(map[uint64]io.Writer)

	}

	ws.sessions[uid][sid] = w
}

func (ws *server) RemoveSession(s *session) {
	ws.l.Lock()
	if i := s.Identity(); i != nil {
		uid := i.Identity()
		delete(ws.sessions[uid], s.id)

		if len(ws.sessions[uid]) == 0 {
			delete(ws.sessions, uid)
		}
	}
	ws.l.Unlock()

	// After the lock: the others are told through the session map.
	ws.broadcastPresence(ws.presence.clear(s.id))
}

// setPresence replaces what a session has open and tells every session on a
// resource whose set of people changed, the declaring one included.
func (ws *server) setPresence(sid, uid uint64, resources []string) {
	ws.broadcastPresence(ws.presence.set(sid, uid, resources))
}

// SetUserNamer gives the server a way to name the people it reports.
func (ws *server) SetUserNamer(n UserNamer) {
	ws.namer = n
}

// Names answers the display names the namer knows for the given IDs.
func (ws *server) Names(ids []uint64) map[string]string {
	if ws.namer == nil || len(ids) == 0 {
		return nil
	}
	out := make(map[string]string, len(ids))
	for id, name := range ws.namer(ids) {
		if name != "" {
			out[strconv.FormatUint(id, 10)] = name
		}
	}
	return out
}

func (ws *server) broadcastPresence(resources []string) {
	for _, r := range resources {
		users := ws.presence.users(r)
		ids := make([]uint64, 0, len(users))
		for _, u := range users {
			if id, err := strconv.ParseUint(u, 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
		pb, err := MarshalPayload(payloadTypePresence, presenceUsers{Resource: r, Users: users, Names: ws.Names(ids)})
		if err != nil {
			continue
		}
		ws.sendToSessions(ws.presence.sessions(r), pb)
	}
}

// SendToWatchers delivers payload to every session that has resource open,
// except the sessions of exceptUserID: the person whose save it reports has
// no use for the news.
func (ws *server) SendToWatchers(resource, kind string, payload interface{}, exceptUserID uint64) error {
	pb, err := MarshalPayload(kind, payload)
	if err != nil {
		return err
	}

	targets := ws.presence.sessions(resource)
	for sid, uid := range targets {
		if uid == exceptUserID {
			delete(targets, sid)
		}
	}
	ws.sendToSessions(targets, pb)
	return nil
}

// sendToSessions writes to the given sessions (session id => user id) only.
func (ws *server) sendToSessions(targets map[uint64]uint64, pb []byte) {
	ws.l.RLock()
	defer ws.l.RUnlock()

	for sid, uid := range targets {
		if w := ws.sessions[uid][sid]; w != nil {
			_, _ = w.Write(pb)
		}
	}
}
