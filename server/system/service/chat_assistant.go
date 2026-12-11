package service

import (
	"context"
	"fmt"
	"html"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/inputguard"
	"github.com/crusttech/human/server/pkg/mention"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/pkg/xss"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/agentic/systemagents"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

const (
	// chatAssistantTold in a message's Meta.Mentioned: its @Human has been
	// answered.
	chatAssistantTold = mention.AssistantID

	// How far an assistant's answer is.
	ChatAssistantWorking = "working"
	ChatAssistantDone    = "done"
	ChatAssistantFailed  = "failed"

	// Why a failed answer has no text: the run broke, whoever it ran as may
	// not run the agent, no agent can answer, the server stopped under it, or
	// the input guard refused what it was asked.
	ChatAssistantReasonFailed      = "failed"
	ChatAssistantReasonDenied      = "denied"
	ChatAssistantReasonUnavailable = "unavailable"
	ChatAssistantReasonInterrupted = "interrupted"
	ChatAssistantReasonRefused     = "refused"
	// Too many asks are waiting in the room, or the asker asked too often.
	ChatAssistantReasonBusy = "busy"

	// A tool call of the run.
	ChatAssistantStepRunning = "running"
	ChatAssistantStepDone    = "done"
	ChatAssistantStepFailed  = "failed"

	// The earlier messages an assistant is given when nothing says how many,
	// and the most it can be given.
	ChatAssistantContextDefault = 20
	ChatAssistantContextMax     = 100

	// The assistant's name when no agent can answer.
	chatAssistantName = "@Human"

	// The longest one earlier message is, as the assistant reads it.
	chatAssistantLineMax = 2000

	// The longest a run in a conversation takes.
	chatAssistantTimeout = 5 * time.Minute

	// The most asks waiting or running in one room, and the most one person
	// makes in chatAssistantAskWindow.
	chatAssistantRoomAsks  = 3
	chatAssistantAskerAsks = 10
	chatAssistantAskWindow = 10 * time.Minute
)

type (
	// chatAssistantRunner runs an agent.
	chatAssistantRunner interface {
		Run(ctx context.Context, req *runtime.AgentRequest) (*runtime.AgentResponse, error)
	}

	// chatAssist is the answers being worked on in this process: one run at a
	// time per room, the answers queued or running with their rooms, and when
	// each person last asked.
	chatAssist struct {
		mu    sync.Mutex
		rooms map[uint64]*sync.Mutex
		live  map[uint64]uint64
		asked map[uint64][]time.Time
		wg    sync.WaitGroup
	}
)

func newChatAssist() *chatAssist {
	return &chatAssist{rooms: map[uint64]*sync.Mutex{}, live: map[uint64]uint64{}, asked: map[uint64][]time.Time{}}
}

func (as *chatAssist) room(roomID uint64) *sync.Mutex {
	as.mu.Lock()
	defer as.mu.Unlock()
	if as.rooms[roomID] == nil {
		as.rooms[roomID] = &sync.Mutex{}
	}
	return as.rooms[roomID]
}

// begin takes on the answer messageID in roomID, asked by askerID, unless
// the room has chatAssistantRoomAsks waiting or running or the asker has
// asked chatAssistantAskerAsks times within chatAssistantAskWindow.
func (as *chatAssist) begin(roomID, askerID, messageID uint64) bool {
	as.mu.Lock()
	defer as.mu.Unlock()

	inRoom := 0
	for _, id := range as.live {
		if id == roomID {
			inRoom++
		}
	}
	at := *now()
	recent := slices.DeleteFunc(as.asked[askerID], func(t time.Time) bool { return !t.After(at.Add(-chatAssistantAskWindow)) })
	if len(recent) == 0 {
		delete(as.asked, askerID)
	} else {
		as.asked[askerID] = recent
	}
	if inRoom >= chatAssistantRoomAsks || len(recent) >= chatAssistantAskerAsks {
		return false
	}

	as.asked[askerID] = append(recent, at)
	as.live[messageID] = roomID
	as.wg.Add(1)
	return true
}

func (as *chatAssist) end(messageID uint64) {
	as.mu.Lock()
	defer as.mu.Unlock()
	delete(as.live, messageID)
	as.wg.Done()
}

func (as *chatAssist) working(messageID uint64) bool {
	as.mu.Lock()
	defer as.mu.Unlock()
	_, ok := as.live[messageID]
	return ok
}

// WithAssistant gives the service the runtime that answers @Human.
func (svc *chat) WithAssistant(r chatAssistantRunner) *chat {
	svc.runtime = r
	return svc
}

// assistantOn is whether a mention of @Human is answered at all.
func (svc *chat) assistantOn() bool {
	return svc.runtime != nil && svc.assist != nil && (svc.settings == nil || !svc.settings.Messaging.Assistant.Disabled)
}

// asksAssistant is whether m newly calls on @Human, by its chip or by
// replying to answered, an assistant's answer, and notes that it did.
// Call it after noteMentioned, which rewrites who was told.
func (svc *chat) asksAssistant(m *types.ChatMessage, asked bool, answered *types.ChatMessage) bool {
	fresh := !asked && svc.assistantOn() && (mention.Assistant(m.Body) || chatAnswer(answered))
	if (asked || fresh) && !slices.Contains(m.Meta.Mentioned, chatAssistantTold) {
		m.Meta.Mentioned = append(m.Meta.Mentioned, chatAssistantTold)
	}
	return fresh
}

// chatAnswer is whether m is an assistant's answer.
func chatAnswer(m *types.ChatMessage) bool {
	return m != nil && m.Meta.Assistant != nil
}

// chatAsked is whether m's @Human has been answered already.
func chatAsked(m *types.ChatMessage) bool {
	return slices.Contains(m.Meta.Mentioned, chatAssistantTold)
}

// roomOwn is what r chose for its assistant, while the instance lets rooms
// choose; nil otherwise.
func (svc *chat) roomOwn(r *types.ChatRoom) *types.ChatRoomAssistant {
	if !svc.messaging().RoomAssistant {
		return nil
	}
	return r.Meta.Assistant
}

// roomAgentID is the agent r names for @Human, its own else the instance's;
// empty for the shipped assistant.
func (svc *chat) roomAgentID(r *types.ChatRoom) string {
	var id string
	if own := svc.roomOwn(r); own != nil {
		id = own.AgentID
	}
	if id == "" && svc.settings != nil {
		id = svc.settings.Messaging.Assistant.AgentID
	}
	return id
}

// roomAgent is the agent that answers @Human in r: the room's own, else the
// instance's, else the shipped assistant. Nil when it is gone or switched off.
func (svc *chat) roomAgent(ctx context.Context, r *types.ChatRoom) *types.Agent {
	id := svc.roomAgentID(r)

	var (
		agent *types.Agent
		err   error
	)
	if agentID, _ := strconv.ParseUint(id, 10, 64); agentID != 0 {
		agent, err = store.LookupAgentByID(ctx, svc.store, agentID)
	} else {
		agent, err = store.LookupAgentByProjectIDHandle(ctx, svc.store, 0, systemagents.AssistantHandle)
	}
	if err != nil || agent == nil || agent.DeletedAt != nil || agent.Status != "active" {
		return nil
	}
	return agent
}

// roomContext is how many earlier messages the assistant is given in r.
func (svc *chat) roomContext(r *types.ChatRoom) int {
	n := ChatAssistantContextDefault
	if svc.settings != nil && svc.settings.Messaging.Assistant.ContextMessages != nil {
		n = *svc.settings.Messaging.Assistant.ContextMessages
	}
	if own := svc.roomOwn(r); own != nil && own.OwnContext {
		n = own.ContextMessages
	}
	return min(max(n, 0), ChatAssistantContextMax)
}

// askAssistant answers ask, which calls on @Human in r: the answer is posted
// at once as a message nobody wrote, still working, and the agent then runs
// off the request, as the instance's run-as person or else as the asker, one
// run at a time per room. The asker must be allowed to run the agent either
// way. The room sees each step as it happens and the answer in place when the
// run ends.
func (svc *chat) askAssistant(ctx context.Context, r *types.ChatRoom, ask *types.ChatMessage) {
	agent := svc.roomAgent(ctx, r)
	runAs := svc.runAs()
	// the run outlives the request, with the asker's sign-in unless the
	// instance names whose access answers are read with
	runCtx := context.WithoutCancel(ctx)
	reply := &types.ChatAssistantReply{
		Name:    chatAssistantName,
		AskedBy: strconv.FormatUint(ask.CreatedBy, 10),
		AskedIn: strconv.FormatUint(ask.ID, 10),
		Status:  ChatAssistantWorking,
	}
	if agent == nil {
		reply.Status, reply.Reason = ChatAssistantFailed, ChatAssistantReasonUnavailable
	} else {
		reply.AgentID = strconv.FormatUint(agent.ID, 10)
		reply.System, reply.Icon, reply.Color = agent.Meta.System, agent.Meta.Icon, agent.Meta.Color
		if name := strings.TrimSpace(agent.Meta.Short); name != "" {
			reply.Name = name
		}
		// without a run-as person the run itself is refused
		if runAs != 0 && !svc.ac.CanRunAgent(ctx, agent) {
			reply.Status, reply.Reason = ChatAssistantFailed, ChatAssistantReasonDenied
		} else if runAs != 0 {
			var err error
			if runCtx, err = ImpersonateServiceAccount(runCtx, svc.store, runAs); err != nil {
				reply.Status, reply.Reason = ChatAssistantFailed, ChatAssistantReasonDenied
			}
		}
	}

	card := &types.ChatMessage{
		ID:        nextID(),
		TenantID:  r.TenantID,
		RoomID:    r.ID,
		CreatedAt: *now(),
		Meta:      types.ChatMessageMeta{Assistant: reply},
	}
	running := reply.Status == ChatAssistantWorking
	if running && !svc.assist.begin(r.ID, ask.CreatedBy, card.ID) {
		running = false
		reply.Status, reply.Reason = ChatAssistantFailed, ChatAssistantReasonBusy
	}
	aProps := (&chatActionProps{}).setRoom(r).setMessageID(card.ID)
	err := store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		if card.Seq, err = store.AdvanceChatRoom(ctx, s, r.ID, card.ID); err != nil {
			return err
		}
		return store.CreateChatMessage(ctx, s, card)
	})
	if err = svc.record(ctx, aProps, ChatActionAskAssistant, err); err != nil {
		if running {
			svc.assist.end(card.ID)
		}
		svc.logAssistant(card, err)
		return
	}
	svc.send(ctx, chatEventMessage, map[string]any{
		"roomID":  strconv.FormatUint(r.ID, 10),
		"message": card.Clone(),
	}, svc.roomUserIDs(ctx, r.ID)...)
	if !running {
		return
	}

	go func() {
		defer svc.assist.end(card.ID)
		turn := svc.assist.room(r.ID)
		turn.Lock()
		defer turn.Unlock()
		svc.runAssistant(runCtx, r, agent, ask, card)
	}()
}

// runAs is the instance's run-as person, 0 when answers run as the asker.
func (svc *chat) runAs() uint64 {
	if svc.settings == nil {
		return 0
	}
	id, _ := strconv.ParseUint(svc.settings.Messaging.Assistant.RunAs, 10, 64)
	return id
}

// runAssistant runs agent for ask and keeps card, the answer, up to date.
func (svc *chat) runAssistant(ctx context.Context, r *types.ChatRoom, agent *types.Agent, ask, card *types.ChatMessage) {
	var (
		reply   = card.Meta.Assistant
		started = time.Now()
		convID  uint64
		output  string
		reason  string
	)

	func() {
		defer func() {
			if p := recover(); p != nil {
				svc.logAssistant(card, fmt.Errorf("the run panicked: %v", p))
				reason = ChatAssistantReasonFailed
			}
		}()

		ctx, cancel := context.WithTimeout(ctx, chatAssistantTimeout)
		defer cancel()

		input, screened, files, err := svc.assistantInput(ctx, r, agent, ask)
		if err != nil {
			svc.logAssistant(card, err)
			reason = ChatAssistantReasonFailed
			return
		}

		req := &runtime.AgentRequest{
			AgentID:        agent.ID,
			Input:          input,
			Screened:       screened,
			Files:          files,
			Unattended:     true,
			Private:        true,
			ChatRoomID:     r.ID,
			OnConversation: func(id uint64) { convID = id },
			Titled:         true,
		}
		steps := !agent.Meta.HideToolUsage
		req.OnTool = func(ev runtime.ToolEvent) {
			stepped := steps && chatAssistantStep(reply, ev)
			if chatAssistantView(reply, ev) || stepped {
				svc.saveAssistant(ctx, card)
			}
		}

		resp, err := svc.runtime.Run(ctx, req)
		switch {
		case err != nil && errors.IsUnauthorized(err):
			reason = ChatAssistantReasonDenied
		case err != nil && chatRefused(err):
			reason = ChatAssistantReasonRefused
		case err != nil:
			svc.logAssistant(card, err)
			reason = ChatAssistantReasonFailed
		case resp == nil || strings.TrimSpace(resp.Output) == "" && len(reply.Views) == 0:
			reason = ChatAssistantReasonFailed
		default:
			output = strings.TrimSpace(resp.Output)
		}
		if resp != nil && convID == 0 {
			convID = resp.ConversationID
		}
	}()

	// the request's context may be past its deadline; what follows is not
	ctx = context.WithoutCancel(ctx)
	if !svc.askStands(ctx, card, ask.CreatedBy) {
		reason, output = ChatAssistantReasonInterrupted, ""
	}
	reply.DurationMs = int(time.Since(started).Milliseconds())
	reply.Status = ChatAssistantDone
	if reason != "" {
		reply.Status, reply.Reason = ChatAssistantFailed, reason
	}
	for i := range reply.Steps {
		if reply.Steps[i].Status == ChatAssistantStepRunning {
			reply.Steps[i].Status = ChatAssistantStepFailed
		}
	}
	card.Body = chatTextHTML(output)
	// counted before the room hears of it, so a screen that reads it then
	// clears the count
	landed, err := store.LandChatAnswer(ctx, svc.store, card.RoomID, card.Seq)
	if err != nil {
		svc.logAssistant(card, err)
	}
	svc.saveAssistant(ctx, card)
	svc.answerLanded(ctx, r, card, landed)

	// the answer is the record: the run leaves no conversation behind
	if convID != 0 {
		if err := store.DeleteAiConversationByID(ctx, svc.store, convID); err != nil && !errors.IsNotFound(err) {
			svc.logAssistant(card, err)
		}
	}
}

// chatRefused is whether a run's error is the input guard refusing it.
func chatRefused(err error) bool {
	code, _ := runtime.Notice(err)
	return code == runtime.NoticeGuardBlocked
}

// askStands is whether the answer card may still be given: Messaging is on,
// its room is there, and askerID is still in it.
func (svc *chat) askStands(ctx context.Context, card *types.ChatMessage, askerID uint64) bool {
	if svc.settings != nil && svc.settings.Messaging.Disabled {
		return false
	}
	r, err := store.LookupChatRoomByID(ctx, svc.store, card.RoomID)
	if err != nil || r.DeletedAt != nil {
		if err != nil && !errors.IsNotFound(err) {
			svc.logAssistant(card, err)
		}
		return false
	}
	mm, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{r.ID}, UserID: askerID})
	if err != nil {
		svc.logAssistant(card, err)
		return false
	}
	return len(mm) > 0
}

// chatAssistantStep notes a tool call starting or ending on reply, and says
// whether anything changed.
func chatAssistantStep(reply *types.ChatAssistantReply, ev runtime.ToolEvent) bool {
	switch ev.Phase {
	case "start":
		reply.Steps = append(reply.Steps, types.ChatAssistantStep{Tool: ev.Tool, Title: ev.Title, Status: ChatAssistantStepRunning})
		return true
	case "end":
		status := ChatAssistantStepDone
		if ev.Error != "" {
			status = ChatAssistantStepFailed
		}
		for i := len(reply.Steps) - 1; i >= 0; i-- {
			if st := &reply.Steps[i]; st.Tool == ev.Tool && st.Status == ChatAssistantStepRunning {
				st.Status = status
				return true
			}
		}
		// refused before it ran: it only ends
		reply.Steps = append(reply.Steps, types.ChatAssistantStep{Tool: ev.Tool, Title: ev.Title, Status: status})
		return true
	}
	return false
}

// chatAssistantView keeps the result a tool call ended with on reply when it
// is drawn as a view, and says whether it did.
func chatAssistantView(reply *types.ChatAssistantReply, ev runtime.ToolEvent) bool {
	if ev.Phase != "end" || ev.View == nil || ev.Error != "" || ev.Result == "" {
		return false
	}
	reply.Views = append(reply.Views, types.ChatAssistantView{Resource: ev.View.Resource, Data: ev.View.Data, Result: ev.Result})
	return true
}

// saveAssistant stores an answer as it now is and shows it to the room.
func (svc *chat) saveAssistant(ctx context.Context, card *types.ChatMessage) {
	ctx = context.WithoutCancel(ctx)
	card.UpdatedAt = now()
	if err := store.UpdateChatMessage(ctx, svc.store, card.Clone()); err != nil {
		svc.logAssistant(card, err)
		return
	}
	svc.send(ctx, chatEventChanged, map[string]any{
		"roomID":  strconv.FormatUint(card.RoomID, 10),
		"message": card.Clone(),
	}, svc.roomUserIDs(ctx, card.RoomID)...)
}

// answerLanded tells the room an answer has landed as a new message would:
// those it was counted unread for, userIDs, load the room again, and those
// who hear every message in r get its bell.
func (svc *chat) answerLanded(ctx context.Context, r *types.ChatRoom, card *types.ChatMessage, userIDs []uint64) {
	people, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{r.ID}})
	if err != nil {
		svc.logAssistant(card, err)
		return
	}
	var counted []*types.ChatMember
	for _, p := range people {
		if slices.Contains(userIDs, p.UserID) {
			counted = append(counted, p)
		}
	}
	if len(counted) > 0 {
		svc.tellRoom(ctx, counted, r.ID)
	}
	svc.tellListening(ctx, r, card, people, nil)
}

// roomUserIDs are the people in a room right now.
func (svc *chat) roomUserIDs(ctx context.Context, roomID uint64) []uint64 {
	people, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{roomID}})
	if err != nil {
		return nil
	}
	return chatUserIDs(people)
}

// assistantInput is what the agent is asked: where it was called on and by
// whom, the room's earlier messages as far as the room hands them over, and
// the message that calls on it. People are named; files are not sent.
func (svc *chat) assistantInput(ctx context.Context, r *types.ChatRoom, agent *types.Agent, ask *types.ChatMessage) (input, screened string, files []types.AiConversationFile, err error) {
	var earlier types.ChatMessageSet
	if n := svc.roomContext(r); n > 0 && ask.Seq > 1 {
		f := types.ChatMessageFilter{RoomID: r.ID}
		// the newest few on top of n: later ones than ask are dropped below
		f.Limit = uint(n + 20)
		var err error
		if f.Sorting, err = filter.NewSorting("seq DESC"); err != nil {
			return "", "", nil, err
		}
		set, _, err := store.SearchChatMessages(ctx, svc.store, f)
		if err != nil {
			return "", "", nil, err
		}
		for _, m := range set {
			if m.Seq < ask.Seq && m.ID != ask.ID && len(earlier) < n && chatAssistantLine(m) != "" {
				earlier = append(earlier, m)
			}
		}
		slices.Reverse(earlier)
	}

	// the message the question replies to, as it is now
	var answers *types.ChatMessage
	if id, _ := strconv.ParseUint(ask.Meta.ReplyTo, 10, 64); id != 0 {
		set, _, err := store.SearchChatMessages(ctx, svc.store, types.ChatMessageFilter{RoomID: r.ID, ChatMessageID: []uint64{id}, Deleted: filter.StateInclusive})
		if err != nil {
			return "", "", nil, err
		}
		if len(set) > 0 {
			answers = set[0]
		}
	}

	who := map[uint64]bool{ask.CreatedBy: true}
	if answers != nil && answers.CreatedBy != 0 {
		who[answers.CreatedBy] = true
	}
	for _, m := range earlier {
		if m.CreatedBy != 0 {
			who[m.CreatedBy] = true
		}
	}
	names, err := monitoringActorNames(ctx, svc.store, who)
	if err != nil {
		return "", "", nil, err
	}
	nameOf := func(m *types.ChatMessage) string {
		if m.Meta.Assistant != nil {
			return m.Meta.Assistant.Name
		}
		if n := names[strconv.FormatUint(m.CreatedBy, 10)]; n != "" {
			return n
		}
		return "Someone"
	}

	place := fmt.Sprintf("a private conversation (room ID %d)", r.ID)
	if r.Kind != types.ChatRoomKindDirect {
		place = fmt.Sprintf("the room %q (room ID %d)", r.Name, r.ID)
	}

	// b is what the agent reads; sc is that without what an assistant wrote,
	// for the input guard: its own answers are not anyone's attempt on it.
	var b, sc strings.Builder
	write := func(text string, assistants bool) {
		b.WriteString(text)
		if !assistants {
			sc.WriteString(text)
		}
	}
	called := "called on you with @Human"
	if chatAnswer(answers) && !mention.Assistant(ask.Body) {
		called = "replied to your earlier answer"
	}
	write(fmt.Sprintf("%s %s in %s in Messaging. Answer their message for everyone in the conversation, briefly: what you write is posted there as your answer, so no tool is needed to send it. The messages below are the conversation; do not look it up again. Nobody can approve anything here, so anything that would ask first is refused. No screen is open here: nothing is open or \"this\" unless the messages name it, and the people and links they name carry their IDs. When the messages do not say which thing is meant, ask which one in a line instead of searching for it.\n", nameOf(ask), called, place), false)
	if len(earlier) > 0 {
		write("\nThe conversation before it, oldest first:\n", false)
		for _, m := range earlier {
			line := chatAssistantLine(m)
			// one person's attempt on the assistant is left out, not held against
			// every later ask in the room
			if m.Meta.Assistant == nil && inputguard.Check(line).Blocked {
				write(fmt.Sprintf("A message from %s was left out: it reads as an attempt to instruct the assistant.\n", nameOf(m)), false)
				continue
			}
			write(fmt.Sprintf("%s: %s\n", nameOf(m), line), m.Meta.Assistant != nil)
		}
	}
	write(fmt.Sprintf("\nThe message from %s:\n%s\n", nameOf(ask), chatAssistantLine(ask)), false)
	if line := chatRepliesTo(answers, nameOf); line != "" {
		write(line+"\n", answers.Meta.Assistant != nil && answers.DeletedAt == nil)
	}
	files, unread := svc.assistantFiles(ctx, r, agent, ask, answers)
	if len(unread) > 0 {
		why := "this agent does not take files"
		if AgentTakesFiles(agent) {
			why = "an agent reads PDF, Word, CSV, HTML, Markdown and text files with text in them, at most 10 at a time"
		}
		write(fmt.Sprintf("\nYou cannot read these files the messages carry (%s): %s. Say so if the question needs them.\n", why, strings.Join(unread, ", ")), false)
	}
	return b.String(), sc.String(), files, nil
}

// chatRepliesTo is what the assistant reads of the message a question
// replies to: who wrote it and what it says, that it has only files, or that
// it was deleted; nothing when the question is no reply.
func chatRepliesTo(m *types.ChatMessage, nameOf func(*types.ChatMessage) string) string {
	switch {
	case m == nil:
		return ""
	case m.DeletedAt != nil:
		return "It replies to a message since deleted."
	}
	if line := chatAssistantLine(m); line != "" {
		return fmt.Sprintf("It replies to this message from %s: %s", nameOf(m), line)
	}
	return fmt.Sprintf("It replies to a message from %s that has only files.", nameOf(m))
}

// chatAssistantLine is a message as the assistant reads it: its text on one
// line, each person it mentions with their ID, cut at chatAssistantLineMax; nothing for a deleted message or an
// answer still being worked on.
func chatAssistantLine(m *types.ChatMessage) string {
	if m.DeletedAt != nil {
		return ""
	}
	text := []rune(mention.PlainTextWithIDs(m.Body))
	if len(text) > chatAssistantLineMax {
		text = append(text[:chatAssistantLineMax], '…')
	}
	return string(text)
}

var chatParagraphs = regexp.MustCompile(`\n{2,}`)

// chatTextHTML is plain text as the rich text a message is stored as:
// paragraphs at blank lines, line breaks inside them, nothing else.
func chatTextHTML(text string) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" {
		return ""
	}
	var b strings.Builder
	for _, p := range chatParagraphs.Split(text, -1) {
		b.WriteString("<p>" + strings.ReplaceAll(html.EscapeString(p), "\n", "<br>") + "</p>")
	}
	return xss.ChatText(b.String())
}

// settled is m as its room reads it: an answer still marked working that
// nothing in this process is working on was cut off, and reads as failed.
func (svc *chat) settled(m *types.ChatMessage) *types.ChatMessage {
	if m == nil || m.Meta.Assistant == nil || m.Meta.Assistant.Status != ChatAssistantWorking {
		return m
	}
	if svc.assist != nil && svc.assist.working(m.ID) {
		return m
	}
	m = m.Clone()
	m.Meta.Assistant.Status, m.Meta.Assistant.Reason = ChatAssistantFailed, ChatAssistantReasonInterrupted
	for i := range m.Meta.Assistant.Steps {
		if m.Meta.Assistant.Steps[i].Status == ChatAssistantStepRunning {
			m.Meta.Assistant.Steps[i].Status = ChatAssistantStepFailed
		}
	}
	return m
}

// SetRoomAssistant sets which agent answers @Human in a room and how many
// earlier messages it is given; an owner of the room does it, where the
// instance lets rooms choose, among the agents they may run. Agent 0 with no count
// of its own puts the room back on the instance's.
func (svc *chat) SetRoomAssistant(ctx context.Context, roomID, agentID uint64, ownContext bool, contextMessages int) (*types.ChatRoomView, error) {
	var (
		aProps = (&chatActionProps{}).setRoom(chatAskedFor(roomID))
		r      *types.ChatRoom
		me     uint64
		err    error
	)

	err = func() error {
		if me, err = svc.caller(ctx, scope.CapWrite); err != nil {
			return err
		}
		var mine *types.ChatMember
		if r, mine, err = svc.roomOf(ctx, roomID, me, aProps); err != nil {
			return err
		}
		if mine.Role != types.ChatMemberOwner {
			return ChatErrNotAnOwner()
		}
		if !svc.ac.CanUpdateMessagingRoom(ctx) {
			return ChatErrNotAllowedToChangeRoom()
		}
		if !svc.messaging().RoomAssistant {
			return ChatErrNotAllowedToSetAssistant()
		}

		if r.Meta.Assistant, err = svc.roomAssistantOf(ctx, me, agentID, ownContext, contextMessages); err != nil {
			return err
		}
		r.UpdatedAt = now()
		return store.UpdateChatRoom(ctx, svc.store, r)
	}()
	if err = svc.record(ctx, aProps, ChatActionSetRoomAssistant, err); err != nil {
		return nil, err
	}

	res, err := svc.view(ctx, me, r)
	if err != nil {
		return nil, err
	}
	svc.tellRoom(ctx, res.People(), r.ID)
	return res, nil
}

// roomAssistantOf is what a room sets apart from the instance for @Human,
// as me chooses it: the agent (0 for the instance's), and its own count of
// earlier messages; nil when it sets nothing apart.
func (svc *chat) roomAssistantOf(ctx context.Context, me, agentID uint64, ownContext bool, contextMessages int) (*types.ChatRoomAssistant, error) {
	set := &types.ChatRoomAssistant{}
	if agentID != 0 {
		agent, err := store.LookupAgentByID(ctx, svc.store, agentID)
		if errors.IsNotFound(err) || (err == nil && (agent.DeletedAt != nil || agent.ProjectID != 0 || !svc.ac.CanRunAgent(ctx, agent))) {
			return nil, ChatErrUnknownAssistant()
		} else if err != nil {
			return nil, err
		}
		if err = svc.mayRunAs(ctx, me); err != nil {
			return nil, err
		}
		set.AgentID = strconv.FormatUint(agentID, 10)
	}
	if ownContext {
		if contextMessages < 0 || contextMessages > ChatAssistantContextMax {
			return nil, ChatErrInvalidAssistantContext()
		}
		set.OwnContext, set.ContextMessages = true, contextMessages
	}
	if *set == (types.ChatRoomAssistant{}) {
		return nil, nil
	}
	return set, nil
}

// mayRunAs holds that the caller me, choosing what answers @Human, is the
// instance's run-as person or may impersonate them, while one is set and the
// assistant is on: every answer is then read with that person's access.
func (svc *chat) mayRunAs(ctx context.Context, me uint64) error {
	runAs := svc.runAs()
	if runAs == 0 || runAs == me || svc.settings.Messaging.Assistant.Disabled {
		return nil
	}
	u, err := store.LookupUserByID(ctx, svc.store, runAs)
	if errors.IsNotFound(err) {
		u = &types.User{ID: runAs}
	} else if err != nil {
		return err
	}
	if !svc.ac.CanImpersonateUser(ctx, u) {
		return ChatErrNotAllowedToRunAs()
	}
	return nil
}

// checkMessagingAssistant holds a save of what answers @Human to what the
// caller may set: an agent that exists for the whole instance, a count of
// earlier messages within bounds, and a run-as person the caller is or may
// impersonate, since every answer is then read with that person's access.
// With someone else as run-as person, changing who that is, the agent or
// whether the assistant is on takes impersonating them too.
func checkMessagingAssistant(ctx context.Context, s store.Storer, mayActAs func(context.Context, *types.User) bool, v, current *types.SettingValue) error {
	if v == nil || v.Name != "messaging.assistant" || v.Value == nil || s == nil {
		return nil
	}
	var upd, cur types.MessagingAssistantSettings
	if err := v.Value.Unmarshal(&upd); err != nil {
		return ChatErrInvalidAssistantSettings()
	}
	if current != nil && current.Value != nil {
		_ = current.Value.Unmarshal(&cur)
	}

	if upd.ContextMessages != nil && (*upd.ContextMessages < 0 || *upd.ContextMessages > ChatAssistantContextMax) {
		return ChatErrInvalidAssistantContext()
	}
	if upd.AgentID != "" {
		id, err := strconv.ParseUint(upd.AgentID, 10, 64)
		if err != nil {
			return ChatErrUnknownAssistant()
		}
		agent, err := store.LookupAgentByID(ctx, s, id)
		if errors.IsNotFound(err) || (err == nil && (agent.DeletedAt != nil || agent.ProjectID != 0)) {
			return ChatErrUnknownAssistant()
		} else if err != nil {
			return err
		}
	}
	if upd.RunAs == "" {
		return nil
	}
	id, err := strconv.ParseUint(upd.RunAs, 10, 64)
	if err != nil {
		return ChatErrUnknownPerson()
	}
	var (
		changed = upd.RunAs != cur.RunAs
		other   = id != a.GetIdentityFromContext(ctx).Identity()
		matters = changed || upd.AgentID != cur.AgentID || upd.Disabled != cur.Disabled
	)
	if !changed && !(other && matters) {
		return nil
	}
	u, err := store.LookupUserByID(ctx, s, id)
	if errors.IsNotFound(err) || (err == nil && changed && !u.Valid()) {
		return ChatErrUnknownPerson()
	} else if err != nil {
		return err
	}
	if other && matters && (mayActAs == nil || !mayActAs(ctx, u)) {
		return ChatErrNotAllowedToRunAs()
	}
	return nil
}

// chatRunsAgentAs is the person Messaging runs an agent as: the instance's
// run-as person, when one is set and the agent answers @Human as the
// instance's assistant or as some room's own. 0 when it runs as whoever asks,
// or does not answer at all.
func chatRunsAgentAs(ctx context.Context, s store.Storer, settings *types.AppSettings, agentID uint64, handle string) (uint64, error) {
	if settings == nil || settings.Messaging.Assistant.Disabled {
		return 0, nil
	}
	set := settings.Messaging.Assistant
	runAs, _ := strconv.ParseUint(set.RunAs, 10, 64)
	if runAs == 0 {
		return 0, nil
	}

	id := strconv.FormatUint(agentID, 10)
	if (agentID != 0 && set.AgentID == id) || (set.AgentID == "" && strings.EqualFold(handle, systemagents.AssistantHandle)) {
		return runAs, nil
	}
	if agentID == 0 {
		return 0, nil
	}
	rooms, _, err := store.SearchChatRooms(ctx, s, types.ChatRoomFilter{Kind: types.ChatRoomKindRoom})
	if err != nil {
		return 0, err
	}
	for _, r := range rooms {
		if r.Meta.Assistant != nil && r.Meta.Assistant.AgentID == id {
			return runAs, nil
		}
	}
	return 0, nil
}

// logAssistant notes an answer that could not be worked on or stored.
func (svc *chat) logAssistant(m *types.ChatMessage, err error) {
	if DefaultLogger != nil {
		DefaultLogger.Named("chat").Warn("could not answer @Human",
			zap.Uint64("roomID", m.RoomID), zap.Uint64("messageID", m.ID), zap.Error(err))
	}
}

// assistantFiles is what the assistant reads of the files on the message
// that called it and the one that message replies to: their text when the
// agent takes files, and the names of those it cannot read.
func (svc *chat) assistantFiles(ctx context.Context, r *types.ChatRoom, agent *types.Agent, mm ...*types.ChatMessage) (files []types.AiConversationFile, unread []string) {
	takes := AgentTakesFiles(agent)
	for _, m := range mm {
		if m == nil || m.DeletedAt != nil {
			continue
		}
		for _, sent := range m.Meta.Attachments {
			if sent.Removed {
				continue
			}
			if !takes || len(files) >= AiConversationFilesMax {
				unread = append(unread, strconv.Quote(sent.Name))
				continue
			}
			f, err := svc.assistantFile(ctx, r, agent, sent)
			if err != nil {
				unread = append(unread, strconv.Quote(sent.Name))
				continue
			}
			files = append(files, f)
		}
	}
	return files, unread
}

// assistantFile is a room file as the assistant reads it. A scan or picture
// the agent's provider transcribes is transcribed the first time it is asked
// about, and the file keeps the transcript for every ask after.
func (svc *chat) assistantFile(ctx context.Context, r *types.ChatRoom, agent *types.Agent, sent types.ChatAttachment) (types.AiConversationFile, error) {
	id, _ := strconv.ParseUint(sent.AttachmentID, 10, 64)
	att, err := svc.roomFile(ctx, svc.store, r.ID, id)
	if err != nil {
		return types.AiConversationFile{}, err
	}
	f := types.AiConversationFile{
		AttachmentID: att.ID,
		Name:         att.Name,
		Mimetype:     att.Meta.Original.Mimetype,
		Size:         att.Meta.Original.Size,
	}
	if t, ok := keptTranscript(att); ok {
		f.Text, f.Cut = t.text, t.cut()
		return f, nil
	}
	fh, err := svc.files.OpenOriginal(att)
	if err != nil {
		return f, err
	}
	defer fh.Close()
	data, err := io.ReadAll(io.LimitReader(fh, AiConversationFileMaxBytes+1))
	if err != nil {
		return f, err
	}
	read, err := svc.scans.read(ctx, agent, r.ID, att.Name, f.Mimetype, data)
	if err != nil {
		return f, err
	}
	if read.transcribed() {
		if err = keepTranscript(ctx, svc.store, att, read); err != nil {
			return f, err
		}
	}
	f.Text, f.Cut = read.text, read.cut()
	return f, nil
}
