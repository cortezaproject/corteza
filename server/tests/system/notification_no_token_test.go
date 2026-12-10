package system

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/steinfletcher/apitest"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
)

// apiNoToken calls the API without an Authorization header.
func (h helper) apiNoToken() *apitest.APITest {
	InitTestApp()
	return apitest.New().Handler(r).Intercept(func(req *http.Request) {
		req.Header.Set("Accept", "application/json")
	})
}

func TestNotificationNoTokenRefused(t *testing.T) {
	h := newHelper(t)
	h.clearNotifications()

	other := h.makeNotificationByUserID(id.Next())
	read := h.notification(id.Next(), other.Kind, false)
	now := time.Now()
	read.ReadAt = &now
	h.noError(store.UpdateNotification(context.Background(), service.DefaultStore, read))

	h.apiNoToken().Get("/notification/").Expect(t).Status(http.StatusUnauthorized).End()
	h.apiNoToken().Patch("/notification/all/read").Expect(t).Status(http.StatusUnauthorized).End()
	h.apiNoToken().Patch("/notification/all/unread").Expect(t).Status(http.StatusUnauthorized).End()

	h.a.Nil(h.lookupNotificationByID(other.ID).ReadAt)
	h.a.NotNil(h.lookupNotificationByID(read.ID).ReadAt)
}

func TestNotificationMarkAllLeavesOthers(t *testing.T) {
	h := newHelper(t)
	h.clearNotifications()

	mine := h.makeNotification()
	other := h.makeNotificationByUserID(id.Next())

	h.apiInit().
		Patch("/notification/all/read").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		End()

	h.a.NotNil(h.lookupNotificationByID(mine.ID).ReadAt)
	h.a.Nil(h.lookupNotificationByID(other.ID).ReadAt)
}

func TestConfigurationNoTokenRefused(t *testing.T) {
	h := newHelper(t)

	for _, path := range []string{"/settings/encryption", "/settings/current", "/mcp/tools"} {
		h.apiNoToken().Get(path).Expect(t).Status(http.StatusUnauthorized).End()
	}
}
