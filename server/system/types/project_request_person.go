package types

type (
	ProjectRequestPersonFilter struct {
		RequestID []uint64
		UserID    uint64
		TenantID  uint64
		Kind      string
		Limit     uint
	}
)

const (
	// What a person on a request besides its assignee is: a collaborator
	// works it with the assignee, a watcher follows it.
	RequestPersonCollaborator = "collaborator"
	RequestPersonWatcher      = "watcher"
)
