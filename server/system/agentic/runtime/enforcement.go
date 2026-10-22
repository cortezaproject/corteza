package runtime

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/system/agentic/observability"
	"github.com/crusttech/human/server/system/types"
)

type (
	// Enforcements are the Govern › Runtime Enforcement blacklists a run's
	// replies are checked against before anyone sees them.
	Enforcements interface {
		// Active lists the active enforcements that check a run of agent,
		// started by the chatbot chatbotID or by none (0).
		Active(ctx context.Context, agent *types.Agent, chatbotID uint64) (types.ProjectRuntimeEnforcementSet, error)

		// Triggered records one hit.
		Triggered(ctx context.Context, hit EnforcementHit)
	}

	// EnforcementHit is one enforcement's terms found in one turn's reply.
	// It never carries the reply.
	EnforcementHit struct {
		Enforcement    *types.ProjectRuntimeEnforcement
		Agent          *types.Agent
		ConversationID uint64
		Terms          []string
		// blocked | rephrased
		Outcome string
	}

	// enforcer checks the replies of one run.
	enforcer struct {
		src    Enforcements
		agent  *types.Agent
		convID uint64
		set    []compiledEnforcement

		// The hits that sent the reply back for a rephrase, and where the
		// note asking for it sits in the conversation (-1: none).
		retried []enforcementMatch
		noteAt  int
	}

	compiledEnforcement struct {
		src   *types.ProjectRuntimeEnforcement
		terms []compiledTerm
	}

	compiledTerm struct {
		text string
		// as matched: stemmed, or lowercased for exact
		words []string
	}

	enforcementMatch struct {
		enf   *compiledEnforcement
		terms []string
	}
)

const (
	enforcementBlocked   = "blocked"
	enforcementRephrased = "rephrased"

	// The built-in notices, in the system namespace of the server bundle.
	noticeBlock    = "project-runtime-enforcement.notice.block"
	noticeRephrase = "project-runtime-enforcement.notice.rephrase"
	noticeRevealed = "project-runtime-enforcement.notice.revealed"
)

func (r *runtime) SetEnforcements(e Enforcements) {
	r.enforcements = e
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

	e := &enforcer{src: r.enforcements, agent: agent, convID: convID, noteAt: -1}
	for _, s := range set {
		c := compiledEnforcement{src: s}
		for _, t := range s.Meta.Terms {
			if w := matchWords(t, s.Matching == types.RuntimeEnforcementExact); len(w) > 0 {
				c.terms = append(c.terms, compiledTerm{text: t, words: w})
			}
		}
		if len(c.terms) > 0 {
			e.set = append(e.set, c)
		}
	}
	if len(e.set) == 0 {
		return nil, nil
	}
	return e, nil
}

// screen lists, per enforcement, the terms text holds.
func (e *enforcer) screen(text string) (out []enforcementMatch) {
	if e == nil || strings.TrimSpace(text) == "" {
		return nil
	}
	var stemmed, exact []string
	for i := range e.set {
		c := &e.set[i]
		var words []string
		if c.src.Matching == types.RuntimeEnforcementExact {
			if exact == nil {
				exact = matchWords(text, true)
			}
			words = exact
		} else {
			if stemmed == nil {
				stemmed = matchWords(text, false)
			}
			words = stemmed
		}

		var found []string
		for _, t := range c.terms {
			if containsRun(words, t.words) {
				found = append(found, t.text)
			}
		}
		if len(found) > 0 {
			out = append(out, enforcementMatch{enf: c, terms: found})
		}
	}
	return out
}

// rephrase says whether the reply goes back for one more attempt: only when
// every enforcement that matched asks for it, and only once per turn.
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

// notice is what the user reads in place of a withheld reply: the own
// message of the first matched block enforcement, else of the first match, or
// the built-in one. Only a reply that failed its rephrase on rephrase
// enforcements alone invites the user to rephrase.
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
		if rephrased {
			key = noticeRephrase
		}
		msg = locale.Global().T(ctx, "system", key)
	}
	if src.Meta.RevealTerm {
		msg += " " + locale.Global().T(ctx, "system", noticeRevealed, "term", quoteTerms(m.terms))
	}
	return msg
}

// settleEnforcement records the turn's hits: those still in the reply as blocked, and
// those a rephrase removed as rephrased.
func (r *runtime) settleEnforcement(ctx context.Context, e *enforcer, blocked []enforcementMatch, tc traceCtx) {
	if e == nil || (len(blocked) == 0 && e.retried == nil) {
		return
	}
	still := map[uint64]bool{}
	for _, m := range blocked {
		still[m.enf.src.ID] = true
		r.recordHit(ctx, e, m, enforcementBlocked, tc)
	}
	for _, m := range e.retried {
		if !still[m.enf.src.ID] {
			r.recordHit(ctx, e, m, enforcementRephrased, tc)
		}
	}
	e.retried = nil
}

func (r *runtime) recordHit(ctx context.Context, e *enforcer, m enforcementMatch, outcome string, tc traceCtx) {
	e.src.Triggered(ctx, EnforcementHit{
		Enforcement:    m.enf.src,
		Agent:          e.agent,
		ConversationID: e.convID,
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
		Details:        map[string]any{"enforcementID": m.enf.src.ID, "outcome": outcome, "terms": len(m.terms)},
	})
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

// containsRun says whether words holds run as consecutive words.
func containsRun(words, run []string) bool {
	if len(run) == 0 || len(run) > len(words) {
		return false
	}
outer:
	for i := 0; i+len(run) <= len(words); i++ {
		for j, w := range run {
			if words[i+j] != w {
				continue outer
			}
		}
		return true
	}
	return false
}

// matchWords splits text into lowercased words on anything that is not a
// letter or digit, so hyphens and punctuation never separate a match; unless
// exact, each word is reduced to its stem.
func matchWords(text string, exact bool) []string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if !exact {
		for i, w := range words {
			words[i] = stem(w)
		}
	}
	return words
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
