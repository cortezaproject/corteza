package agentic

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	cmpService "github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
)

var filterVariable = regexp.MustCompile(`\$\{([^}]*)\}`)

// callerFilter puts the caller into a record filter: ${userID} becomes their
// user ID and ${user.email} their email, as a chart's filter on a page does,
// so "my records" can be asked for without knowing who is asking. A variable
// written bare becomes a quoted literal, which is how an ID or an email is
// compared, a path through a reference included; inside quotes it is the text.
func callerFilter(ctx context.Context, query string) (string, error) {
	if !strings.Contains(query, "${") {
		return query, nil
	}

	userID := auth.GetIdentityFromContext(ctx).Identity()
	email := ""

	var (
		unknown []string
		quoted  = cmpService.LiteralRanges(query)
		out     strings.Builder
		last    int
	)
	for _, loc := range filterVariable.FindAllStringSubmatchIndex(query, -1) {
		var value string
		switch name := strings.TrimSpace(query[loc[2]:loc[3]]); name {
		case "userID":
			value = strconv.FormatUint(userID, 10)
		case "user.email":
			if email == "" && userID != 0 && sysService.DefaultStore != nil {
				if u, err := store.LookupUserByID(ctx, sysService.DefaultStore, userID); err == nil {
					email = u.Email
				}
			}
			value = email
		default:
			unknown = append(unknown, query[loc[0]:loc[1]])
			continue
		}

		out.WriteString(query[last:loc[0]])
		if cmpService.InRanges(quoted, loc[0]) {
			out.WriteString(value)
		} else {
			out.WriteString("'" + strings.ReplaceAll(value, "'", "\\'") + "'")
		}
		last = loc[1]
	}
	out.WriteString(query[last:])

	if len(unknown) > 0 {
		return "", toolkit.WithCode(
			fmt.Errorf("%s is not a variable a record filter knows; it takes ${userID} and ${user.email}, the user asking", strings.Join(unknown, ", ")),
			toolkit.CodeInvalidArgument, "",
		)
	}
	if userID == 0 {
		return "", toolkit.WithCode(fmt.Errorf("${userID} needs a signed-in user"), toolkit.CodeUnauthenticated, "")
	}
	return out.String(), nil
}
