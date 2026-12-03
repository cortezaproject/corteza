package runtime

import (
	"context"

	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/system/agentic/guard"
	"github.com/crusttech/human/server/system/agentic/observability"
	"github.com/crusttech/human/server/system/agentic/skills"
	"github.com/crusttech/human/server/system/types"
)

type (
	// runtime executes the agent conversation loop.
	runtime struct {
		registry          Registry
		llm               LLMClient
		mcp               MCPClient
		conversationStore ConversationStore
		knowledgeBase     KnowledgeBaseStore
		obs               *observability.Bus
		taqService        TAQService
		workflowService   WorkflowService
		nsModResolver     NsModResolver
		builtinGuard      guard.GuardService
		providerGuard     guard.GuardService
		skills            skills.Registry
		recorder          RunRecorder
		usageRecorder     UsageRecorder
		enforcements      Enforcements
		runAccess         RunAccess
		callers           Callers
		classifier        Classifier
		knowledgeSearch   KnowledgeSearcher

		// onTitle hears a conversation named after its first run, for the
		// screens of the person who ran it.
		onTitle func(userID, conversationID uint64, title string)

		// background runs work the run does not wait for; nil runs it in a
		// goroutine.
		background func(func())
	}

	// TitleWriter fills a conversation's title when it has none, leaving the
	// rest of the conversation as it is.
	TitleWriter interface {
		SetTitle(ctx context.Context, ID uint64, title string) error
	}

	// RunAccess says whether the caller may run an agent
	RunAccess interface {
		CanRunAgent(context.Context, *types.Agent) bool
	}

	// Registry interface for fetching agent definitions
	Registry interface {
		Get(ctx context.Context, id uint64) (*types.Agent, error)
	}

	// AgentRequest represents the input for an agent execution.
	AgentRequest struct {
		AgentID        uint64         `json:"agentID,string"`
		Input          string         `json:"input"`
		ConversationID uint64         `json:"conversationID,string"`
		ExecContext    map[string]any `json:"execContext"` // User/system context
		Attachments    []Attachment   `json:"attachments"`

		// Screened is what the input guard reads in place of Input, when set:
		// the input without the text an agent wrote itself.
		Screened string `json:"-"`

		// ApprovedTools are the tools the user has agreed this agent may use,
		// by name. A tool whose mode is "ask" runs only if it is named here.
		//
		// They are carried by the request rather than stored on the
		// conversation deliberately: approving is the user's own act, and a
		// caller that sends an approval it was never given has done nothing it
		// could not have done by clicking the prompt. Keeping them out of the
		// database also means an approval never quietly becomes policy.
		//
		// AllChanges among them approves every tool that deletes nothing;
		// see approves.
		ApprovedTools []string `json:"approvedTools,omitempty"`

		// Unattended says there is nobody to put an approval to — a chatbot
		// widget, or a run started by an automation. A tool set to "ask" is
		// refused rather than stalling a run nothing will ever come back to.
		Unattended bool `json:"-"`

		// Private keeps the run's text out of observability events: what was
		// asked and answered, and tool arguments, results and errors.
		Private bool `json:"-"`

		// ChatRoomID is the Messaging conversation the run answers in;
		// recorded with each model call.
		ChatRoomID uint64 `json:"-"`

		// Webapp says someone is chatting in the webapp: a run that does not
		// finish stores a notice saying why.
		Webapp bool `json:"-"`

		// Titled names the conversation once its first run ends, however it
		// ends: a conversation people read (the webapp, a chatbot, Messaging,
		// an agent run through MCP), not an automation's.
		Titled bool `json:"-"`

		// ChatbotID is the chatbot whose session started the run; the
		// enforcements that check that chatbot check the run.
		ChatbotID uint64 `json:"-"`

		// OnDelta receives the model's text as it streams in. Nothing streams
		// while a runtime enforcement checks the run: a reply is shown only once
		// it has been checked.
		OnDelta func(Delta) `json:"-"`

		// OnTool hears each tool call start and end, for a caller showing the
		// run as it happens.
		OnTool func(ToolEvent) `json:"-"`

		// OnConversation hears the conversation's ID as soon as the run has
		// one, so a caller can continue it even if the run never finishes.
		OnConversation func(uint64) `json:"-"`
	}

	// ToolEvent is a tool call starting ("start") or finishing ("end"); a call
	// refused before it ran only ends, with the reason as Error.
	ToolEvent struct {
		Phase      string `json:"phase"`
		Tool       string `json:"tool"`
		Title      string `json:"title,omitempty"`
		Error      string `json:"error,omitempty"`
		DurationMs int    `json:"durationMs,omitempty"`
		// Waiting: the call did not run; it waits on the person's approval.
		Waiting bool `json:"waiting,omitempty"`
		// View is the page the chat draws the call's result with, on an end
		// event of a call that has one; Result is that result as the model
		// read it.
		View   *types.AiConversationToolView `json:"view,omitempty"`
		Result string                        `json:"result,omitempty"`
	}

	// Attachment represents a file or image attached to the request.
	Attachment struct {
		Name      string `json:"name"`
		MediaType string `json:"mediaType"`
		Content   []byte `json:"content"` // Or a stream/reader if needed
	}

	// AgentResponse represents the output of an agent execution.
	AgentResponse struct {
		Output string `json:"output"`
		// Thinking is the model's summary of its reasoning over the run, for
		// a reader who wants to see how it got to Output.
		Thinking       string         `json:"thinking,omitempty"`
		ConversationID uint64         `json:"conversationID,string"`
		ToolCalls      []ToolCallInfo `json:"toolCalls"`
		Decisions      []DecisionInfo `json:"decisions"`
		Usage          Usage          `json:"usage"`
		// SystemPrompt is the prompt the run was compiled with, canary removed.
		SystemPrompt string `json:"systemPrompt,omitempty"`
		// Sources are the knowledge passages the reply cites, numbered as its
		// [n] markers; all it was given, uncited, when it cites none.
		Sources []types.AiConversationSource `json:"sources,omitempty"`

		// Status is "complete", or "awaiting_approval" when the run stopped to
		// ask. In the second case Output holds what the agent had to say up to
		// that point and PendingApproval says what it wants to do next.
		Status          string           `json:"status,omitempty"`
		PendingApproval *PendingApproval `json:"pendingApproval,omitempty"`
	}

	// PendingApproval is the tool call a run stopped on, described well enough
	// for a person to say yes or no to it.
	PendingApproval struct {
		Tool string `json:"tool"`
		// Title is what to call it in front of a person; a TAQ or workflow
		// tool's name ("taq_<id>") names nothing anyone recognises.
		Title string         `json:"title,omitempty"`
		Args  map[string]any `json:"args,omitempty"`
		// Risk is the tool's own classification — "write" or "destructive" —
		// so a prompt can say how much is being asked for.
		Risk string `json:"risk,omitempty"`
		// AllChanges says approving AllChanges would cover this call.
		AllChanges bool `json:"allChanges,omitempty"`
		// Preview is what the call would change, from a tool that can say so
		// without making the change.
		Preview any `json:"preview,omitempty"`
	}

	DecisionInfo struct {
		Iteration int      `json:"iteration"`
		Decision  string   `json:"decision"`
		Tools     []string `json:"tools,omitempty"`
		Reasoning string   `json:"reasoning,omitempty"`
		Usage     Usage    `json:"usage"`
	}

	// ToolCallInfo describes a tool call that was executed.
	ToolCallInfo struct {
		Tool       string         `json:"tool"`
		Args       map[string]any `json:"args"`
		Result     any            `json:"result"`
		Error      string         `json:"error,omitempty"`
		DurationMs int            `json:"durationMs"`
		// Waiting: the call did not run; it waits on the person's approval.
		Waiting bool `json:"waiting,omitempty"`
		// View is the page the chat draws the result with and ViewResult the
		// result it draws; see ToolEvent.
		View       *types.AiConversationToolView `json:"-"`
		ViewResult string                        `json:"-"`
	}

	// Usage tracks token usage.
	Usage struct {
		InputTokens   int `json:"inputTokens"`
		OutputTokens  int `json:"outputTokens"`
		ContextWindow int `json:"contextWindow"`
		// CacheReadTokens and CacheWriteTokens are the input tokens served
		// from, and written to, the provider's prompt cache.
		CacheReadTokens  int `json:"cacheReadTokens,omitempty"`
		CacheWriteTokens int `json:"cacheWriteTokens,omitempty"`
	}

	// LLMClient abstracts the LLM provider.
	LLMClient interface {
		// Chat sends one model turn and returns what the model answered,
		// passing text to req.OnDelta as it arrives.
		Chat(ctx context.Context, req ChatRequest) (*LLMResponse, error)

		// Capabilities says what the model behind a config can do that changes
		// how the runtime builds its requests.
		Capabilities(ctx context.Context, config LLMConfig) (Capabilities, error)
	}

	ChatRequest struct {
		System string
		// SystemTail follows System and differs per conversation, so it is
		// kept out of the prefix a provider caches across conversations.
		SystemTail string
		History    []types.AiConversationMessage
		Tools      []Tool
		Config     LLMConfig
		OnDelta    func(Delta)
	}

	LLMConfig struct {
		ProviderID   uint64
		Model        string
		Temperature  *float64
		OutputTokens int

		// CacheKey groups requests that share a prompt prefix, for providers
		// that route caching by key.
		CacheKey string

		// Effort is the agent's choice of how hard a reasoning model works:
		// "quick", "balanced" or "thorough"; "" leaves the model's default.
		Effort string
	}

	// Capabilities are the parts of a model profile the runtime acts on.
	Capabilities struct {
		// NativeToolSearch: deferred tools go to the provider, which searches
		// and loads them itself.
		NativeToolSearch bool
		// UpfrontTools is how many tool definitions to send before the rest
		// are deferred.
		UpfrontTools int
		// RepairToolInput: coerce tool arguments to their schema before a call.
		RepairToolInput bool
		// ContextWindow is the most input the model takes, in tokens; 0 when
		// unknown.
		ContextWindow int
		// NativeCompaction: the provider compacts the conversation itself.
		NativeCompaction bool
	}

	// Delta is a piece of a model turn as it streams in: Kind is "text" or
	// "reasoning".
	Delta struct {
		Kind string `json:"kind"`
		Text string `json:"text"`
	}

	LLMResponse struct {
		Text      string
		Reasoning string
		ToolCalls []ToolCall
		Usage     Usage
		// Native is the turn as the provider returned it, replayed verbatim to
		// the same API so reasoning and cache prefixes survive.
		Native *types.AiConversationNative
		// ProviderID and Model are the provider the turn went to and the
		// model that answered, as the provider named it.
		ProviderID uint64
		Model      string
	}

	ToolCall struct {
		ID   string
		Name string
		Args map[string]any
	}

	KnowledgeBaseStore interface {
		FindByID(ctx context.Context, ID uint64) (*types.KnowledgeBase, error)
	}

	TAQService interface {
		FindByID(ctx context.Context, ID uint64) (*autoTypes.NgAutomation, error)
		LookupByHandle(ctx context.Context, projectID uint64, handle string) (*autoTypes.NgAutomation, error)
	}

	WorkflowService interface {
		FindByID(ctx context.Context, ID uint64) (*autoTypes.Workflow, error)
		LookupByHandle(ctx context.Context, projectID uint64, handle string) (*autoTypes.Workflow, error)
	}

	NsModResolver interface {
		Resolve(ctx context.Context, namespace, module string) (nsID, modID uint64, err error)
		LookupNamespace(ctx context.Context, id uint64) (NsHandle, error)
		LookupModule(ctx context.Context, nsID, modID uint64) (ModHandle, error)
	}

	// ProjectNamespaceResolver is an NsModResolver that also finds the
	// namespace a project version builds in.
	ProjectNamespaceResolver interface {
		LookupProjectNamespace(ctx context.Context, projectID uint64) (NsHandle, error)
	}

	NsHandle struct {
		ID             uint64
		Handle         string
		Name           string
		CreatedByAgent uint64
	}

	ModHandle struct {
		ID             uint64
		NamespaceID    uint64
		Handle         string
		Name           string
		CreatedByAgent uint64
	}

	// MCPClient abstracts the Model Context Protocol tools.
	MCPClient interface {
		// GetTools returns tools filtered to the agent's allowed tool list.
		GetTools(ctx context.Context, allowedTools []string) ([]Tool, error)
		// ExecuteTool executes a specific tool.
		ExecuteTool(ctx context.Context, toolName string, args map[string]any) (any, error)
		// ToolNamesIn lists the tools in a group at or below a risk ceiling, so
		// a grant can name a set instead of every member of it.
		ToolNamesIn(group, maxRisk string) []string
	}

	// ArgumentChecker is an MCPClient that refuses arguments a tool does not
	// take, the same check its HTTP transport makes.
	ArgumentChecker interface {
		CheckArguments(tool string, args map[string]any) error
	}

	// ViewExecutor is an MCPClient that also returns the page a tool's
	// result is drawn with: nil for a tool that has none.
	ViewExecutor interface {
		ExecuteToolView(ctx context.Context, toolName string, args map[string]any) (any, *types.AiConversationToolView, error)
	}

	// Previewer is an MCPClient that can say what a write would change
	// without making it: nil for a tool that cannot.
	Previewer interface {
		Preview(ctx context.Context, toolName string, args map[string]any) (any, error)
	}

	// ErrorDescriber is an MCPClient that names a failed call's kind and the
	// move that follows it, as its HTTP transport does.
	ErrorDescriber interface {
		DescribeError(err error, tool string) (code, next string)
	}

	Tool struct {
		Name        string         `json:"name"`
		Title       string         `json:"title,omitempty"`
		Description string         `json:"description"`
		InputSchema map[string]any `json:"inputSchema"`

		// How the tool is classified, so a picker can group it and say what it
		// costs to allow. A caller listing tools to choose from needs both;
		// the agent runtime itself never reads them.
		Groups []string `json:"groups,omitempty"`
		Risk   string   `json:"risk,omitempty"`

		// Deferred tools are sent for the provider's own tool search to load
		// on demand rather than as callable definitions.
		Deferred bool `json:"-"`

		// mintedEntryPoint is the trigger a TAQ tool runs its TAQ from.
		mintedEntryPoint string
	}
)

// Runtime creates a new Agent Runtime.
func Runtime(reg Registry, llm LLMClient, mcp MCPClient, convStore ConversationStore, kb KnowledgeBaseStore, obs *observability.Bus) *runtime {
	return &runtime{
		registry:          reg,
		llm:               llm,
		mcp:               mcp,
		conversationStore: convStore,
		knowledgeBase:     kb,
		obs:               obs,
	}
}

// SetOnTitle sets who hears a conversation's new title.
func (r *runtime) SetOnTitle(fn func(userID, conversationID uint64, title string)) {
	r.onTitle = fn
}

func (r *runtime) SetTAQService(s TAQService) {
	r.taqService = s
}

func (r *runtime) SetWorkflowService(s WorkflowService) {
	r.workflowService = s
}

func (r *runtime) SetNsModResolver(s NsModResolver) {
	r.nsModResolver = s
}

func (r *runtime) SetBuiltinGuard(g guard.GuardService) {
	r.builtinGuard = g
}

func (r *runtime) SetProviderGuard(g guard.GuardService) {
	r.providerGuard = g
}

func (r *runtime) SetSkillRegistry(s skills.Registry) {
	r.skills = s
}

// SetRunAccess makes every run check that its caller may run the agent
func (r *runtime) SetRunAccess(a RunAccess) {
	r.runAccess = a
}

// What a run ended as. A run that stopped to ask is not an error: the
// conversation is saved as it stands, and coming back with the tool approved
// picks it up.
const (
	StatusComplete         = "complete"
	StatusAwaitingApproval = "awaiting_approval"

	// AllChanges, among a request's ApprovedTools, approves every tool that
	// deletes nothing, TAQ and workflow tools aside. It is no tool's name: a
	// "*" is in none.
	AllChanges = "*changes"
)
