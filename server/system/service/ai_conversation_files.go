package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"

	a "github.com/crusttech/human/server/pkg/auth"
	perrors "github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/knowledge"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

const (
	// AiConversationFileMaxBytes is the largest file a person sends an agent.
	AiConversationFileMaxBytes = 25 << 20
	// AiConversationFilesMax is how many files one message carries.
	AiConversationFilesMax = 10

	aiFileAgentLabel        = "agentID"
	aiFileConversationLabel = "aiConversationID"
)

type (
	// aiConversationFiles keeps the files people send agents: uploaded ahead
	// of the message, read into text when it is sent, and served back only to
	// the person who started the conversation.
	aiConversationFiles struct {
		store store.Storer
		ac    interface {
			CanRunAgent(context.Context, *types.Agent) bool
		}
		files interface {
			CreateAiConversationAttachment(ctx context.Context, tenantID uint64, labels map[string]string, name string, size int64, fh io.ReadSeeker) (*types.Attachment, error)
			OpenOriginal(att *types.Attachment) (io.ReadSeekCloser, error)
			DeleteByID(ctx context.Context, ID uint64) error
		}
		scans scanReader
	}

	// AiConversationUpload is a file uploaded to an agent and not sent yet.
	AiConversationUpload struct {
		AttachmentID uint64 `json:"attachmentID,string"`
		Name         string `json:"name"`
		Size         int64  `json:"size"`
		Mimetype     string `json:"mimetype"`
		// Pages and PagesRead are a transcribed file's pages and how many of
		// them its text covers; 0 for a file read as it is.
		Pages     int `json:"pages,omitempty"`
		PagesRead int `json:"pagesRead,omitempty"`
	}
)

func AiConversationFiles() *aiConversationFiles {
	return &aiConversationFiles{
		store: DefaultStore,
		ac:    DefaultAccessControl,
		files: DefaultAttachment.(*attachment),
	}
}

// AgentTakesFiles says whether people may send the agent files.
func AgentTakesFiles(agent *types.Agent) bool {
	return agent != nil && agent.Meta.AcceptFiles != nil && *agent.Meta.AcceptFiles
}

// Upload stores a file the caller will send the agent with their next
// message. It is refused unless the agent takes files and its text can be
// read, so a file that would reach the agent as nothing never gets that far.
// A scan or picture the agent's provider transcribes is transcribed here,
// once, and the file keeps the transcript.
func (svc *aiConversationFiles) Upload(ctx context.Context, agentID uint64, name string, size int64, fh io.ReadSeeker) (*AiConversationUpload, error) {
	agent, err := svc.runnable(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if size <= 0 {
		return nil, AiConversationErrFileEmpty()
	}
	if size > AiConversationFileMaxBytes {
		return nil, AiConversationErrFileTooLarge()
	}
	data, err := io.ReadAll(io.LimitReader(fh, AiConversationFileMaxBytes+1))
	if err != nil {
		return nil, err
	}
	read, err := svc.scans.read(ctx, agent, 0, name, "", data)
	if err != nil {
		return nil, err
	}

	att, err := svc.files.CreateAiConversationAttachment(ctx, agent.TenantID, map[string]string{
		aiFileAgentLabel: strconv.FormatUint(agent.ID, 10),
	}, name, int64(len(data)), bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if read.transcribed() {
		if err = keepTranscript(ctx, svc.store, att, read); err != nil {
			return nil, err
		}
	}
	return &AiConversationUpload{
		AttachmentID: att.ID,
		Name:         att.Name,
		Size:         att.Meta.Original.Size,
		Mimetype:     att.Meta.Original.Mimetype,
		Pages:        read.pages,
		PagesRead:    read.pagesRead,
	}, nil
}

// Discard takes back a file the caller uploaded to the agent and has not sent.
func (svc *aiConversationFiles) Discard(ctx context.Context, agentID, attachmentID uint64) error {
	att, err := svc.upload(ctx, agentID, attachmentID)
	if err != nil {
		return err
	}
	if att.Meta.Labels[aiFileConversationLabel] != "" {
		return AiConversationErrFileNotFound()
	}
	return svc.files.DeleteByID(ctx, att.ID)
}

// Read turns the caller's uploads to the agent into the files a message
// carries, each with its text. A file sent before (a retried message) is read
// again as it is; a transcribed one gives the transcript it keeps.
func (svc *aiConversationFiles) Read(ctx context.Context, agentID uint64, ids []uint64) ([]types.AiConversationFile, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if len(ids) > AiConversationFilesMax {
		return nil, AiConversationErrTooManyFiles()
	}
	if _, err := svc.runnable(ctx, agentID); err != nil {
		return nil, err
	}

	out := make([]types.AiConversationFile, 0, len(ids))
	for _, id := range slices.Compact(slices.Clone(ids)) {
		att, err := svc.upload(ctx, agentID, id)
		if err != nil {
			return nil, err
		}
		f, err := svc.read(att)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// Claim marks files as sent in a conversation.
func (svc *aiConversationFiles) Claim(ctx context.Context, conversationID uint64, files []types.AiConversationFile) error {
	for _, f := range files {
		att, err := store.LookupAttachmentByID(ctx, svc.store, f.AttachmentID)
		if err != nil {
			return err
		}
		if att.Meta.Labels == nil {
			att.Meta.Labels = map[string]string{}
		}
		att.Meta.Labels[aiFileConversationLabel] = strconv.FormatUint(conversationID, 10)
		if err = store.UpdateAttachment(ctx, svc.store, att); err != nil {
			return err
		}
	}
	return nil
}

// Open serves a file sent in a conversation to the person who started it.
func (svc *aiConversationFiles) Open(ctx context.Context, conversationID, attachmentID uint64) (*types.Attachment, io.ReadSeekCloser, error) {
	conv, err := store.LookupAiConversationByID(ctx, svc.store, conversationID)
	if perrors.IsNotFound(err) || (err == nil && !startedBy(ctx, conv)) {
		return nil, nil, AiConversationErrFileNotFound()
	} else if err != nil {
		return nil, nil, err
	}
	if !conversationHasFile(conv, attachmentID) {
		return nil, nil, AiConversationErrFileNotFound()
	}
	att, err := store.LookupAttachmentByID(ctx, svc.store, attachmentID)
	if perrors.IsNotFound(err) || (err == nil && (att.Kind != types.AttachmentKindAiConversation || att.DeletedAt != nil)) {
		return nil, nil, AiConversationErrFileNotFound()
	} else if err != nil {
		return nil, nil, err
	}
	fh, err := svc.files.OpenOriginal(att)
	if err != nil {
		return nil, nil, err
	}
	return att, fh, nil
}

func conversationHasFile(conv *types.AiConversation, attachmentID uint64) bool {
	for _, m := range conv.Messages {
		for _, f := range m.Files {
			if f.AttachmentID == attachmentID {
				return true
			}
		}
	}
	return false
}

// runnable is the agent, provided the caller may run it and it takes files.
func (svc *aiConversationFiles) runnable(ctx context.Context, agentID uint64) (*types.Agent, error) {
	agent, err := store.LookupAgentByID(ctx, svc.store, agentID)
	if perrors.IsNotFound(err) || (err == nil && agent.DeletedAt != nil) {
		return nil, AgentErrNotFound()
	} else if err != nil {
		return nil, err
	}
	if !svc.ac.CanRunAgent(ctx, agent) {
		return nil, AgentErrNotFound()
	}
	if !AgentTakesFiles(agent) {
		return nil, AiConversationErrFilesOff()
	}
	return agent, nil
}

// upload is one of the caller's own uploads to the agent.
func (svc *aiConversationFiles) upload(ctx context.Context, agentID, attachmentID uint64) (*types.Attachment, error) {
	me := a.GetIdentityFromContext(ctx).Identity()
	att, err := store.LookupAttachmentByID(ctx, svc.store, attachmentID)
	if perrors.IsNotFound(err) {
		return nil, AiConversationErrFileNotFound()
	} else if err != nil {
		return nil, err
	}
	if me == 0 || att.OwnerID != me || att.DeletedAt != nil ||
		att.Kind != types.AttachmentKindAiConversation ||
		att.Meta.Labels[aiFileAgentLabel] != strconv.FormatUint(agentID, 10) {
		return nil, AiConversationErrFileNotFound()
	}
	return att, nil
}

func (svc *aiConversationFiles) read(att *types.Attachment) (types.AiConversationFile, error) {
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
	f.Text, err = fileText(att.Name, f.Mimetype, data)
	return f, err
}

// fileText is the text of a file an agent is sent: each section of it under
// where it sits in the file, so the agent can say which page it read.
func fileText(name, mimetype string, data []byte) (string, error) {
	format := knowledge.FormatOf(name, mimetype)
	if format == "" {
		return "", AiConversationErrFileUnreadable()
	}
	doc, err := knowledge.Extract(format, data)
	switch {
	case errors.Is(err, knowledge.ErrNoText):
		return "", AiConversationErrFileNoText()
	case errors.Is(err, knowledge.ErrUnsupported):
		return "", AiConversationErrFileUnreadable()
	case err != nil:
		return "", AiConversationErrFileUnreadable().Wrap(err)
	}

	var b strings.Builder
	for _, s := range doc.Sections {
		heading := s.Heading
		if heading == s.Ref {
			heading = ""
		}
		where := strings.TrimSpace(strings.Join(nonEmpty(s.Ref, heading), " · "))
		if where != "" {
			b.WriteString("[" + where + "]\n")
		}
		b.WriteString(strings.TrimSpace(s.Text))
		b.WriteString("\n\n")
	}
	text := strings.TrimSpace(b.String())
	if text == "" {
		return "", AiConversationErrFileNoText()
	}
	return text, nil
}

func nonEmpty(ss ...string) []string {
	out := ss[:0:0]
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}
