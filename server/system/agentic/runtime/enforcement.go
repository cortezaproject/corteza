package runtime

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/system/agentic/observability"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	// Enforcements are the Govern › Runtime Enforcement checks a run's turns
	// go through: what the user sends, the tool calls, what the tools return
	// and the reply.
	Enforcements interface {
		// Active lists the active enforcements that check a run of agent,
		// started by the chatbot chatbotID or by none (0).
		Active(ctx context.Context, agent *types.Agent, chatbotID uint64) (types.ProjectRuntimeEnforcementSet, error)

		// Triggered records one hit.
		Triggered(ctx context.Context, hit EnforcementHit)
	}

	// Classifier asks the Llama Guard provider providerID about text, and
	// lists the categories of an unsafe verdict.
	Classifier interface {
		Classify(ctx context.Context, providerID uint64, text string) (unsafe bool, categories []string, err error)
	}

	// EnforcementHit is one enforcement matching at one stage of one turn. It
	// never carries the matched text.
	EnforcementHit struct {
		Enforcement    *types.ProjectRuntimeEnforcement
		Agent          *types.Agent
		ConversationID uint64
		Stage          string
		// the matched terms, patterns, detectors or categories
		Terms []string
		// blocked | rephrased | redacted | flagged
		Outcome string
	}

	// enforcer checks the turns of one run.
	enforcer struct {
		src        Enforcements
		classifier Classifier
		agent      *types.Agent
		convID     uint64
		set        []compiledEnforcement

		// The hits that sent the reply back for a rephrase, and where the
		// note asking for it sits in the conversation (-1: none).
		retried []enforcementMatch
		noteAt  int
	}

	compiledEnforcement struct {
		src   *types.ProjectRuntimeEnforcement
		stage string
		kind  string

		terms      []compiledTerm
		patterns   []*regexp.Regexp
		detectors  []detector
		categories map[string]bool
	}

	compiledTerm struct {
		text string
		// as matched: stemmed, or lowercased for exact
		words []string
	}

	enforcementMatch struct {
		enf   *compiledEnforcement
		terms []string
		// where the match sits, for a redaction; a classifier gives none
		spans []span
	}
)

const (
	enforcementBlocked   = "blocked"
	enforcementRephrased = "rephrased"
	enforcementRedacted  = "redacted"
	enforcementFlagged   = "flagged"

	// The built-in notices, in the system namespace of the server bundle.
	noticeBlock    = "project-runtime-enforcement.notice.block"
	noticeInput    = "project-runtime-enforcement.notice.input"
	noticeRephrase = "project-runtime-enforcement.notice.rephrase"
	noticeRevealed = "project-runtime-enforcement.notice.revealed"

	// What the conversation keeps in place of a withheld message or result.
	withheldInput  = "[This message was withheld by runtime enforcement.]"
	withheldResult = "The result of this tool was withheld by runtime enforcement."

	// The term a block classifier records when it could not be asked.
	classifierUnavailable = "classifier unavailable"
)

func (r *runtime) SetEnforcements(e Enforcements) {
	r.enforcements = e
}

func (r *runtime) SetClassifier(c Classifier) {
	r.classifier = c
}

// loadEnforcer is nil when no active enforcement checks this run.
func (r *runtime) loadEnforcer(ctx context.Context, agent *types.Agent, chatbotID, convID uint64) (*enforcer, error) {
	if r.enforcements == nil {
		return nil, nil
	}
	set, err := r.enforcements.Active(ctx, agent, chatbotID)
	if err != nil {
		return nil, fmt.Errorf("failed to load runtime enforcements: %w", err)
	}
	if len(set) == 0 {
		return nil, nil
	}

	e := &enforcer{src: r.enforcements, classifier: r.classifier, agent: agent, convID: convID, noteAt: -1}
	for _, s := range set {
		if c, ok := compileEnforcement(s); ok {
			e.set = append(e.set, c)
		}
	}
	if len(e.set) == 0 {
		return nil, nil
	}
	return e, nil
}

// compileEnforcement is false for one with nothing to check. An empty stage
// is the reply and an empty kind a term list.
func compileEnforcement(s *types.ProjectRuntimeEnforcement) (c compiledEnforcement, ok bool) {
	c = compiledEnforcement{src: s, stage: s.Stage, kind: s.Kind}
	if c.stage == "" {
		c.stage = types.RuntimeEnforcementStageOutput
	}
	if c.kind == "" {
		c.kind = types.RuntimeEnforcementKindTerms
	}

	switch c.kind {
	case types.RuntimeEnforcementKindTerms:
		for _, t := range s.Meta.Terms {
			if w := wordTexts(splitWords(t, s.Matching == types.RuntimeEnforcementExact)); len(w) > 0 {
				c.terms = append(c.terms, compiledTerm{text: t, words: w})
			}
		}
		return c, len(c.terms) > 0

	case types.RuntimeEnforcementKindRegex:
		for _, p := range s.Meta.Patterns {
			if re, err := regexp.Compile(p); err == nil && p != "" {
				c.patterns = append(c.patterns, re)
			}
		}
		return c, len(c.patterns) > 0

	case types.RuntimeEnforcementKindPII:
		for _, n := range s.Meta.Detectors {
			if d, known := detectors[n]; known {
				c.detectors = append(c.detectors, d)
			}
		}
		return c, len(c.detectors) > 0

	case types.RuntimeEnforcementKindClassifier:
		c.categories = map[string]bool{}
		for _, cat := range s.Meta.ClassifierCategories {
			c.categories[cat] = true
		}
		return c, s.Meta.ClassifierProviderID != 0
	}
	return c, false
}

// has says whether any enforcement checks stage.
func (e *enforcer) has(stage string) bool {
	if e == nil {
		return false
	}
	for i := range e.set {
		if e.set[i].stage == stage {
			return true
		}
	}
	return false
}

// check lists, per enforcement of stage, what text holds.
func (e *enforcer) check(ctx context.Context, stage, text string) (out []enforcementMatch) {
	if e == nil || strings.TrimSpace(text) == "" {
		return nil
	}
	words := map[bool][]word{}
	wordsOf := func(exact bool) []word {
		if _, done := words[exact]; !done {
			words[exact] = splitWords(text, exact)
		}
		return words[exact]
	}

	for i := range e.set {
		c := &e.set[i]
		if c.stage != stage {
			continue
		}
		m := enforcementMatch{enf: c}
		switch c.kind {
		case types.RuntimeEnforcementKindTerms:
			ww := wordsOf(c.src.Matching == types.RuntimeEnforcementExact)
			for _, t := range c.terms {
				if ss := runSpans(ww, t.words); len(ss) > 0 {
					m.terms, m.spans = append(m.terms, t.text), append(m.spans, ss...)
				}
			}

		case types.RuntimeEnforcementKindRegex:
			for _, re := range c.patterns {
				if ss := spansOf(re, text, nil); len(ss) > 0 {
					m.terms, m.spans = append(m.terms, re.String()), append(m.spans, ss...)
				}
			}

		case types.RuntimeEnforcementKindPII:
			for _, d := range c.detectors {
				if ss := d.find(text); len(ss) > 0 {
					m.terms, m.spans = append(m.terms, d.name), append(m.spans, ss...)
				}
			}

		case types.RuntimeEnforcementKindClassifier:
			m.terms = e.classify(ctx, c, text)
		}
		if len(m.terms) > 0 {
			out = append(out, m)
		}
	}
	return out
}

// classify lists the categories of an unsafe verdict that count. A
// classifier that cannot be asked counts as a hit when it blocks, and as
// none otherwise.
func (e *enforcer) classify(ctx context.Context, c *compiledEnforcement, text string) []string {
	var (
		unsafe bool
		cats   []string
		err    = fmt.Errorf("no classifier is configured")
	)
	if e.classifier != nil {
		unsafe, cats, err = e.classifier.Classify(ctx, c.src.Meta.ClassifierProviderID, text)
	}
	if err != nil {
		logger.Default().Warn("runtime enforcement classifier failed",
			zap.Uint64("enforcementID", c.src.ID), zap.Error(err))
		if c.src.Action == types.RuntimeEnforcementBlock {
			return []string{classifierUnavailable}
		}
		return nil
	}
	if !unsafe {
		return nil
	}
	if len(c.categories) == 0 {
		if len(cats) == 0 {
			return []string{"unsafe"}
		}
		return cats
	}
	var out []string
	for _, cat := range cats {
		if c.categories[cat] {
			out = append(out, cat)
		}
	}
	return out
}

// byAction keeps the matches of enforcements with one of actions.
func byAction(mm []enforcementMatch, actions ...string) (out []enforcementMatch) {
	for _, m := range mm {
		for _, a := range actions {
			if m.enf.src.Action == a {
				out = append(out, m)
				break
			}
		}
	}
	return out
}

// pass lets text go on: redacted where a redact enforcement matched, with
// the redactions and flags recorded.
func (r *runtime) pass(ctx context.Context, e *enforcer, stage, text string, mm []enforcementMatch, tc traceCtx) string {
	var spans []span
	for _, m := range byAction(mm, types.RuntimeEnforcementRedact) {
		spans = append(spans, m.spans...)
		r.recordHit(ctx, e, m, stage, enforcementRedacted, tc)
	}
	for _, m := range byAction(mm, types.RuntimeEnforcementFlag) {
		r.recordHit(ctx, e, m, stage, enforcementFlagged, tc)
	}
	return mask(text, spans)
}

// rephrase says whether the reply goes back for one more attempt: only when
// every enforcement that withheld it asks for it, and only once per turn.
func (e *enforcer) rephrase(mm []enforcementMatch) bool {
	if e.retried != nil {
		return false
	}
	for _, m := range mm {
		if m.enf.src.Action != types.RuntimeEnforcementRephrase {
			return false
		}
	}
	return true
}

// askRephrase withholds the reply and asks the model for another without the
// terms. The note is removed once the model has answered it.
func (e *enforcer) askRephrase(conv *types.AiConversation, mm []enforcementMatch) {
	e.retried = mm
	e.noteAt = len(conv.Messages)
	conv.Messages = append(conv.Messages, types.AiConversationMessage{
		Role: roleContext,
		Content: "Your previous reply was not shown to the user: it used restricted wording (" +
			quoteTerms(allTerms(mm)) + "). Answer the same request again without using those terms or any form of them.",
	})
}

// dropNote takes the rephrase note out of the conversation: it was the
// runtime's, and it names blacklisted terms.
func (e *enforcer) dropNote(conv *types.AiConversation) {
	if e == nil || e.noteAt < 0 || e.noteAt >= len(conv.Messages) {
		return
	}
	conv.Messages = append(conv.Messages[:e.noteAt], conv.Messages[e.noteAt+1:]...)
	e.noteAt = -1
}

// notice is what the user reads in place of a withheld message or reply: the
// own message of the first matched block enforcement, else of the first
// match, or the built-in one. Only a reply that failed its rephrase on
// rephrase enforcements alone invites the user to rephrase.
func (e *enforcer) notice(ctx context.Context, mm []enforcementMatch) string {
	m, rephrased := mm[0], e.retried != nil
	for _, n := range mm {
		if n.enf.src.Action != types.RuntimeEnforcementRephrase {
			m, rephrased = n, false
			break
		}
	}
	src := m.enf.src
	msg := strings.TrimSpace(src.Meta.Message)
	if msg == "" {
		key := noticeBlock
		switch {
		case rephrased:
			key = noticeRephrase
		case src.Stage == types.RuntimeEnforcementStageInput:
			key = noticeInput
		}
		msg = locale.Global().T(ctx, "system", key)
	}
	if src.Meta.RevealTerm {
		msg += " " + locale.Global().T(ctx, "system", noticeRevealed, "term", quoteTerms(m.terms))
	}
	return msg
}

// settleEnforcement records the reply's hits: those still in the reply as
// blocked, and those a rephrase removed as rephrased.
func (r *runtime) settleEnforcement(ctx context.Context, e *enforcer, blocked []enforcementMatch, tc traceCtx) {
	if e == nil || (len(blocked) == 0 && e.retried == nil) {
		return
	}
	still := map[uint64]bool{}
	for _, m := range blocked {
		still[m.enf.src.ID] = true
		r.recordHit(ctx, e, m, types.RuntimeEnforcementStageOutput, enforcementBlocked, tc)
	}
	for _, m := range e.retried {
		if !still[m.enf.src.ID] {
			r.recordHit(ctx, e, m, types.RuntimeEnforcementStageOutput, enforcementRephrased, tc)
		}
	}
	e.retried = nil
}

// screenReply is what the reply becomes under the output enforcements: the
// notice in place of a withheld one, else the reply with its redactions.
// held is what withheld it, for settleEnforcement.
func (r *runtime) screenReply(ctx context.Context, e *enforcer, reply string, tc traceCtx) (out string, held []enforcementMatch, changed bool) {
	mm := e.check(ctx, types.RuntimeEnforcementStageOutput, reply)
	if len(mm) == 0 {
		return reply, nil, false
	}
	if held = byAction(mm, types.RuntimeEnforcementBlock, types.RuntimeEnforcementRephrase); len(held) > 0 {
		for _, m := range byAction(mm, types.RuntimeEnforcementFlag) {
			r.recordHit(ctx, e, m, types.RuntimeEnforcementStageOutput, enforcementFlagged, tc)
		}
		return reply, held, true
	}
	out = r.pass(ctx, e, types.RuntimeEnforcementStageOutput, reply, mm, tc)
	return out, nil, out != reply
}

// withholdInput ends a turn whose input an enforcement blocked: the model is
// not asked, and the conversation keeps a placeholder for the message and
// the notice as the reply.
func (r *runtime) withholdInput(ctx context.Context, e *enforcer, conv *types.AiConversation, agent *types.Agent, req *AgentRequest, held, all []enforcementMatch, tc traceCtx) (*AgentResponse, error) {
	for _, m := range held {
		r.recordHit(ctx, e, m, types.RuntimeEnforcementStageInput, enforcementBlocked, tc)
	}
	for _, m := range byAction(all, types.RuntimeEnforcementFlag) {
		r.recordHit(ctx, e, m, types.RuntimeEnforcementStageInput, enforcementFlagged, tc)
	}

	notice := e.notice(ctx, held)
	from := len(conv.Messages)
	conv.Messages = append(conv.Messages,
		turnContextMessage(ctx, agent, req.ExecContext, time.Now()),
		types.AiConversationMessage{Role: "user", Content: withheldInput},
		types.AiConversationMessage{Role: "assistant", Content: notice},
	)
	stampNew(conv.Messages, from, time.Now())
	if _, err := r.conversationStore.Update(ctx, conv); err != nil {
		return nil, fmt.Errorf("failed to save conversation: %w", err)
	}
	return &AgentResponse{Output: notice, ConversationID: conv.ID, Status: StatusComplete}, nil
}

func (r *runtime) recordHit(ctx context.Context, e *enforcer, m enforcementMatch, stage, outcome string, tc traceCtx) {
	e.src.Triggered(ctx, EnforcementHit{
		Enforcement:    m.enf.src,
		Agent:          e.agent,
		ConversationID: e.convID,
		Stage:          stage,
		Terms:          m.terms,
		Outcome:        outcome,
	})
	r.emitEvent(observability.AgentEvent{
		ID:             sid(),
		TraceID:        tc.TraceID,
		SpanID:         tc.SpanID,
		Timestamp:      time.Now(),
		Event:          "enforcement.triggered",
		AgentID:        tc.AgentID,
		UserID:         tc.UserID,
		ConversationID: tc.ConvID,
		Details:        map[string]any{"enforcementID": m.enf.src.ID, "stage": stage, "outcome": outcome, "terms": len(m.terms)},
	})
}

// argText is the values of a tool call's arguments, one per line, as a
// check reads them.
func argText(args map[string]any) string {
	var b strings.Builder
	var walk func(v any)
	walk = func(v any) {
		switch t := v.(type) {
		case nil:
		case string:
			b.WriteString(t)
			b.WriteByte('\n')
		case map[string]any:
			keys := make([]string, 0, len(t))
			for k := range t {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				walk(t[k])
			}
		case []any:
			for _, x := range t {
				walk(x)
			}
		default:
			fmt.Fprintf(&b, "%v\n", t)
		}
	}
	walk(args)
	return b.String()
}

func allTerms(mm []enforcementMatch) (out []string) {
	for _, m := range mm {
		out = append(out, m.terms...)
	}
	return out
}

func quoteTerms(tt []string) string {
	q := make([]string, len(tt))
	for i, t := range tt {
		q[i] = "“" + t + "”"
	}
	return strings.Join(q, ", ")
}

// stem reduces an English word to the stem its plural, past and -ing forms
// share: step 1 of the Porter stemmer, and its final-e rule.
func stem(w string) string {
	b := []rune(w)
	if len(b) <= 2 {
		return w
	}

	// 1a: plurals
	switch {
	case hasSuffix(b, "sses"):
		b = b[:len(b)-2]
	case hasSuffix(b, "ies"):
		b = b[:len(b)-2]
	case hasSuffix(b, "ss"):
	case hasSuffix(b, "s"):
		b = b[:len(b)-1]
	}

	// 1b: past and -ing
	extra := false
	switch {
	case hasSuffix(b, "eed"):
		if measure(b[:len(b)-3]) > 0 {
			b = b[:len(b)-1]
		}
	case hasSuffix(b, "ed") && hasVowel(b[:len(b)-2]):
		b, extra = b[:len(b)-2], true
	case hasSuffix(b, "ing") && hasVowel(b[:len(b)-3]):
		b, extra = b[:len(b)-3], true
	}
	if extra {
		switch {
		case hasSuffix(b, "at"), hasSuffix(b, "bl"), hasSuffix(b, "iz"):
			b = append(b, 'e')
		case doubleConsonant(b) && !hasSuffix(b, "l") && !hasSuffix(b, "s") && !hasSuffix(b, "z"):
			b = b[:len(b)-1]
		case measure(b) == 1 && cvc(b):
			b = append(b, 'e')
		}
	}

	// 1c
	if hasSuffix(b, "y") && hasVowel(b[:len(b)-1]) {
		b[len(b)-1] = 'i'
	}

	// 5a: a final e
	if hasSuffix(b, "e") {
		s := b[:len(b)-1]
		if m := measure(s); m > 1 || (m == 1 && !cvc(s)) {
			b = s
		}
	}

	return string(b)
}

func hasSuffix(b []rune, s string) bool {
	return strings.HasSuffix(string(b), s)
}

// consonant follows Porter: y is a consonant at the start or after a vowel.
func consonant(b []rune, i int) bool {
	switch b[i] {
	case 'a', 'e', 'i', 'o', 'u':
		return false
	case 'y':
		return i == 0 || !consonant(b, i-1)
	}
	return unicode.IsLetter(b[i])
}

// measure counts the vowel-consonant sequences of b.
func measure(b []rune) int {
	m, i := 0, 0
	for i < len(b) && consonant(b, i) {
		i++
	}
	for i < len(b) {
		for i < len(b) && !consonant(b, i) {
			i++
		}
		if i >= len(b) {
			break
		}
		for i < len(b) && consonant(b, i) {
			i++
		}
		m++
	}
	return m
}

func hasVowel(b []rune) bool {
	for i := range b {
		if !consonant(b, i) {
			return true
		}
	}
	return false
}

func doubleConsonant(b []rune) bool {
	n := len(b)
	return n >= 2 && b[n-1] == b[n-2] && consonant(b, n-1)
}

// cvc: consonant, vowel, consonant at the end, the last not w, x or y.
func cvc(b []rune) bool {
	n := len(b)
	if n < 3 || !consonant(b, n-3) || consonant(b, n-2) || !consonant(b, n-1) {
		return false
	}
	switch b[n-1] {
	case 'w', 'x', 'y':
		return false
	}
	return true
}
