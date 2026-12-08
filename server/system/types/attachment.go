package types

import (
	"database/sql/driver"
	"encoding/json"
	"github.com/crusttech/human/server/pkg/sql"

	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// AttachmentFilter is used for filtering and as a return value from Find
	AttachmentFilter struct {
		Kind   string `json:"kind,omitempty"`
		Filter string `json:"filter"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*Attachment) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Sorting
		filter.Paging
	}
)

const (
	AttachmentKindSettings       string = "settings"
	AttachmentKindAvatar         string = "avatar"
	AttachmentKindAvatarInitials string = "avatar-initials"
	AttachmentKindChatbot        string = "chatbot"
	AttachmentKindAutomation     string = "automation"
	// AttachmentKindKnowledge is a file a knowledge base searches.
	AttachmentKindKnowledge string = "knowledge"
	// A file sent in a chat room; served only through the room, to its people.
	AttachmentKindChat string = "chat"
	// A file sent to an agent in a conversation; served only through the
	// conversation, to the person who started it.
	AttachmentKindAiConversation string = "ai-conversation"
)

// AttachmentServedByItsOwner says a kind of file is served only through the
// room or conversation it was sent in, never by the generic attachment routes.
func AttachmentServedByItsOwner(kind string) bool {
	return kind == AttachmentKindChat || kind == AttachmentKindAiConversation
}

func (a *Attachment) SetOriginalImageMeta(width, height int, animated bool) *AttachmentFileMeta {
	a.imageMeta(&a.Meta.Original, width, height, animated)
	return &a.Meta.Original
}

func (a *Attachment) SetPreviewImageMeta(width, height int, animated bool) *AttachmentFileMeta {
	if a.Meta.Preview == nil {
		a.Meta.Preview = &AttachmentFileMeta{}
	}

	a.imageMeta(a.Meta.Preview, width, height, animated)
	return a.Meta.Preview
}

func (a *Attachment) imageMeta(in *AttachmentFileMeta, width, height int, animated bool) {
	if in.Image == nil {
		in.Image = &AttachmentImageMeta{}
	}

	if width > 0 && height > 0 {
		in.Image.Animated = animated
		in.Image.Width = width
		in.Image.Height = height
	}
}

// storedAttachmentMeta is meta as the database holds it: with the
// transcript, which meta's own JSON leaves out.
type storedAttachmentMeta struct {
	AttachmentMeta
	Transcript *AttachmentTranscript `json:"transcript,omitempty"`
}

func (meta *AttachmentMeta) Scan(src any) error {
	var stored storedAttachmentMeta
	if err := sql.ParseJSON(src, &stored); err != nil {
		return err
	}
	*meta = stored.AttachmentMeta
	meta.Transcript = stored.Transcript
	return nil
}

func (meta AttachmentMeta) Value() (driver.Value, error) {
	return json.Marshal(storedAttachmentMeta{AttachmentMeta: meta, Transcript: meta.Transcript})
}
