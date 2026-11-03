package main

import (
	// The IANA timezone database, built in: the image ships no
	// /usr/share/zoneinfo, and timezone-aware exports, templates and database
	// connections need it.
	_ "time/tzdata"

	"github.com/crusttech/human/server/app"
	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/pkg/logger"
)

func main() {
	// Initialize logger before any other action
	logger.Init()

	cli.HandleError(app.New().Execute())
}
