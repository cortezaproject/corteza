package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"strconv"
	"time"

	"github.com/bep/godartsass/v2"

	baseAutomation "github.com/crusttech/human/server/automation/automation"
	automationService "github.com/crusttech/human/server/automation/service"
	discoveryService "github.com/crusttech/human/server/discovery/service"
	"github.com/crusttech/human/server/pkg/actionlog"
	internalAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/healthcheck"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/objstore"
	"github.com/crusttech/human/server/pkg/objstore/minio"
	"github.com/crusttech/human/server/pkg/objstore/plain"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/valuestore"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/api/cred_registry"
	agenticGuard "github.com/crusttech/human/server/system/agentic/guard"
	agenticMcp "github.com/crusttech/human/server/system/agentic/mcp"
	"github.com/crusttech/human/server/system/agentic/observability"
	agenticRuntime "github.com/crusttech/human/server/system/agentic/runtime"
	agenticSkills "github.com/crusttech/human/server/system/agentic/skills"
	"github.com/crusttech/human/server/system/agentic/systemagents"
	"github.com/crusttech/human/server/system/automation"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/renderer"
	"github.com/crusttech/human/server/system/service/appstore"
	"github.com/crusttech/human/server/system/service/dml"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	websocketSender interface {
		Send(kind string, payload interface{}, userIDs ...uint64) error
	}

	Config struct {
		ActionLog      options.ActionLogOpt
		ActionlogStore store.Storer
		Discovery      options.DiscoveryOpt
		Storage        options.ObjectStoreOpt
		DB             options.DBOpt
		Template       options.TemplateOpt
		Auth           options.AuthOpt
		RBAC           options.RbacOpt
		Limit          options.LimitOpt
		Attachment     options.AttachmentOpt
		Webapps        options.WebappOpt
		Agentic        options.AgenticOpt
		Appstore       options.AppstoreOpt
		ObsBus         *observability.Bus
		Corredor       options.CorredorOpt
		HTTPServer     options.HttpServerOpt
		HTTPClient     options.HTTPClientOpt
		SMTP           options.SMTPOpt
	}

	eventDispatcher interface {
		WaitFor(ctx context.Context, ev eventbus.Event) (err error)
		WaitForEach(ctx context.Context, ev eventbus.Event) error
		Dispatch(ctx context.Context, ev eventbus.Event)
	}

	// AgenticRunner abstracts the agentic runtime execution.
	AgenticRunner interface {
		Run(ctx context.Context, req *agenticRuntime.AgentRequest) (*agenticRuntime.AgentResponse, error)
		SetOnTitle(fn func(userID, conversationID uint64, title string))
		SetTAQService(s agenticRuntime.TAQService)
		SetWorkflowService(s agenticRuntime.WorkflowService)
		SetNsModResolver(s agenticRuntime.NsModResolver)
		SetBuiltinGuard(g agenticGuard.GuardService)
		SetProviderGuard(g agenticGuard.GuardService)
		SetSkillRegistry(s agenticSkills.Registry)
		SetRecorder(rec agenticRuntime.RunRecorder)
		SetUsageRecorder(u agenticRuntime.UsageRecorder)
		SetEnforcements(e agenticRuntime.Enforcements)
		SetRunAccess(a agenticRuntime.RunAccess)
		SetCallers(c agenticRuntime.Callers)
		SetClassifier(c agenticRuntime.Classifier)
		SetKnowledgeSearcher(s agenticRuntime.KnowledgeSearcher)
	}
)

var (
	// DefaultObsBus is the agentic observability bus, exposed so that
	// surface-level integrations (chatbot widget SSE) can attach dispatchers.
	DefaultObsBus *observability.Bus

	DefaultObjectStore objstore.Store

	// DefaultStore is an interface to storage backend(s)
	// ng (next-gen) is a temporary prefix
	// so that we can differentiate between it and the file-only store
	DefaultStore store.Storer

	DefaultLogger *zap.Logger

	// DefaultSettings controls system's settings
	DefaultSettings *settings

	// DefaultChartColorScheme manages the instance's chart palettes
	DefaultChartColorScheme *chartColorScheme

	DefaultStylesheet *stylesheet

	// DefaultAccessControl Access control checking
	DefaultAccessControl *accessControl

	DefaultAuthNotification AuthNotificationService

	// CurrentSettings represents current system settings
	CurrentSettings = &types.AppSettings{}

	DefaultActionlog actionlog.Recorder

	DefaultSink *sink

	DefaultCorredorScript *corredorScript

	DefaultAuth                      *auth
	DefaultAuthClient                *authClient
	DefaultUser                      *user
	DefaultCredentials               *credentials
	DefaultDalConnection             *dalConnection
	DefaultDalSchemaAlteration       *dalSchemaAlteration
	DefaultRole                      *role
	DefaultUserGroup                 *userGroup
	DefaultApplication               *application
	DefaultReminder                  ReminderService
	DefaultNotification              NotificationService
	DefaultAttachment                AttachmentService
	DefaultRenderer                  TemplateService
	DefaultResourceTranslation       ResourceTranslationService
	DefaultQueue                     *queue
	DefaultAgent                     *agent
	DefaultAiConversation            *aiConversation
	DefaultAiConversationFiles       *aiConversationFiles
	DefaultChat                      *chat
	DefaultKnowledgeBase             *knowledgeBase
	DefaultKnowledge                 *knowledgeService
	DefaultLabelDefinition           *labelDefinition
	DefaultChatbot                   *chatbot
	DefaultChatbotSession            *chatbotSession
	DefaultChatbotPreview            *chatbotPreview
	DefaultProject                   *project
	DefaultProjectAiSystem           *projectAiSystem
	DefaultProjectFriaScenario       *projectFriaScenario
	DefaultProjectPolicy             *projectPolicy
	DefaultProjectSensitiveData      *projectSensitiveData
	DefaultProjectDpia               *projectDpia
	DefaultProjectExternalForm       *projectExternalForm
	DefaultProjectPwa                *projectPwa
	DefaultProjectCdn                *projectCdn
	DefaultProjectKnowledgeRegister  *projectKnowledgeRegister
	DefaultProjectRuntimeEnforcement *projectRuntimeEnforcement
	DefaultProjectMonitoringRule     *projectMonitoringRule
	DefaultProjectRequest            *projectRequest
	DefaultProjectSubmission         *projectSubmission
	DefaultDeskSettings              *deskSettings
	DefaultProjectRiskFramework      *projectRiskFramework
	DefaultTenant                    *tenant
	DefaultAgenticRuntime            AgenticRunner
	DefaultAgentRuns                 *agenticRuntime.LiveRuns
	DefaultMCPRegistry               *agenticMcp.Registry
	DefaultLlmService                *llm.Service
	DefaultAgentProblems             *agentProblems
	DefaultApigwRoute                *apigwRoute
	DefaultApigwFilter               *apigwFilter
	DefaultApigwProfiler             *apigwProfiler
	DefaultSMTPChecker               *smtpConfigurationChecker
	DefaultExpression                *expression
	DefaultConnection                *connection
	DefaultConfiguredConnection      *configuredConnection

	DefaultStatistics *statistics
	DefaultSearch     *search
	DefaultLlmUsage   *llmUsage

	DefaultActionlogReport *actionlogReport

	// DML services
	DefaultDmlConnection *DmlConnectionSvc
	DefaultDmlMapping    *DmlMappingSvc
	DefaultDmlApplier    *dml.Applier
	DefaultDmlImporter   *dml.Importer

	// wrapper around time.Now() that will aid service testing
	now = func() *time.Time {
		c := time.Now().Round(time.Second)
		return &c
	}

	// wrapper around nextID that will aid service testing
	nextID = func() uint64 {
		return id.Next()
	}
)

func Initialize(ctx context.Context, log *zap.Logger, s store.Storer, ws websocketSender, c Config) (err error) {
	var (
		hcd = healthcheck.Defaults()
	)

	// we're doing conversion to avoid having
	// store interface exposed or generated inside app package
	DefaultStore = s

	DefaultLogger = log.Named("service")

	{
		tee := zap.NewNop()
		policy := actionlog.MakeProductionPolicy()

		if !c.ActionLog.Enabled {
			policy = actionlog.MakeDisabledPolicy()
		} else if c.ActionLog.Debug {
			policy = actionlog.MakeDebugPolicy()
			tee = logger.MakeDebugLogger()
		}

		actionlogStore := s
		if c.ActionlogStore != nil {
			actionlogStore = c.ActionlogStore
		}
		DefaultActionlog = actionlog.NewService(actionlogStore, log, tee, policy)
	}

	// Activity log for system resources
	{
		l := log
		if !c.Discovery.Debug {
			l = zap.NewNop()
		}

		DefaultResourceActivity := discoveryService.ResourceActivity(l, c.Discovery, DefaultStore, eventbus.Service())
		err = DefaultResourceActivity.InitResourceActivityLog(ctx, []string{
			// (types.User{}).RbacResource(), // @todo user?? suppose to be system:user
			"system:user",
		})
		if err != nil {
			return err
		}
	}

	sassTranspiler := dartSassTranspiler(log)

	DefaultAccessControl = AccessControl(s)
	DefaultAccessControl.rbac = rbac.WithUserCeiling(DefaultAccessControl.rbac)
	rbac.SetUserRoles(ceilingUserRoles(s))

	DefaultSettings = Settings(ctx, DefaultStore, DefaultLogger, DefaultAccessControl, DefaultActionlog, CurrentSettings, c.Webapps)
	encryptionFacts = encryptionReport(encryptionConfig{
		HTTPServer: c.HTTPServer,
		HTTPClient: c.HTTPClient,
		SMTP:       c.SMTP,
		Auth:       c.Auth,
		DB:         c.DB,
		Storage:    c.Storage,
	}, *now())
	DefaultChartColorScheme = ChartColorScheme(DefaultAccessControl, DefaultStore, DefaultSettings)
	DefaultStylesheet = Stylesheet(sassTranspiler, log)

	// Initialize credential registry for DAL API connections
	if err = initializeCredentialRegistry(DefaultStore, DefaultLogger); err != nil {
		return fmt.Errorf("failed to initialize credential registry: %w", err)
	}

	DefaultDalConnection = DalConnection(ctx, dal.Service(), c.DB)

	InitDmlServices(s, dal.Service())

	DefaultDalSchemaAlteration = DalSchemaAlteration(dal.Service())

	if DefaultObjectStore == nil {
		var (
			opt    = c.Storage
			bucket string
		)
		const svcPath = "system"
		if opt.MinioEndpoint != "" {
			bucket = minio.GetBucket(opt.MinioBucket, svcPath)

			DefaultObjectStore, err = minio.New(bucket, opt.MinioPathPrefix, svcPath, minio.Options{
				Endpoint:        opt.MinioEndpoint,
				Secure:          opt.MinioSecure,
				Strict:          opt.MinioStrict,
				AccessKeyID:     opt.MinioAccessKey,
				SecretAccessKey: opt.MinioSecretKey,

				ServerSideEncryptKey: []byte(opt.MinioSSECKey),
			})

			log.Info("initializing minio",
				zap.String("bucket", bucket),
				zap.String("endpoint", opt.MinioEndpoint),
				zap.Error(err))
		} else {
			path := opt.Path + "/" + svcPath
			DefaultObjectStore, err = plain.New(path)
			log.Info("initializing store",
				zap.String("path", path),
				zap.Error(err))
		}

		hcd.Add(objstore.Healthcheck(DefaultObjectStore), "ObjectStore/System")

		if err != nil {
			return err
		}

	}

	DefaultRenderer = Renderer(c.Template)
	DefaultResourceTranslation = ResourceTranslation()
	DefaultAuthNotification = AuthNotification(CurrentSettings, DefaultRenderer, c.Auth)
	DefaultAuthClient = AuthClient(DefaultStore, DefaultAccessControl, DefaultActionlog, eventbus.Service(), c.Auth)
	DefaultAuth = Auth(AuthOptions{LimitUsers: c.Limit.SystemUsers})
	DefaultAttachment = Attachment(DefaultObjectStore, c.Attachment, DefaultLogger)
	// Let email automation steps attach uploaded files by ID without the base
	// automation package depending on the attachment service.
	baseAutomation.SetAttachmentOpener(emailAttachmentOpener{svc: DefaultAttachment})
	baseAutomation.SetQueueWriteGuard(queueWriteGuard(DefaultStore, func(ctx context.Context, q *types.Queue) bool {
		return DefaultAccessControl.CanWriteQueueOnQueue(ctx, q)
	}))
	DefaultUser = User(UserOptions{LimitUsers: c.Limit.SystemUsers})
	DefaultCredentials = Credentials()
	DefaultRole = Role(rbac.Global())
	rbac.SetRuleGuard(projectRuleGuard(DefaultStore))
	DefaultUserGroup = UserGroup(rbac.Global())
	DefaultApplication = Application(DefaultStore, DefaultAccessControl, DefaultActionlog, eventbus.Service())
	DefaultReminder = Reminder(ctx, DefaultLogger.Named("reminder"), ws)
	DefaultNotification = Notification(ctx, DefaultLogger.Named("notification"), ws)
	DefaultSink = Sink()
	DefaultCorredorScript = CorredorScript(DefaultStore, DefaultAccessControl, DefaultLogger, c.Corredor)
	corredor.Service().SetRunRecorder(DefaultCorredorScript.Record)
	corredor.Service().SetTestGuard(DefaultCorredorScript.CanTest)
	DefaultStatistics = Statistics()
	DefaultSearch = Search()
	DefaultLlmUsage = LlmUsage()
	DefaultActionlogReport = ActionlogReport()
	DefaultQueue = Queue()
	DefaultAgent = Agent()
	DefaultAiConversation = AiConversation()
	DefaultAiConversationFiles = AiConversationFiles()
	DefaultChat = Chat(ws)
	DefaultKnowledgeBase = KnowledgeBase()
	DefaultKnowledge = Knowledge(DefaultStore, DefaultAccessControl, DefaultAttachment)
	DefaultLabelDefinition = LabelDefinition()
	DefaultChatbot = Chatbot()
	DefaultChatbotSession = ChatbotSession()
	DefaultProject = Project()
	DefaultMcpRecorder = McpRecorder(DefaultStore, DefaultLogger)
	DefaultMcpHistory = McpHistory()
	defaultProjectAccess = newProjectAccessIndex(DefaultStore)
	projectaccess.SetLookup(defaultProjectAccess.lookup)
	defaultSearchScope = newSearchScoper()
	projectaccess.SetNamespaceLookup(defaultProjectAccess.namespaceProject)
	projectaccess.SetAnyMembers(defaultProjectAccess.anyMembers)
	projectaccess.SetCoWorkers(defaultProjectAccess.coWorkers)
	actionlog.SetProjectRootResolver(func(ctx context.Context, projectID uint64) uint64 {
		root, _ := defaultProjectAccess.root(ctx, projectID)
		return root
	})
	DefaultProjectGraph = ProjectGraph(DefaultStore)
	DefaultProjectAiSystem = ProjectAiSystem()
	DefaultProjectFriaScenario = ProjectFriaScenario()
	DefaultProjectPolicy = ProjectPolicy()
	DefaultProjectSensitiveData = ProjectSensitiveData()
	DefaultProjectDpia = ProjectDpia()
	DefaultProjectExternalForm = ProjectExternalForm()
	DefaultProjectPwa = ProjectPwa()
	DefaultProjectCdn = ProjectCdn()
	DefaultProjectKnowledgeRegister = ProjectKnowledgeRegister()
	DefaultProjectRuntimeEnforcement = ProjectRuntimeEnforcement()
	DefaultProjectMonitoringRule = ProjectMonitoringRule()
	DefaultProjectRequest = ProjectRequest()
	registerWeblinks()
	DefaultProjectSubmission = ProjectSubmission(renderer.Renderer(c.Template))
	DefaultDeskSettings = DeskSettings()
	DefaultMonitoringEvaluator = MonitoringEvaluator(DefaultStore, log, DefaultProjectMonitoringRule)
	DefaultProjectRiskFramework = ProjectRiskFramework()
	DefaultTenant = Tenant()

	DefaultLlmService, err = llm.New(s, DefaultAccessControl, c.Agentic.AnthropicApiVersion)
	if err != nil {
		return fmt.Errorf("could not initialize LLM service: %w", err)
	}

	DefaultAgentProblems = AgentProblems(DefaultStore, DefaultLlmService.ListModels)

	DefaultMCPRegistry = agenticMcp.NewRegistry()

	DefaultObsBus = c.ObsBus

	// Depends on DefaultObsBus being set so SSE emissions reach subscribers.
	DefaultChatbotPreview = ChatbotPreview()

	DefaultAgenticRuntime = agenticRuntime.Runtime(
		DefaultAgent,
		DefaultLlmService,
		DefaultMCPRegistry,
		DefaultAiConversation,
		DefaultKnowledgeBase,
		c.ObsBus,
	)
	DefaultAgenticRuntime.SetKnowledgeSearcher(DefaultKnowledge)

	if skillReg, err := agenticSkills.LoadLibrary(); err != nil {
		log.Error("failed to load skill library", zap.Error(err))
	} else {
		DefaultAgenticRuntime.SetSkillRegistry(skillReg)
	}

	// Each of a person's screens hears when one of their runs starts and ends.
	DefaultAgentRuns = agenticRuntime.NewLiveRuns()
	if ws != nil {
		DefaultAgentRuns.OnChange = func(userID uint64, run agenticRuntime.LiveRunInfo, state string) {
			_ = ws.Send("agentRun", map[string]any{
				"conversationID": strconv.FormatUint(run.ConversationID, 10),
				"agentID":        strconv.FormatUint(run.AgentID, 10),
				"startedAt":      run.StartedAt,
				"state":          state,
			}, userID)
		}
	}

	// Each of a person's screens hears when a conversation of theirs is named.
	if ws != nil {
		DefaultAgenticRuntime.SetOnTitle(func(userID, conversationID uint64, title string) {
			_ = ws.Send("aiConversationTitle", map[string]any{
				"conversationID": strconv.FormatUint(conversationID, 10),
				"title":          title,
			}, userID)
		})
	}

	DefaultAgenticRuntime.SetRecorder(DefaultAgent)
	DefaultAgenticRuntime.SetUsageRecorder(DefaultLlmUsage)
	DefaultAgenticRuntime.SetEnforcements(DefaultProjectRuntimeEnforcement)
	DefaultAgenticRuntime.SetRunAccess(DefaultAccessControl)
	DefaultAgenticRuntime.SetCallers(runtimeCallers{store: s})
	DefaultAgenticRuntime.SetClassifier(runtimeEnforcementClassifier{store: s})

	// Always-on built-in guard
	DefaultAgenticRuntime.SetBuiltinGuard(agenticGuard.NewBuiltinGuard())

	// Wire guard provider if an LlmProvider with guard config exists
	if guardProvider, guardKey, err := findGuardProvider(ctx, s, log); err != nil {
		log.Error("failed to find guard provider", zap.Error(err))
	} else if guardProvider != nil {
		DefaultAgenticRuntime.SetProviderGuard(agenticGuard.NewLlamaGuard(guardProvider, guardKey))
		log.Info("guard provider configured", zap.String("provider", guardProvider.Handle))
	} else {
		log.Info("no guard provider configured")
	}

	// Wire preview service deps now that runtime + agent + conv are constructed.
	DefaultChatbotPreview.WithDeps(DefaultAgenticRuntime, DefaultAgent, DefaultAiConversation, DefaultStore)
	DefaultChatbotSession.WithDeps(DefaultObsBus, DefaultAgenticRuntime, DefaultAgent, DefaultAiConversation)
	DefaultChat.WithAssistant(DefaultAgenticRuntime)

	DefaultApigwRoute = Route()
	DefaultApigwProfiler = Profiler()
	DefaultApigwFilter = Filter()
	DefaultSMTPChecker = SmtpConfigurationChecker(CurrentSettings, DefaultRenderer, DefaultAccessControl, c.Auth)
	DefaultExpression = Expression()
	catalogClient := appstore.New(c.Appstore.URL, c.Appstore.APIKey)
	if catalogClient != nil {
		DefaultLogger.Info("appstore catalog enabled", zap.String("url", c.Appstore.URL))
	} else {
		DefaultLogger.Info("appstore catalog disabled (APPSTORE_URL not set)")
	}
	DefaultConnection = Connection().WithCatalog(catalogClient)
	DefaultConfiguredConnection = ConfiguredConnectionSvc().WithDalConnection(DefaultDalConnection)

	DefaultConnection.WithConfiguredConnection(DefaultConfiguredConnection)
	DefaultProject.services.connectors = DefaultConnection

	// Register automation functions from the stored connector definitions, then
	// flag any that the catalog has since updated — applied only on user request,
	// never automatically.
	DefaultConfiguredConnection.RegisterAllOperations(ctx)
	DefaultConnection.CheckCatalogUpdates(ctx)

	// Load delegated OAuth2 credentials (refresh tokens) from durable storage
	DefaultConfiguredConnection.LoadOAuth2Credentials(ctx)

	// Start background Google resource discovery refresh (every 1 hour)
	DefaultConfiguredConnection.StartDiscoveryRefreshLoop(ctx, time.Hour)

	// Run the declarative connector poll engine so pull-only connectors (e.g.
	// Gmail) deliver their trigger events
	DefaultConfiguredConnection.StartConnectorPollLoop(ctx, time.Minute)

	// Periodically re-flag connectors whose catalog definition has changed
	DefaultConnection.StartCatalogCheckLoop(ctx, 15*time.Minute)

	if err = initRoles(ctx, log.Named("rbac.roles"), c.RBAC, eventbus.Service(), rbac.Global()); err != nil {
		return err
	}

	// The shipped agents, once the roles they are granted to exist. A failure
	// leaves @Human running without them rather than not running.
	if err := systemagents.Provision(ctx, s, rbac.Global(), internalAuth.AuthenticatedRoles().IDs()); err != nil {
		log.Error("could not provision system agents", zap.Error(err))
	}

	rbac.Global().SetUserResolver(rbacUserResolver(ctx, log, s))

	automationService.DefaultUser = DefaultUser

	automationService.Registry().AddTypes(
		automation.User{},
		automation.Role{},
		automation.Agent{},
		automation.AgentMeta{},
		automation.Template{},
		automation.RenderOptions{},
		automation.RenderedDocument{},
		automation.RbacResource{},
		automation.Reminder{},
	)

	automation.UsersHandler(
		automationService.Registry(),
		DefaultUser,
		DefaultRole,
	)

	automation.NgUsersHandler(
		automationService.ConstructLibrary(),
		automationService.Registry(),
		DefaultUser,
		DefaultRole,
	)

	automation.TemplatesHandler(
		automationService.Registry(),
		DefaultRenderer,
	)

	automation.NgTemplatesHandler(
		automationService.ConstructLibrary(),
		automationService.Registry(),
		DefaultRenderer,
		emailAttachmentOpener{svc: DefaultAttachment},
	)

	automation.RolesHandler(
		automationService.Registry(),
		DefaultRole,
		DefaultUser,
	)

	automation.RemindersHandler(
		automationService.Registry(),
		DefaultReminder,
	)

	automation.NgRemindersHandler(
		automationService.ConstructLibrary(),
		automationService.Registry(),
		DefaultReminder,
	)

	automation.RbacHandler(
		automationService.Registry(),
		rbac.Global(),
		DefaultUser,
		DefaultRole,
	)

	// Register notification handler
	automation.NotificationHandler(
		automationService.Registry(),
		DefaultNotification,
		DefaultUser,
		log,
	)

	automation.AgentHandler(
		automationService.Registry(),
		DefaultAgenticRuntime,
		DefaultAgent,
	)

	automation.NgAgentHandler(
		automationService.ConstructLibrary(),
		automationService.Registry(),
		DefaultAgenticRuntime,
		DefaultAiConversation,
	)

	automation.NgNotificationHandler(
		automationService.ConstructLibrary(),
		automationService.Registry(),
		DefaultNotification,
		DefaultUser,
		log,
	)

	// ValuestoreHandler isn't (yet) a system thing but this initialization resides
	// here just so we can easily register it

	automation.ValuestoreHandler(
		automationService.Registry(),
		valuestore.Global(),
	)

	if c.ActionLog.WorkflowFunctionsEnabled {
		// register action-log functions & types only when enabled
		automation.ActionlogHandler(
			automationService.Registry(),
			DefaultActionlog,
		)

		automationService.Registry().AddTypes(
			automation.Action{},
		)
	}

	// Reload DAL connections
	err = DefaultDalConnection.ReloadConnections(ctx)
	if err != nil {
		return
	}

	return
}

func Watchers(ctx context.Context) {
	DefaultReminder.Watch(ctx)
	DefaultProjectRequest.WatchSLA(ctx)
	DefaultCorredorScript.Watch(ctx)
	DefaultMonitoringEvaluator.Start(ctx)
	DefaultNotification.WatchMentionEmails(ctx)
}

func Activate(ctx context.Context) (err error) {
	// Run initial update of current settings
	err = DefaultSettings.UpdateCurrent(ctx)
	if err != nil {
		return
	}

	err = DefaultUserGroup.Activate(ctx)
	if err != nil {
		return
	}

	return DefaultKnowledge.StopUnfinishedReads(ctx)
}

// isGeneric returns true if given error is generic
func isGeneric(err error) bool {
	g, ok := err.(interface{ IsGeneric() bool })
	return ok && g != nil && g.IsGeneric()
}

// unwrapGeneric unwraps error if error is generic (and wrapped)
func unwrapGeneric(err error) error {
	for {
		if isGeneric(err) {
			err = errors.Unwrap(err)
			continue
		}

		return err
	}
}

// Data is stale when new date does not match updatedAt or createdAt (before first update)
//
// @todo This is the same as in compose.service; do we want to make an util thing?
func isStale(new *time.Time, updatedAt *time.Time, createdAt time.Time) bool {
	if new == nil {
		// Change to true for stale-data-check
		return false
	}

	if updatedAt != nil {
		return !sameMilli(*new, *updatedAt)
	}

	return !sameMilli(*new, createdAt)
}

// sameMilli compares two stamps to the millisecond: a stored time carries
// microseconds, the stamp a browser echoes back only milliseconds.
func sameMilli(a, b time.Time) bool {
	return a.Truncate(time.Millisecond).Equal(b.Truncate(time.Millisecond))
}

func dartSassTranspiler(log *zap.Logger) *godartsass.Transpiler {
	transpiler, err := godartsass.Start(godartsass.Options{
		DartSassEmbeddedFilename: "sass",
	})

	if err != nil {
		log.Warn("dart sass is not installed in your system", zap.Error(err))
		return nil
	}

	return transpiler
}

func initializeCredentialRegistry(s store.Storer, log *zap.Logger) error {
	reg, err := cred_registry.New(s, log)
	if err != nil {
		return err
	}

	cred_registry.SetDefault(reg)
	log.Info("credential registry initialized")
	return nil
}

// findGuardProvider returns the LlmProvider the guard calls (see pickGuardProvider)
// and its API key, or nil if no guard provider is configured.
func findGuardProvider(ctx context.Context, s store.Storer, log *zap.Logger) (*types.LlmProvider, string, error) {
	set, _, err := store.SearchLlmProviders(ctx, s, types.LlmProviderFilter{})
	if err != nil {
		return nil, "", err
	}

	p, ignored := pickGuardProvider(set)
	for _, i := range ignored {
		log.Warn("guard config ignored on LLM provider; another provider is the guard",
			zap.String("provider", i.Handle))
	}
	if p == nil {
		return nil, "", nil
	}

	apiKey := ""
	if p.CredentialID != 0 {
		cred, err := store.LookupCredentialByID(ctx, s, p.CredentialID)
		if err == nil && cred != nil {
			apiKey = string(cred.Credentials)
		}
	}
	return p, apiKey, nil
}

// pickGuardProvider chooses among the providers with an enabled "llama-guard"
// guard config. The guard posts to the chosen provider's promptURL, so one
// whose own model is the guard model (a dedicated guard endpoint) wins over a
// chat provider that merely carries the config; otherwise the first one does.
// The rest are returned as ignored.
func pickGuardProvider(set types.LlmProviderSet) (*types.LlmProvider, types.LlmProviderSet) {
	var candidates types.LlmProviderSet
	for _, p := range set {
		if p.Config.Guard != nil && p.Config.Guard.Enabled && p.Config.Guard.Provider == "llama-guard" {
			candidates = append(candidates, p)
		}
	}
	if len(candidates) == 0 {
		return nil, nil
	}

	chosen := 0
	for i, p := range candidates {
		if p.IsDedicatedGuard() {
			chosen = i
			break
		}
	}

	ignored := append(types.LlmProviderSet{}, candidates[:chosen]...)
	return candidates[chosen], append(ignored, candidates[chosen+1:]...)
}
