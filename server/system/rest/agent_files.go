package rest

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

func (ctrl *Agent) FileUpload(ctx context.Context, r *request.AgentFileUpload) (interface{}, error) {
	if r.Upload == nil {
		return nil, fmt.Errorf("no file uploaded")
	}
	file, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return service.DefaultAiConversationFiles.Upload(ctx, r.AgentID, r.Upload.Filename, r.Upload.Size, file)
}

func (ctrl *Agent) FileDiscard(ctx context.Context, r *request.AgentFileDiscard) (interface{}, error) {
	return api.OK(), service.DefaultAiConversationFiles.Discard(ctx, r.AgentID, r.AttachmentID)
}

// agentFiles reads the files a run's input carries, by the attachment IDs
// the caller sent.
func agentFiles(ctx context.Context, agentID uint64, ids []string) ([]types.AiConversationFile, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	nn := make([]uint64, 0, len(ids))
	for _, s := range ids {
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil || n == 0 {
			return nil, service.AiConversationErrFileNotFound()
		}
		nn = append(nn, n)
	}
	return service.DefaultAiConversationFiles.Read(ctx, agentID, nn)
}

// claimFiles marks a run's files as sent in the conversation it is bound to.
// A run outlives the request that started it, so the claim does too.
func claimFiles(ctx context.Context, files []types.AiConversationFile) func(uint64) {
	ctx = context.WithoutCancel(ctx)
	return func(conversationID uint64) {
		if len(files) > 0 {
			_ = service.DefaultAiConversationFiles.Claim(ctx, conversationID, files)
		}
	}
}

func (ctrl *AiConversation) FileOriginal(ctx context.Context, r *request.AiConversationFileOriginal) (interface{}, error) {
	att, fh, err := service.DefaultAiConversationFiles.Open(ctx, r.AiConversationID, r.AttachmentID)
	if err != nil {
		return nil, err
	}
	return serveDownload(att.Name, fh), nil
}

// serveDownload writes a file as a download, so nothing a person sent runs
// in a reader's browser.
func serveDownload(name string, fh io.ReadSeekCloser) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, req *http.Request) {
		defer fh.Close()
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
		h.Set("Cache-Control", "private, no-store")
		h.Set("Content-Type", "application/octet-stream")
		h.Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(name))
		http.ServeContent(w, req, "", time.Time{}, fh)
	}
}
