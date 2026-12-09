package websocket

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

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

		// display names for the people a session is told about, and how
		// long one is kept
		namer    UserNamer
		names    map[uint64]cachedName
		namesTTL time.Duration
		nl       sync.Mutex

		// whether a viewer may read what somebody else has open, so may be
		// told they are on the same screen
		gate PresenceGate

		// whether a viewer may be told that somebody is writing into a
		// thread, and when each session's last ping went on
		threadGate ThreadGate
		typing     typingClock

		// who is online, away or offline, who may be told, and who watches
		status     *statusBook
		statusGate StatusGate

		// session id => the people message it was last sent
		told map[uint64]string
		tl   sync.Mutex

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
		status:         newStatusBook(),
		names:          make(map[uint64]cachedName),
		told:           make(map[uint64]string),
		typing:         typingClock{allowed: make(map[uint64]typingAllowance)},
		namesTTL:       time.Minute,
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
	i := s.Identity()
	if i != nil {
		ws.storeSession(s, i.Identity(), s.id)
	}
	ws.l.Unlock()
	if i != nil {
		ws.joinStatus(s.id, i.Identity())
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

	ws.tl.Lock()
	delete(ws.told, s.id)
	ws.tl.Unlock()
	ws.typing.forget(s.id)
	ws.leaveStatus(s.id)

	// After the lock: the others are told through the session map.
	ws.tellPresence(ws.presence.clear(s.id))
}

// setPresence replaces a session's place and tells every session on the old
// or the new screen who is now there, the declaring one included. A resource
// or container the declarer may not read is left out, so nobody watches it
// by naming it.
func (ws *server) setPresence(sid, uid uint64, viewer auth.Identifiable, d payloadPresence) {
	if ws.gate != nil && viewer != nil {
		readable := make([]string, 0, len(d.Resources))
		for _, r := range d.Resources {
			if ws.gate(viewer, r) {
				readable = append(readable, r)
			}
		}
		d.Resources = readable
		if d.Container != "" && !ws.gate(viewer, d.Container) {
			d.Container = ""
		}
	}
	ws.tellPresence(ws.presence.set(sid, uid, viewer, d))
}

// SetUserNamer gives the server a way to name the people it reports.
func (ws *server) SetUserNamer(n UserNamer) {
	ws.namer = n
}

// SetPresenceGate gives the server a way to tell whether a viewer may read
// what somebody else has open; without one every declaration is taken as is.
func (ws *server) SetPresenceGate(g PresenceGate) {
	ws.gate = g
}

type cachedName struct {
	name string
	at   time.Time
}

// Names answers the display names the namer knows for the given IDs. A name
// is kept for a while: presence names the same people on every move.
func (ws *server) Names(ids []uint64) map[string]string {
	if ws.namer == nil || len(ids) == 0 {
		return nil
	}

	out := make(map[string]string, len(ids))
	missing := make([]uint64, 0, len(ids))
	now := time.Now()

	ws.nl.Lock()
	for _, id := range ids {
		if c, ok := ws.names[id]; ok && now.Sub(c.at) < ws.namesTTL {
			if c.name != "" {
				out[strconv.FormatUint(id, 10)] = c.name
			}
			continue
		}
		missing = append(missing, id)
	}
	ws.nl.Unlock()

	if len(missing) == 0 {
		return out
	}

	found := ws.namer(missing)
	ws.nl.Lock()
	for _, id := range missing {
		name := found[id]
		ws.names[id] = cachedName{name: name, at: now}
		if name != "" {
			out[strconv.FormatUint(id, 10)] = name
		}
	}
	ws.nl.Unlock()
	return out
}

// tellPresence sends each of the sessions the people on its screen now.
func (ws *server) tellPresence(sids []uint64) {
	for _, sid := range sids {
		me, people := ws.presence.view(sid, ws.gate)
		if me == nil {
			continue
		}
		ids := make([]uint64, 0, len(people))
		for _, p := range people {
			if id, err := strconv.ParseUint(p.ID, 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
		names := ws.Names(ids)
		for i := range people {
			people[i].Name = names[people[i].ID]
		}
		pb, err := MarshalPayload(payloadTypePresence, presencePeople{People: people})
		if err != nil {
			continue
		}
		// A session is not told what it already knows.
		ws.tl.Lock()
		same := ws.told[sid] == string(pb)
		ws.told[sid] = string(pb)
		ws.tl.Unlock()
		if same {
			continue
		}
		ws.sendToSessions(map[uint64]uint64{sid: me.uid}, pb)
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

	targets := ws.presence.watchers(resource)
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
