package runtime

import (
	"context"
	stderrors "errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/types"
)

// roleNotice marks what the chat says about a run that did not finish: for the
// people reading, never sent to a model.
const roleNotice = "notice"

// Codes of a notice, each with its own wording in the chat.
const (
	NoticeStopped          = "stopped"
	NoticeTimeout          = "timeout"
	NoticeBudget           = "budget"
	NoticeModelUnavailable = "model_unavailable"
	NoticeProviderKey      = "provider_key"
	NoticeProviderBusy     = "provider_busy"
	NoticeTooLong          = "too_long"
	NoticeProviderFailed   = "provider_failed"
	NoticeToolsFailed      = "tools_failed"
	NoticeGuardBlocked     = "guard_blocked"
	NoticeWithheld         = "withheld"
	NoticeFailed           = "failed"
)

// noticeCoder is an error that names its own notice code: a run with no
// provider to serve it.
type noticeCoder interface{ NoticeCode() string }

// httpStatuser is a provider's refusal, with the status it answered.
type httpStatuser interface{ HTTPStatus() int }

// Notice sorts a run's error into the code the chat words it by, and the
// details that wording needs.
func Notice(err error) (code string, detail map[string]string) {
	detail = map[string]string{}
	var coded noticeCoder
	if stderrors.As(err, &coded) {
		return coded.NoticeCode(), detail
	}
	if stderrors.Is(err, context.Canceled) {
		return NoticeStopped, detail
	}

	var e *errors.Error
	if !stderrors.As(err, &e) {
		return NoticeFailed, detail
	}
	meta := e.Meta()
	switch meta.AsString("code") {
	case "stopped":
		return NoticeStopped, detail
	case "timeout":
		if limit := meta.AsString("limit"); limit != "" {
			if d, perr := time.ParseDuration(limit); perr == nil {
				detail["limit"] = d.String()
			}
		}
		return NoticeTimeout, detail
	case "limit_exceeded":
		if b := meta.AsInt("budget"); b > 0 {
			detail["budget"] = strconv.Itoa(b)
		}
		return NoticeBudget, detail
	case "mcp_error":
		return NoticeToolsFailed, detail
	case "guard_blocked":
		detail["reason"] = meta.AsString("reason")
		return NoticeGuardBlocked, detail
	case "canary_triggered":
		return NoticeWithheld, detail
	case "llm_error":
		return providerNotice(err, meta.AsString("model"), detail)
	}
	return NoticeFailed, detail
}

// providerNotice sorts a provider's failure by the status it answered and
// what it said.
func providerNotice(err error, model string, detail map[string]string) (string, map[string]string) {
	var st httpStatuser
	if !stderrors.As(err, &st) {
		return NoticeProviderFailed, detail
	}
	msg := strings.ToLower(err.Error())
	switch status := st.HTTPStatus(); {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return NoticeProviderKey, detail
	case status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable || status == 529:
		return NoticeProviderBusy, detail
	case strings.Contains(msg, "context length") || strings.Contains(msg, "context window") ||
		strings.Contains(msg, "too long") || strings.Contains(msg, "too many tokens") ||
		strings.Contains(msg, "maximum context"):
		return NoticeTooLong, detail
	case (status == http.StatusBadRequest || status == http.StatusNotFound || status == http.StatusUnprocessableEntity) &&
		strings.Contains(msg, "model"):
		if model != "" {
			detail["model"] = model
		}
		return NoticeModelUnavailable, detail
	}
	return NoticeProviderFailed, detail
}

// noticeMessage is the stored notice for a run that ended with err.
func noticeMessage(err error, at time.Time) types.AiConversationMessage {
	code, detail := Notice(err)
	if len(detail) == 0 {
		detail = nil
	}
	return types.AiConversationMessage{
		Role:      roleNotice,
		Content:   err.Error(),
		Code:      code,
		Detail:    detail,
		CreatedAt: &at,
	}
}
