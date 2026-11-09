GO         = go
GOINSTALL  = $(GO) install
GOFLAGS   ?= -trimpath
GOPATH    ?= $(HOME)/go
ROOT_DIR   = $(shell dirname $(realpath $(lastword $(MAKEFILE_LIST))))


CGO_ENABLED = 1

export GOFLAGS
export CGO_ENABLED

########################################################################################################################
# Tool bins
GOCRITIC      = $(GOPATH)/bin/gocritic
MOCKGEN       = $(GOPATH)/bin/mockgen
GOTEST        = $(GOPATH)/bin/gotest
STATICCHECK   = $(GOPATH)/bin/staticcheck
PROTOGEN      = $(GOPATH)/bin/protoc-gen-go
PROTOGEN_GRPC = $(GOPATH)/bin/protoc-gen-go-grpc
MODOUTDATED   = $(GOPATH)/bin/go-mod-outdated
CUE           = $(GOPATH)/bin/cue
CODEGEN       = $(GOPATH)/bin/human-codegen
JSONTPLEXEC   = $(GOPATH)/bin/human-json-tpl-exec

PROTOC      = /usr/local/bin/protoc
FSWATCH     = /usr/local/bin/fswatch

# fswatch is intentionally left out...
BINS         = $(GOCRITIC) $(MOCKGEN) $(GOTEST) $(STATICCHECK) $(PROTOGEN)

# @Human's tools
HUMAN_BINS = $(CODEGEN) $(JSONTPLEXEC)


########################################################################################################################
# Go Toolset
$(GOCRITIC):
	$(GOINSTALL) github.com/go-critic/go-critic/cmd/gocritic@latest

$(MOCKGEN):
	$(GOINSTALL) github.com/golang/mock/mockgen@latest

$(STATICCHECK):
	$(GOINSTALL) honnef.co/go/tools/cmd/staticcheck@latest

$(PROTOGEN):
	$(GOINSTALL) github.com/golang/protobuf/protoc-gen-go@latest

$(PROTOGEN_GRPC):
	$(GOINSTALL) google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

$(GOTEST):
	$(GOINSTALL) github.com/rakyll/gotest@latest

$(MODOUTDATED):
	$(GOINSTALL) github.com/psampaz/go-mod-outdated@latest

$(CUE):
	$(GOINSTALL) cuelang.org/go/cmd/cue@v0.4.2

# Rebuilt whenever its sources move: the templates in pkg/codegen/assets read
# fields of the structs beside them, so an older binary fails or skips output.
$(CODEGEN): $(ROOT_DIR)/cmd/codegen/main.go $(filter-out %_test.go,$(wildcard $(ROOT_DIR)/pkg/codegen/*.go))
	$(GO) build -o $@ $(ROOT_DIR)/cmd/codegen/main.go

$(JSONTPLEXEC):
	$(GO) build -o $@ $(ROOT_DIR)/codegen/tool

clean-tools:
	rm -f $(BINS)

clean-human-tools:
	rm -f $(HUMAN_BINS)

########################################################################################################################

COLOUR_GREEN=\033[0;32m
COLOUR_YELLOW=\033[0;33m
COLOUR_RED=\033[0;31m
COLOUR_BLUE=\033[0;34m
COLOUR_END=\033[0m

#
