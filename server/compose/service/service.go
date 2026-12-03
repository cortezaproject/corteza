package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	baseAutomation "github.com/crusttech/human/server/automation/automation"
	automationService "github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/compose/automation"
	"github.com/crusttech/human/server/compose/types"
	discoveryService "github.com/crusttech/human/server/discovery/service"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/healthcheck"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/objstore"
	"github.com/crusttech/human/server/pkg/objstore/minio"
	"github.com/crusttech/human/server/pkg/objstore/plain"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	systemAutomation "github.com/crusttech/human/server/system/automation"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	userFinder interface {
		FindByID(context.Context, uint64) (*systemTypes.User, error)
	}

	schemaAltManager interface {
		ModelAlterations(context.Context, *dal.Model) (out []*dal.Alteration, err error)
		SetAlterations(ctx context.Context, s store.Storer, m *dal.Model, stale []*dal.Alteration, set ...*dal.Alteration) (err error)
	}

	Config struct {
		ActionLog        options.ActionLogOpt
		ActionlogStore   store.Storer
		Discovery        options.DiscoveryOpt
		Storage          options.ObjectStoreOpt
		Limit            options.LimitOpt
		UserFinder       userFinder
		SchemaAltManager schemaAltManager
	}

	eventDispatcher interface {
		WaitFor(ctx context.Context, ev eventbus.Event) (err error)
		WaitForEach(ctx context.Context, ev eventbus.Event) error
		Dispatch(ctx context.Context, ev eventbus.Event)
	}
)

var (
	DefaultObjectStore objstore.Store

	// DefaultStore is an interface to storage backend(s)
	// ng (next-gen) is a temporary prefix
	// so that we can differentiate between it and the file-only store
	DefaultStore store.Storer

	DefaultLogger *zap.Logger

	DefaultActionlog actionlog.Recorder

	// DefaultAccessControl Access control checking
	DefaultAccessControl *accessControl

	DefaultNamespace           NamespaceService
	DefaultImportSession       ImportSessionService
	DefaultRecord              *record
	DefaultModule              ModuleService
	DefaultChart               *chart
	DefaultPage                *page
	DefaultPageLayout          *pageLayout
	DefaultAttachment          AttachmentService
	DefaultNotification        *notification
	DefaultResourceTranslation ResourceTranslationsManagerService

	// DefaultScriptTester test-runs a Script step's source as a dry run
	DefaultScriptTester automation.ScriptTester

	// wrapper around time.Now() that will aid service testing
	now = func() *time.Time {
		c := time.Now().Round(time.Second)
		return &c
	}

	// wrapper around time.Now() that will aid service testing
	nowUTC = func() *time.Time {
		c := time.Now().Round(time.Second).UTC()
		return &c
	}

	// wrapper around nextID that will aid service testing
	nextID = func() uint64 {
		return id.Next()
	}
)

// Initialize compose-only services
func Initialize(ctx context.Context, log *zap.Logger, s store.Storer, c Config) (err error) {
	var (
		hcd = healthcheck.Defaults()
	)

	DefaultStore = cachingStore{Storer: s}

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

	// Activity log for compose resources
	{
		l := log
		if !c.Discovery.Debug {
			l = zap.NewNop()
		}

		DefaultResourceActivity := discoveryService.ResourceActivity(l, c.Discovery, DefaultStore, eventbus.Service())
		err = DefaultResourceActivity.InitResourceActivityLog(ctx, []string{
			(types.Namespace{}).LabelResourceKind(),
			(types.Module{}).LabelResourceKind(),
			"compose:record",
		})
		if err != nil {
			return err
		}
	}

	DefaultAccessControl = AccessControl(s)
	DefaultResourceTranslation = ResourceTranslationsManager(locale.Global())

	if DefaultObjectStore == nil {
		var (
			opt    = c.Storage
			bucket string
		)
		const svcPath = "compose"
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

		hcd.Add(objstore.Healthcheck(DefaultObjectStore), "ObjectStore/Compose")

		if err != nil {
			return err
		}
	}

	DefaultNamespace = Namespace()
	DefaultModule = Module(c.SchemaAltManager)

	DefaultImportSession = ImportSession()
	DefaultRecord = Record(RecordOptions{LimitRecords: c.Limit.RecordCountPerModule})
	DefaultPage = Page()
	DefaultPageLayout = PageLayout()
	DefaultChart = Chart()
	DefaultNotification = Notification(c.UserFinder)
	DefaultAttachment = Attachment(DefaultObjectStore, dal.Service())

	RegisterIteratorProviders()
	registerWeblinks()

	automationService.Registry().AddTypes(
		automation.ComposeNamespace{},
		automation.ComposeModule{},
		automation.ComposePage{},
		automation.ComposeRecord{},
		automation.ComposeRecordValues{},
		automation.Attachment{},
	)

	automation.NgRecordsHandler(
		automationService.ConstructLibrary(),
		automationService.Registry(),
		DefaultNamespace,
		DefaultModule,
		DefaultRecord,
		DefaultAttachment,
	)

	automation.NgAttachmentHandler(
		automationService.ConstructLibrary(),
		automationService.Registry(),
		DefaultAttachment,
		automationAttachmentCreator{compose: DefaultAttachment, system: systemService.DefaultAttachment},
		DefaultRecord,
	)

	// Teach the email steps to read compose attachments (what Create Attachment
	// outputs), falling back to system attachments for files uploaded straight
	// into Send Email. Overrides the system-only opener wired at system boot.
	emailOpener := composeEmailAttachmentOpener{compose: DefaultAttachment, system: systemService.DefaultAttachment}
	baseAutomation.SetAttachmentOpener(emailOpener)
	systemAutomation.SetAttachmentOpener(emailOpener)

	// Connector operations keep the files they receive as compose attachments
	// and send compose or system ones.
	systemService.SetConnectorFiles(connectorFileStore{compose: DefaultAttachment, system: systemService.DefaultAttachment, types: automationService.Registry()})

	automation.RecordsHandler(
		automationService.Registry(),
		DefaultNamespace,
		DefaultModule,
		DefaultRecord,
	)

	automation.NgRecordsHandler(
		automationService.ConstructLibrary(),
		automationService.Registry(),
		DefaultNamespace,
		DefaultModule,
		DefaultRecord,
		DefaultAttachment,
	)

	automation.ModulesHandler(
		automationService.Registry(),
		DefaultNamespace,
		DefaultModule,
	)

	automation.NamespacesHandler(
		automationService.Registry(),
		DefaultNamespace,
	)

	automation.AttachmentHandler(
		automationService.Registry(),
		DefaultAttachment,
	)

	automation.NotificationHandler(
		automationService.Registry(),
		systemService.DefaultNotification,
		systemService.DefaultUser,
		DefaultNamespace,
		DefaultModule,
		log,
	)

	automation.NgNotificationHandler(
		automationService.ConstructLibrary(),
		automationService.Registry(),
		systemService.DefaultNotification,
		systemService.DefaultUser,
		DefaultNamespace,
		DefaultModule,
		log,
	)

	DefaultScriptTester = automation.NgScriptHandler(
		automationService.ConstructLibrary(),
		DefaultNamespace,
		DefaultModule,
		DefaultRecord,
		systemService.DefaultNotification,
		systemService.DefaultUser,
		func(ctx context.Context, projectID uint64) (*systemTypes.Project, error) {
			return store.LookupProjectByID(ctx, DefaultStore, projectID)
		},
	)

	return nil
}

func Activate(ctx context.Context) (err error) {
	err = DefaultModule.ReloadDALModels(ctx)
	if err != nil {
		return err
	}

	return
}

func Watchers(ctx context.Context) {
	//
}

func RegisterIteratorProviders() {
	// Register resource finders on iterator
	corredor.Service().RegisterIteratorProvider(
		"compose:record",
		func(ctx context.Context, f map[string]string, h eventbus.HandlerFn, action string) (err error) {
			rf := types.RecordFilter{Query: f["query"]}
			rf.Sort.Set(f["sort"])

			var limit uint
			if lString, has := f["limit"]; has {
				if limit64, err := strconv.ParseUint(lString, 10, 32); err != nil {
					return fmt.Errorf("cannot parse iterator limit param: %w", err)
				} else {
					// We specify the bit size during parsing, so this is fine
					limit = uint(limit64)
				}
			}

			page := f["page"]
			rf.Paging, err = filter.NewPaging(uint(limit), page)
			if err != nil {
				return err
			}

			if nsLookup, has := f["namespace"]; !has {
				return fmt.Errorf("namespace for record iteration filter not defined")
			} else if ns, err := DefaultNamespace.FindByAny(ctx, nsLookup); err != nil {
				return err
			} else {
				rf.NamespaceID = ns.ID
			}

			if mLookup, has := f["module"]; !has {
				return fmt.Errorf("module for record iteration filter not defined")
			} else if m, err := DefaultModule.FindByAny(ctx, rf.NamespaceID, mLookup); err != nil {
				return err
			} else {
				rf.ModuleID = m.ID
			}

			return DefaultRecord.Iterator(ctx, rf, h, action)
		},
	)
}

// Data is stale when new date does not match updatedAt or createdAt (before first update)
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

// trim1st removes 1st param and returns only error
func trim1st(_ interface{}, err error) error {
	return err
}
