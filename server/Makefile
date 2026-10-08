.PHONY: dev build help qa critic vet codegen provision webapp docs-reference

include Makefile.inc

BUILD_FLAVOUR         ?= human
DOCS_DIR              ?= $(ROOT_DIR)/../docs
BUILD_TIME            ?= $(shell date +%FT%T%z)
BUILD_VERSION         ?= $(shell git describe --tags --abbrev=0)
BUILD_ARCH            ?= $(shell $(GO) env GOARCH)
BUILD_OS              ?= $(shell $(GO) env GOOS)
BUILD_OS_is_windows    = $(filter windows,$(BUILD_OS))
BUILD_DEST_DIR        ?= build
BUILD_NAME             = $(BUILD_FLAVOUR)-server-$(BUILD_VERSION)-$(BUILD_OS)-$(BUILD_ARCH)
BUILD_BIN_NAME         = $(BUILD_NAME)$(if $(BUILD_OS_is_windows),.exe,)

RELEASE_BASEDIR        = $(BUILD_DEST_DIR)/pkg/$(BUILD_FLAVOUR)-server
RELEASE_NAME           = $(BUILD_NAME).tar.gz
RELEASE_EXTRA_FILES   ?= LICENSE DCO .env.example
RELEASE_PKEY          ?= .upload-rsa

LDFLAGS_VERSION        = -X github.com/crusttech/human/server/pkg/version.Version=$(BUILD_VERSION)
LDFLAGS_EXTRA         ?=
LDFLAGS                = -ldflags "$(LDFLAGS_VERSION) $(LDFLAGS_EXTRA)"

# Run go test cmd with flags, eg:
# $> make test.integration TEST_FLAGS="-v"
# $> make test.integration TEST_FLAGS="-v -run SpecialTest"
TEST_FLAGS ?=

COVER_MODE    ?= count
COVER_PROFILE ?= .cover.out
COVER_FLAGS   ?= -covermode=$(COVER_MODE)  -coverprofile=$(COVER_PROFILE)

# Cover package maps for tests tasks
COVER_PKGS_system      = ./system/...
COVER_PKGS_compose     = ./compose/...
COVER_PKGS_federation  = ./federation/...
COVER_PKGS_automation  = ./automation/...
COVER_PKGS_pkg         = ./pkg/...
COVER_PKGS_all         = $(COVER_PKGS_pkg),$(COVER_PKGS_system),$(COVER_PKGS_compose),$(COVER_PKGS_federation),$(COVER_PKGS_automation)
COVER_PKGS_integration = $(COVER_PKGS_all)

TEST_SUITE_app         = ./app/...
TEST_SUITE_pkg         = ./pkg/...
TEST_SUITE_services    = ./compose/... ./system/... ./federation/... ./auth/... ./automation/...
# Structural assertions over the MCP registry, including the TOOLS.md golden
# file. They live under tests/ because they must import every handler package
# and so cannot sit inside one, but they need no database and belong in the
# suite an author actually runs: the matrix went stale for two commits while
# the only check on it sat in the integration suite.
TEST_SUITE_structure   = ./tests/mcp/...
TEST_SUITE_unit        = $(TEST_SUITE_pkg) $(TEST_SUITE_app) $(TEST_SUITE_services) $(TEST_SUITE_structure)
TEST_SUITE_integration = ./tests/...
TEST_SUITE_store       = ./store/tests/...
TEST_SUITE_all         = $(TEST_SUITE_unit) $(TEST_SUITE_integration) $(TEST_SUITE_store)

# Dev Support apps settings
DEV_MINIO_PORT        ?= 9000
DEV_MAILHOG_SMTP_ADDR ?= 1025
DEV_MAILHOG_HTTP_ADDR ?= 8025

# The dev server the watcher builds and runs. Absolute, because it is also how
# every tool that asks "is this checkout's server running my code" finds the
# process: two checkouts on one machine run binaries of the same name.
DEV_BIN       ?= $(CURDIR)/build/dev-bin
DEV_WATCHER   ?= build/devwatch

DEV_HUMAN_ENV_FILE ?= .env
DEV_HUMAN_BIN_ARGS ?= --env-file $(DEV_HUMAN_ENV_FILE)

DOCKER                ?= docker

help:
	@echo ""
	@echo " Usage: make [target]"
	@echo ""
	@echo " - build             build all apps"
	@echo " - build.<app>       build a specific app"
	@echo " - vet               run go vet on all code"
	@echo " - critic            run go critic on all code"
	@echo " - test.all          run all tests"
	@echo " - test.unit         run all unit tests"
	@echo " - test.integration  run all integration tests"
	@echo ""
	@echo " See tests/README.md for more info on running tests"
	@echo ""

########################################################################################################################
# Building & packing

build: $(BUILD_DEST_DIR)/$(BUILD_BIN_NAME)

$(BUILD_DEST_DIR)/$(BUILD_BIN_NAME):
		GOOS=$(BUILD_OS) GOARCH=$(BUILD_ARCH) $(GO) build $(LDFLAGS) -o $@ cmd/human/main.go

release: build $(BUILD_DEST_DIR)/$(RELEASE_NAME)

$(BUILD_DEST_DIR)/$(RELEASE_NAME):
	@ mkdir -p $(RELEASE_BASEDIR) $(RELEASE_BASEDIR)/bin
	@ cp $(RELEASE_EXTRA_FILES) $(RELEASE_BASEDIR)/
	@ cp -r provision $(RELEASE_BASEDIR)
	@ rm -f $(RELEASE_BASEDIR)/provision/README.adoc $(RELEASE_BASEDIR)/provision/update.sh
	@ cp $(BUILD_DEST_DIR)/$(BUILD_BIN_NAME) $(RELEASE_BASEDIR)/bin/$(BUILD_FLAVOUR)-server
	tar -C $(dir $(RELEASE_BASEDIR)) -czf $(BUILD_DEST_DIR)/$(RELEASE_NAME) $(notdir $(RELEASE_BASEDIR))

release-clean:
	rm -rf $(BUILD_DEST_DIR)/$(BUILD_BIN_NAME)
	rm -rf $(BUILD_DEST_DIR)/$(RELEASE_NAME)

upload: $(RELEASE_PKEY)
	@ echo "put $(BUILD_DEST_DIR)/*.tar.gz" | sftp -q -o "StrictHostKeyChecking no" -i $(RELEASE_PKEY) $(RELEASE_SFTP_URI)
	@ rm -f $(RELEASE_PKEY)

$(RELEASE_PKEY):
	@ echo $(RELEASE_SFTP_KEY) | base64 -d > $@
	@ chmod 0400 $@

########################################################################################################################
# Development

# Dev only — output is teed to build/dev.log so agents/tools can read server
# errors (dev/agent/logs.sh). Production runs the binary directly (serve-api)
# and is unaffected.
#
# tee -a, not tee: running this while a watcher is already up is refused by the
# watcher's own lock, and plain tee would truncate the running server's log on
# its way out, throwing away the history someone was in the middle of reading.
# Readers tail it (logs.sh -n), so appending across restarts costs nothing.
watch:
	@ $(GO) build -o $(DEV_WATCHER) ./cmd/devwatch
	$(DEV_WATCHER) -root $(CURDIR) -build ./cmd/human -bin $(DEV_BIN) -- $(DEV_HUMAN_BIN_ARGS) serve 2>&1 | tee -a build/dev.log

dev: watch # Alias for watch

realize: watch # BC

mailhog.up:
	$(DOCKER) run --rm --publish $(DEV_MAILHOG_HTTP_ADDR):8025 --publish $(DEV_MAILHOG_SMTP_ADDR):1025 mailhog/mailhog

minio.up:
	# Runs temp minio server
	# No volume mounts because we do not want the data to persist
	$(DOCKER) run --rm --publish $(DEV_MINIO_PORT):9000 --env-file .env minio/minio server /data

# Development helper - reruns test when files change
#
# make watch.test.unit
# make watch.test.pkg
# make watch.test.all
# make watch.test.pkg TEST_FLAGS="-v"
watch.test.%: $(FSWATCH)
	( make test.$* || exit 0 ) && ( $(FSWATCH) -o . | xargs -n1 -I{} make test.$* )

watch.test: watch.test.unit

# See codegen/README.md for details
codegen:
	@ make -C codegen all

cue.fmt: $(CUE)
	$(CUE) fmt -v codegen/*.cue
	$(CUE) fmt -v codegen/schema/*.cue

	$(CUE) fmt -v app/*.cue
	$(CUE) fmt -v app/options/*.cue

	$(CUE) fmt system/*.cue
	$(CUE) fmt compose/*.cue
	$(CUE) fmt automation/*.cue
	$(CUE) fmt federation/*.cue

# Regenerate the docs/reference pages that are held to the code by tests
# Every step runs even when an earlier one fails, so one flaky step does not
# leave the later references stale; the target still fails at the end.
docs-reference:
	@status=0; \
	HUMAN_UPDATE_DOCS=1 go test ./tests/mcp/ -run TestToolReferenceIsCurrent -count=1 || status=1; \
	HUMAN_UPDATE_DOCS=1 go test ./tests/automation/ -run TestDocsCatalog -count=1 || status=1; \
	HUMAN_UPDATE_DOCS=1 go test ./tests/schemas/ -run TestSchemasAreCurrent -count=1 || status=1; \
	exit $$status

codegen-legacy: $(CODEGEN)
	@ $(CODEGEN) -v -d $(DOCS_DIR)

watch.codegen-legacy: $(CODEGEN)
	@ $(CODEGEN) -w -v -d $(DOCS_DIR)

clean.codegen-legacy:
	rm -f $(CODEGEN)

provision:
	$(MAKE) --directory=provision clean all

webapp:
	@ $(MAKE) --directory=webapp

vendors.check: $(MODOUTDATED)
	$(GO) list -mod=mod -u -m -json all | $(MODOUTDATED) -update -direct

#######################################################################################################################
# Quality Assurance

# Adds -coverprofile flag to test flags
# and executes test.cover... task
test.coverprofile.%:
	@ TEST_FLAGS="$(TEST_FLAGS) -coverprofile=$(COVER_PROFILE)" make test.cover.$*

# Adds -coverpkg flag
test.cover.%:
	@ TEST_FLAGS="$(TEST_FLAGS) -coverpkg=$(COVER_PKGS_$*)" make test.$*

# Runs integration tests
test.integration: $(GOTEST)
	$(GOTEST) $(TEST_FLAGS) $(TEST_SUITE_integration)

# Runs one suite from integration tests
test.integration.%: $(GOTEST)
	$(GOTEST) $(TEST_FLAGS) ./tests/$*/...

# Runs federation between two server processes it builds and starts
test.federation-e2e: $(GOTEST)
	HUMAN_FEDERATION_E2E=1 $(GOTEST) $(TEST_FLAGS) -count=1 ./tests/federation_e2e/...

# Runs store tests
test.store: $(GOTEST)
	$(GOTEST) $(TEST_FLAGS) $(TEST_SUITE_store)

# Runs ALL tests
test.all: $(GOTEST)
	$(GOTEST) $(TEST_FLAGS) $(TEST_SUITE_all)

# Unit testing testing, system or compose
test.unit.%: $(GOTEST)
	$(GOTEST) $(TEST_FLAGS) ./$*/...

# Runs ALL tests
test.unit: $(GOTEST)
	$(GOTEST) $(TEST_FLAGS) $(TEST_SUITE_unit)

# Testing pkg
test.pkg: $(GOTEST)
	$(GOTEST) $(TEST_FLAGS) $(TEST_SUITE_pkg)

# Test defaults to test.unit
test: test.unit

vet:
	$(GO) vet ./...

critic: $(GOCRITIC)
	$(GOCRITIC) check -disable='commentFormatting,captLocal' ./...

staticcheck: $(STATICCHECK)
	$(STATICCHECK) ./pkg/... ./system/... ./compose/... ./automation/...

qa: vet critic test

mocks: $(MOCKGEN)
	$(MOCKGEN) -package mail -source pkg/mail/mail.go -destination pkg/mail/mail_mock_test.go


########################################################################################################################
# Toolset

# @todo this will most likely need some special care for other platforms
$(FSWATCH):
	ifeq ($(UNAME_S),Darwin)
		brew install fswatch
	endif

# https://grpc.io/docs/protoc-installation/
# @todo $ apt install -y protobuf-compiler
$(PROTOC):
	ifeq ($(UNAME_S),Darwin)
		brew install protobuf
	endif

#
