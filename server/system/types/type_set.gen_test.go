package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"fmt"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestAttachmentSetWalk(t *testing.T) {
	var (
		value = make(AttachmentSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Attachment) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Attachment) error { return fmt.Errorf("walk error") }))
}

func TestAttachmentSetFilter(t *testing.T) {
	var (
		value = make(AttachmentSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Attachment) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Attachment) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Attachment) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestAttachmentSetIDs(t *testing.T) {
	var (
		value = make(AttachmentSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Attachment)
	value[1] = new(Attachment)
	value[2] = new(Attachment)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestApplicationSetWalk(t *testing.T) {
	var (
		value = make(ApplicationSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Application) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Application) error { return fmt.Errorf("walk error") }))
}

func TestApplicationSetFilter(t *testing.T) {
	var (
		value = make(ApplicationSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Application) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Application) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Application) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestApplicationSetIDs(t *testing.T) {
	var (
		value = make(ApplicationSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Application)
	value[1] = new(Application)
	value[2] = new(Application)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestApigwRouteSetWalk(t *testing.T) {
	var (
		value = make(ApigwRouteSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ApigwRoute) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ApigwRoute) error { return fmt.Errorf("walk error") }))
}

func TestApigwRouteSetFilter(t *testing.T) {
	var (
		value = make(ApigwRouteSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ApigwRoute) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ApigwRoute) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ApigwRoute) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestApigwRouteSetIDs(t *testing.T) {
	var (
		value = make(ApigwRouteSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ApigwRoute)
	value[1] = new(ApigwRoute)
	value[2] = new(ApigwRoute)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestApigwFilterSetWalk(t *testing.T) {
	var (
		value = make(ApigwFilterSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ApigwFilter) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ApigwFilter) error { return fmt.Errorf("walk error") }))
}

func TestApigwFilterSetFilter(t *testing.T) {
	var (
		value = make(ApigwFilterSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ApigwFilter) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ApigwFilter) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ApigwFilter) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestApigwFilterSetIDs(t *testing.T) {
	var (
		value = make(ApigwFilterSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ApigwFilter)
	value[1] = new(ApigwFilter)
	value[2] = new(ApigwFilter)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestAuthClientSetWalk(t *testing.T) {
	var (
		value = make(AuthClientSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*AuthClient) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*AuthClient) error { return fmt.Errorf("walk error") }))
}

func TestAuthClientSetFilter(t *testing.T) {
	var (
		value = make(AuthClientSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*AuthClient) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*AuthClient) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*AuthClient) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestAuthClientSetIDs(t *testing.T) {
	var (
		value = make(AuthClientSet, 3)
		req   = require.New(t)
	)

	value[0] = new(AuthClient)
	value[1] = new(AuthClient)
	value[2] = new(AuthClient)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestAuthConfirmedClientSetWalk(t *testing.T) {
	var (
		value = make(AuthConfirmedClientSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*AuthConfirmedClient) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*AuthConfirmedClient) error { return fmt.Errorf("walk error") }))
}

func TestAuthConfirmedClientSetFilter(t *testing.T) {
	var (
		value = make(AuthConfirmedClientSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*AuthConfirmedClient) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*AuthConfirmedClient) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*AuthConfirmedClient) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestAuthSessionSetWalk(t *testing.T) {
	var (
		value = make(AuthSessionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*AuthSession) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*AuthSession) error { return fmt.Errorf("walk error") }))
}

func TestAuthSessionSetFilter(t *testing.T) {
	var (
		value = make(AuthSessionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*AuthSession) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*AuthSession) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*AuthSession) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestAuthOa2tokenSetWalk(t *testing.T) {
	var (
		value = make(AuthOa2tokenSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*AuthOa2token) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*AuthOa2token) error { return fmt.Errorf("walk error") }))
}

func TestAuthOa2tokenSetFilter(t *testing.T) {
	var (
		value = make(AuthOa2tokenSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*AuthOa2token) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*AuthOa2token) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*AuthOa2token) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestAuthOa2tokenSetIDs(t *testing.T) {
	var (
		value = make(AuthOa2tokenSet, 3)
		req   = require.New(t)
	)

	value[0] = new(AuthOa2token)
	value[1] = new(AuthOa2token)
	value[2] = new(AuthOa2token)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestCredentialSetWalk(t *testing.T) {
	var (
		value = make(CredentialSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Credential) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Credential) error { return fmt.Errorf("walk error") }))
}

func TestCredentialSetFilter(t *testing.T) {
	var (
		value = make(CredentialSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Credential) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Credential) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Credential) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestCredentialSetIDs(t *testing.T) {
	var (
		value = make(CredentialSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Credential)
	value[1] = new(Credential)
	value[2] = new(Credential)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestQueueSetWalk(t *testing.T) {
	var (
		value = make(QueueSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Queue) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Queue) error { return fmt.Errorf("walk error") }))
}

func TestQueueSetFilter(t *testing.T) {
	var (
		value = make(QueueSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Queue) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Queue) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Queue) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestQueueSetIDs(t *testing.T) {
	var (
		value = make(QueueSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Queue)
	value[1] = new(Queue)
	value[2] = new(Queue)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestQueueMessageSetWalk(t *testing.T) {
	var (
		value = make(QueueMessageSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*QueueMessage) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*QueueMessage) error { return fmt.Errorf("walk error") }))
}

func TestQueueMessageSetFilter(t *testing.T) {
	var (
		value = make(QueueMessageSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*QueueMessage) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*QueueMessage) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*QueueMessage) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestReminderSetWalk(t *testing.T) {
	var (
		value = make(ReminderSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Reminder) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Reminder) error { return fmt.Errorf("walk error") }))
}

func TestReminderSetFilter(t *testing.T) {
	var (
		value = make(ReminderSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Reminder) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Reminder) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Reminder) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestReminderSetIDs(t *testing.T) {
	var (
		value = make(ReminderSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Reminder)
	value[1] = new(Reminder)
	value[2] = new(Reminder)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestNotificationSetWalk(t *testing.T) {
	var (
		value = make(NotificationSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Notification) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Notification) error { return fmt.Errorf("walk error") }))
}

func TestNotificationSetFilter(t *testing.T) {
	var (
		value = make(NotificationSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Notification) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Notification) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Notification) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestNotificationSetIDs(t *testing.T) {
	var (
		value = make(NotificationSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Notification)
	value[1] = new(Notification)
	value[2] = new(Notification)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestReportSetWalk(t *testing.T) {
	var (
		value = make(ReportSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Report) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Report) error { return fmt.Errorf("walk error") }))
}

func TestReportSetFilter(t *testing.T) {
	var (
		value = make(ReportSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Report) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Report) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Report) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestReportSetIDs(t *testing.T) {
	var (
		value = make(ReportSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Report)
	value[1] = new(Report)
	value[2] = new(Report)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestResourceTranslationSetWalk(t *testing.T) {
	var (
		value = make(ResourceTranslationSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ResourceTranslation) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ResourceTranslation) error { return fmt.Errorf("walk error") }))
}

func TestResourceTranslationSetFilter(t *testing.T) {
	var (
		value = make(ResourceTranslationSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ResourceTranslation) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ResourceTranslation) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ResourceTranslation) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestResourceTranslationSetIDs(t *testing.T) {
	var (
		value = make(ResourceTranslationSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ResourceTranslation)
	value[1] = new(ResourceTranslation)
	value[2] = new(ResourceTranslation)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestRoleSetWalk(t *testing.T) {
	var (
		value = make(RoleSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Role) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Role) error { return fmt.Errorf("walk error") }))
}

func TestRoleSetFilter(t *testing.T) {
	var (
		value = make(RoleSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Role) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Role) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Role) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestRoleSetIDs(t *testing.T) {
	var (
		value = make(RoleSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Role)
	value[1] = new(Role)
	value[2] = new(Role)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestRoleMemberSetWalk(t *testing.T) {
	var (
		value = make(RoleMemberSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*RoleMember) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*RoleMember) error { return fmt.Errorf("walk error") }))
}

func TestRoleMemberSetFilter(t *testing.T) {
	var (
		value = make(RoleMemberSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*RoleMember) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*RoleMember) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*RoleMember) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestUserGroupSetWalk(t *testing.T) {
	var (
		value = make(UserGroupSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*UserGroup) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*UserGroup) error { return fmt.Errorf("walk error") }))
}

func TestUserGroupSetFilter(t *testing.T) {
	var (
		value = make(UserGroupSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*UserGroup) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*UserGroup) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*UserGroup) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestUserGroupSetIDs(t *testing.T) {
	var (
		value = make(UserGroupSet, 3)
		req   = require.New(t)
	)

	value[0] = new(UserGroup)
	value[1] = new(UserGroup)
	value[2] = new(UserGroup)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestSettingValueSetWalk(t *testing.T) {
	var (
		value = make(SettingValueSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*SettingValue) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*SettingValue) error { return fmt.Errorf("walk error") }))
}

func TestSettingValueSetFilter(t *testing.T) {
	var (
		value = make(SettingValueSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*SettingValue) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*SettingValue) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*SettingValue) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestTemplateSetWalk(t *testing.T) {
	var (
		value = make(TemplateSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Template) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Template) error { return fmt.Errorf("walk error") }))
}

func TestTemplateSetFilter(t *testing.T) {
	var (
		value = make(TemplateSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Template) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Template) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Template) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestTemplateSetIDs(t *testing.T) {
	var (
		value = make(TemplateSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Template)
	value[1] = new(Template)
	value[2] = new(Template)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestUserSetWalk(t *testing.T) {
	var (
		value = make(UserSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*User) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*User) error { return fmt.Errorf("walk error") }))
}

func TestUserSetFilter(t *testing.T) {
	var (
		value = make(UserSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*User) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*User) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*User) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestUserSetIDs(t *testing.T) {
	var (
		value = make(UserSet, 3)
		req   = require.New(t)
	)

	value[0] = new(User)
	value[1] = new(User)
	value[2] = new(User)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestDalConnectionSetWalk(t *testing.T) {
	var (
		value = make(DalConnectionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*DalConnection) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*DalConnection) error { return fmt.Errorf("walk error") }))
}

func TestDalConnectionSetFilter(t *testing.T) {
	var (
		value = make(DalConnectionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*DalConnection) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*DalConnection) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*DalConnection) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestDalConnectionSetIDs(t *testing.T) {
	var (
		value = make(DalConnectionSet, 3)
		req   = require.New(t)
	)

	value[0] = new(DalConnection)
	value[1] = new(DalConnection)
	value[2] = new(DalConnection)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestDalSchemaAlterationSetWalk(t *testing.T) {
	var (
		value = make(DalSchemaAlterationSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*DalSchemaAlteration) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*DalSchemaAlteration) error { return fmt.Errorf("walk error") }))
}

func TestDalSchemaAlterationSetFilter(t *testing.T) {
	var (
		value = make(DalSchemaAlterationSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*DalSchemaAlteration) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*DalSchemaAlteration) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*DalSchemaAlteration) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestDalSchemaAlterationSetIDs(t *testing.T) {
	var (
		value = make(DalSchemaAlterationSet, 3)
		req   = require.New(t)
	)

	value[0] = new(DalSchemaAlteration)
	value[1] = new(DalSchemaAlteration)
	value[2] = new(DalSchemaAlteration)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestConnectionSetWalk(t *testing.T) {
	var (
		value = make(ConnectionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Connection) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Connection) error { return fmt.Errorf("walk error") }))
}

func TestConnectionSetFilter(t *testing.T) {
	var (
		value = make(ConnectionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Connection) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Connection) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Connection) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestConnectionSetIDs(t *testing.T) {
	var (
		value = make(ConnectionSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Connection)
	value[1] = new(Connection)
	value[2] = new(Connection)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestConfiguredConnectionSetWalk(t *testing.T) {
	var (
		value = make(ConfiguredConnectionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ConfiguredConnection) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ConfiguredConnection) error { return fmt.Errorf("walk error") }))
}

func TestConfiguredConnectionSetFilter(t *testing.T) {
	var (
		value = make(ConfiguredConnectionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ConfiguredConnection) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ConfiguredConnection) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ConfiguredConnection) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestConfiguredConnectionSetIDs(t *testing.T) {
	var (
		value = make(ConfiguredConnectionSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ConfiguredConnection)
	value[1] = new(ConfiguredConnection)
	value[2] = new(ConfiguredConnection)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestLlmProviderSetWalk(t *testing.T) {
	var (
		value = make(LlmProviderSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*LlmProvider) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*LlmProvider) error { return fmt.Errorf("walk error") }))
}

func TestLlmProviderSetFilter(t *testing.T) {
	var (
		value = make(LlmProviderSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*LlmProvider) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*LlmProvider) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*LlmProvider) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestLlmProviderSetIDs(t *testing.T) {
	var (
		value = make(LlmProviderSet, 3)
		req   = require.New(t)
	)

	value[0] = new(LlmProvider)
	value[1] = new(LlmProvider)
	value[2] = new(LlmProvider)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestLlmUsageSetWalk(t *testing.T) {
	var (
		value = make(LlmUsageSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*LlmUsage) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*LlmUsage) error { return fmt.Errorf("walk error") }))
}

func TestLlmUsageSetFilter(t *testing.T) {
	var (
		value = make(LlmUsageSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*LlmUsage) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*LlmUsage) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*LlmUsage) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestLlmUsageSetIDs(t *testing.T) {
	var (
		value = make(LlmUsageSet, 3)
		req   = require.New(t)
	)

	value[0] = new(LlmUsage)
	value[1] = new(LlmUsage)
	value[2] = new(LlmUsage)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestMcpSessionSetWalk(t *testing.T) {
	var (
		value = make(McpSessionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*McpSession) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*McpSession) error { return fmt.Errorf("walk error") }))
}

func TestMcpSessionSetFilter(t *testing.T) {
	var (
		value = make(McpSessionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*McpSession) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*McpSession) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*McpSession) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestMcpSessionSetIDs(t *testing.T) {
	var (
		value = make(McpSessionSet, 3)
		req   = require.New(t)
	)

	value[0] = new(McpSession)
	value[1] = new(McpSession)
	value[2] = new(McpSession)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestMcpToolCallSetWalk(t *testing.T) {
	var (
		value = make(McpToolCallSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*McpToolCall) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*McpToolCall) error { return fmt.Errorf("walk error") }))
}

func TestMcpToolCallSetFilter(t *testing.T) {
	var (
		value = make(McpToolCallSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*McpToolCall) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*McpToolCall) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*McpToolCall) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestMcpToolCallSetIDs(t *testing.T) {
	var (
		value = make(McpToolCallSet, 3)
		req   = require.New(t)
	)

	value[0] = new(McpToolCall)
	value[1] = new(McpToolCall)
	value[2] = new(McpToolCall)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestAgentSetWalk(t *testing.T) {
	var (
		value = make(AgentSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Agent) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Agent) error { return fmt.Errorf("walk error") }))
}

func TestAgentSetFilter(t *testing.T) {
	var (
		value = make(AgentSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Agent) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Agent) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Agent) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestAgentSetIDs(t *testing.T) {
	var (
		value = make(AgentSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Agent)
	value[1] = new(Agent)
	value[2] = new(Agent)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestAiConversationSetWalk(t *testing.T) {
	var (
		value = make(AiConversationSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*AiConversation) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*AiConversation) error { return fmt.Errorf("walk error") }))
}

func TestAiConversationSetFilter(t *testing.T) {
	var (
		value = make(AiConversationSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*AiConversation) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*AiConversation) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*AiConversation) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestAiConversationSetIDs(t *testing.T) {
	var (
		value = make(AiConversationSet, 3)
		req   = require.New(t)
	)

	value[0] = new(AiConversation)
	value[1] = new(AiConversation)
	value[2] = new(AiConversation)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestKnowledgeBaseSetWalk(t *testing.T) {
	var (
		value = make(KnowledgeBaseSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*KnowledgeBase) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*KnowledgeBase) error { return fmt.Errorf("walk error") }))
}

func TestKnowledgeBaseSetFilter(t *testing.T) {
	var (
		value = make(KnowledgeBaseSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*KnowledgeBase) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*KnowledgeBase) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*KnowledgeBase) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestKnowledgeBaseSetIDs(t *testing.T) {
	var (
		value = make(KnowledgeBaseSet, 3)
		req   = require.New(t)
	)

	value[0] = new(KnowledgeBase)
	value[1] = new(KnowledgeBase)
	value[2] = new(KnowledgeBase)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestKnowledgeSourceSetWalk(t *testing.T) {
	var (
		value = make(KnowledgeSourceSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*KnowledgeSource) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*KnowledgeSource) error { return fmt.Errorf("walk error") }))
}

func TestKnowledgeSourceSetFilter(t *testing.T) {
	var (
		value = make(KnowledgeSourceSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*KnowledgeSource) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*KnowledgeSource) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*KnowledgeSource) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestKnowledgeSourceSetIDs(t *testing.T) {
	var (
		value = make(KnowledgeSourceSet, 3)
		req   = require.New(t)
	)

	value[0] = new(KnowledgeSource)
	value[1] = new(KnowledgeSource)
	value[2] = new(KnowledgeSource)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestKnowledgePassageSetWalk(t *testing.T) {
	var (
		value = make(KnowledgePassageSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*KnowledgePassage) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*KnowledgePassage) error { return fmt.Errorf("walk error") }))
}

func TestKnowledgePassageSetFilter(t *testing.T) {
	var (
		value = make(KnowledgePassageSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*KnowledgePassage) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*KnowledgePassage) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*KnowledgePassage) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestKnowledgePassageSetIDs(t *testing.T) {
	var (
		value = make(KnowledgePassageSet, 3)
		req   = require.New(t)
	)

	value[0] = new(KnowledgePassage)
	value[1] = new(KnowledgePassage)
	value[2] = new(KnowledgePassage)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestLabelDefinitionSetWalk(t *testing.T) {
	var (
		value = make(LabelDefinitionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*LabelDefinition) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*LabelDefinition) error { return fmt.Errorf("walk error") }))
}

func TestLabelDefinitionSetFilter(t *testing.T) {
	var (
		value = make(LabelDefinitionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*LabelDefinition) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*LabelDefinition) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*LabelDefinition) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestLabelDefinitionSetIDs(t *testing.T) {
	var (
		value = make(LabelDefinitionSet, 3)
		req   = require.New(t)
	)

	value[0] = new(LabelDefinition)
	value[1] = new(LabelDefinition)
	value[2] = new(LabelDefinition)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestChatbotSetWalk(t *testing.T) {
	var (
		value = make(ChatbotSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Chatbot) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Chatbot) error { return fmt.Errorf("walk error") }))
}

func TestChatbotSetFilter(t *testing.T) {
	var (
		value = make(ChatbotSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Chatbot) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Chatbot) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Chatbot) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestChatbotSetIDs(t *testing.T) {
	var (
		value = make(ChatbotSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Chatbot)
	value[1] = new(Chatbot)
	value[2] = new(Chatbot)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestChatbotSessionSetWalk(t *testing.T) {
	var (
		value = make(ChatbotSessionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ChatbotSession) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ChatbotSession) error { return fmt.Errorf("walk error") }))
}

func TestChatbotSessionSetFilter(t *testing.T) {
	var (
		value = make(ChatbotSessionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ChatbotSession) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ChatbotSession) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ChatbotSession) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestChatbotSessionSetIDs(t *testing.T) {
	var (
		value = make(ChatbotSessionSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ChatbotSession)
	value[1] = new(ChatbotSession)
	value[2] = new(ChatbotSession)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestChatbotSessionStepSetWalk(t *testing.T) {
	var (
		value = make(ChatbotSessionStepSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ChatbotSessionStep) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ChatbotSessionStep) error { return fmt.Errorf("walk error") }))
}

func TestChatbotSessionStepSetFilter(t *testing.T) {
	var (
		value = make(ChatbotSessionStepSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ChatbotSessionStep) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ChatbotSessionStep) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ChatbotSessionStep) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestChatbotSessionStepSetIDs(t *testing.T) {
	var (
		value = make(ChatbotSessionStepSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ChatbotSessionStep)
	value[1] = new(ChatbotSessionStep)
	value[2] = new(ChatbotSessionStep)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestChatbotSessionHandoffSetWalk(t *testing.T) {
	var (
		value = make(ChatbotSessionHandoffSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ChatbotSessionHandoff) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ChatbotSessionHandoff) error { return fmt.Errorf("walk error") }))
}

func TestChatbotSessionHandoffSetFilter(t *testing.T) {
	var (
		value = make(ChatbotSessionHandoffSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ChatbotSessionHandoff) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ChatbotSessionHandoff) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ChatbotSessionHandoff) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestChatbotSessionHandoffSetIDs(t *testing.T) {
	var (
		value = make(ChatbotSessionHandoffSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ChatbotSessionHandoff)
	value[1] = new(ChatbotSessionHandoff)
	value[2] = new(ChatbotSessionHandoff)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestTenantSetWalk(t *testing.T) {
	var (
		value = make(TenantSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Tenant) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Tenant) error { return fmt.Errorf("walk error") }))
}

func TestTenantSetFilter(t *testing.T) {
	var (
		value = make(TenantSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Tenant) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Tenant) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Tenant) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestTenantSetIDs(t *testing.T) {
	var (
		value = make(TenantSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Tenant)
	value[1] = new(Tenant)
	value[2] = new(Tenant)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestTenantMembershipSetWalk(t *testing.T) {
	var (
		value = make(TenantMembershipSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*TenantMembership) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*TenantMembership) error { return fmt.Errorf("walk error") }))
}

func TestTenantMembershipSetFilter(t *testing.T) {
	var (
		value = make(TenantMembershipSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*TenantMembership) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*TenantMembership) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*TenantMembership) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestTenantMembershipSetIDs(t *testing.T) {
	var (
		value = make(TenantMembershipSet, 3)
		req   = require.New(t)
	)

	value[0] = new(TenantMembership)
	value[1] = new(TenantMembership)
	value[2] = new(TenantMembership)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectSetWalk(t *testing.T) {
	var (
		value = make(ProjectSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*Project) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*Project) error { return fmt.Errorf("walk error") }))
}

func TestProjectSetFilter(t *testing.T) {
	var (
		value = make(ProjectSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*Project) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*Project) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*Project) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectSetIDs(t *testing.T) {
	var (
		value = make(ProjectSet, 3)
		req   = require.New(t)
	)

	value[0] = new(Project)
	value[1] = new(Project)
	value[2] = new(Project)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectMemberSetWalk(t *testing.T) {
	var (
		value = make(ProjectMemberSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectMember) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectMember) error { return fmt.Errorf("walk error") }))
}

func TestProjectMemberSetFilter(t *testing.T) {
	var (
		value = make(ProjectMemberSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectMember) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectMember) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectMember) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectMemberSetIDs(t *testing.T) {
	var (
		value = make(ProjectMemberSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectMember)
	value[1] = new(ProjectMember)
	value[2] = new(ProjectMember)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectAiSystemSetWalk(t *testing.T) {
	var (
		value = make(ProjectAiSystemSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectAiSystem) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectAiSystem) error { return fmt.Errorf("walk error") }))
}

func TestProjectAiSystemSetFilter(t *testing.T) {
	var (
		value = make(ProjectAiSystemSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectAiSystem) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectAiSystem) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectAiSystem) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectAiSystemSetIDs(t *testing.T) {
	var (
		value = make(ProjectAiSystemSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectAiSystem)
	value[1] = new(ProjectAiSystem)
	value[2] = new(ProjectAiSystem)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectAiSystemEntrySetWalk(t *testing.T) {
	var (
		value = make(ProjectAiSystemEntrySet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectAiSystemEntry) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectAiSystemEntry) error { return fmt.Errorf("walk error") }))
}

func TestProjectAiSystemEntrySetFilter(t *testing.T) {
	var (
		value = make(ProjectAiSystemEntrySet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectAiSystemEntry) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectAiSystemEntry) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectAiSystemEntry) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectAiSystemEntrySetIDs(t *testing.T) {
	var (
		value = make(ProjectAiSystemEntrySet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectAiSystemEntry)
	value[1] = new(ProjectAiSystemEntry)
	value[2] = new(ProjectAiSystemEntry)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectFriaScenarioSetWalk(t *testing.T) {
	var (
		value = make(ProjectFriaScenarioSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectFriaScenario) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectFriaScenario) error { return fmt.Errorf("walk error") }))
}

func TestProjectFriaScenarioSetFilter(t *testing.T) {
	var (
		value = make(ProjectFriaScenarioSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectFriaScenario) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectFriaScenario) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectFriaScenario) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectFriaScenarioSetIDs(t *testing.T) {
	var (
		value = make(ProjectFriaScenarioSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectFriaScenario)
	value[1] = new(ProjectFriaScenario)
	value[2] = new(ProjectFriaScenario)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectPolicySetWalk(t *testing.T) {
	var (
		value = make(ProjectPolicySet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectPolicy) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectPolicy) error { return fmt.Errorf("walk error") }))
}

func TestProjectPolicySetFilter(t *testing.T) {
	var (
		value = make(ProjectPolicySet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectPolicy) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectPolicy) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectPolicy) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectPolicySetIDs(t *testing.T) {
	var (
		value = make(ProjectPolicySet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectPolicy)
	value[1] = new(ProjectPolicy)
	value[2] = new(ProjectPolicy)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectSensitiveDataSetWalk(t *testing.T) {
	var (
		value = make(ProjectSensitiveDataSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectSensitiveData) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectSensitiveData) error { return fmt.Errorf("walk error") }))
}

func TestProjectSensitiveDataSetFilter(t *testing.T) {
	var (
		value = make(ProjectSensitiveDataSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectSensitiveData) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectSensitiveData) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectSensitiveData) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectSensitiveDataSetIDs(t *testing.T) {
	var (
		value = make(ProjectSensitiveDataSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectSensitiveData)
	value[1] = new(ProjectSensitiveData)
	value[2] = new(ProjectSensitiveData)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectDpiaSetWalk(t *testing.T) {
	var (
		value = make(ProjectDpiaSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectDpia) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectDpia) error { return fmt.Errorf("walk error") }))
}

func TestProjectDpiaSetFilter(t *testing.T) {
	var (
		value = make(ProjectDpiaSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectDpia) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectDpia) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectDpia) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectDpiaSetIDs(t *testing.T) {
	var (
		value = make(ProjectDpiaSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectDpia)
	value[1] = new(ProjectDpia)
	value[2] = new(ProjectDpia)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectExternalFormSetWalk(t *testing.T) {
	var (
		value = make(ProjectExternalFormSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectExternalForm) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectExternalForm) error { return fmt.Errorf("walk error") }))
}

func TestProjectExternalFormSetFilter(t *testing.T) {
	var (
		value = make(ProjectExternalFormSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectExternalForm) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectExternalForm) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectExternalForm) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectExternalFormSetIDs(t *testing.T) {
	var (
		value = make(ProjectExternalFormSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectExternalForm)
	value[1] = new(ProjectExternalForm)
	value[2] = new(ProjectExternalForm)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectPwaSetWalk(t *testing.T) {
	var (
		value = make(ProjectPwaSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectPwa) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectPwa) error { return fmt.Errorf("walk error") }))
}

func TestProjectPwaSetFilter(t *testing.T) {
	var (
		value = make(ProjectPwaSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectPwa) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectPwa) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectPwa) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectPwaSetIDs(t *testing.T) {
	var (
		value = make(ProjectPwaSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectPwa)
	value[1] = new(ProjectPwa)
	value[2] = new(ProjectPwa)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectCdnSetWalk(t *testing.T) {
	var (
		value = make(ProjectCdnSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectCdn) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectCdn) error { return fmt.Errorf("walk error") }))
}

func TestProjectCdnSetFilter(t *testing.T) {
	var (
		value = make(ProjectCdnSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectCdn) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectCdn) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectCdn) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectCdnSetIDs(t *testing.T) {
	var (
		value = make(ProjectCdnSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectCdn)
	value[1] = new(ProjectCdn)
	value[2] = new(ProjectCdn)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectKnowledgeRegisterSetWalk(t *testing.T) {
	var (
		value = make(ProjectKnowledgeRegisterSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectKnowledgeRegister) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectKnowledgeRegister) error { return fmt.Errorf("walk error") }))
}

func TestProjectKnowledgeRegisterSetFilter(t *testing.T) {
	var (
		value = make(ProjectKnowledgeRegisterSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectKnowledgeRegister) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectKnowledgeRegister) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectKnowledgeRegister) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectKnowledgeRegisterSetIDs(t *testing.T) {
	var (
		value = make(ProjectKnowledgeRegisterSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectKnowledgeRegister)
	value[1] = new(ProjectKnowledgeRegister)
	value[2] = new(ProjectKnowledgeRegister)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectRuntimeEnforcementSetWalk(t *testing.T) {
	var (
		value = make(ProjectRuntimeEnforcementSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectRuntimeEnforcement) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectRuntimeEnforcement) error { return fmt.Errorf("walk error") }))
}

func TestProjectRuntimeEnforcementSetFilter(t *testing.T) {
	var (
		value = make(ProjectRuntimeEnforcementSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectRuntimeEnforcement) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectRuntimeEnforcement) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectRuntimeEnforcement) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectRuntimeEnforcementSetIDs(t *testing.T) {
	var (
		value = make(ProjectRuntimeEnforcementSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectRuntimeEnforcement)
	value[1] = new(ProjectRuntimeEnforcement)
	value[2] = new(ProjectRuntimeEnforcement)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectMonitoringRuleSetWalk(t *testing.T) {
	var (
		value = make(ProjectMonitoringRuleSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectMonitoringRule) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectMonitoringRule) error { return fmt.Errorf("walk error") }))
}

func TestProjectMonitoringRuleSetFilter(t *testing.T) {
	var (
		value = make(ProjectMonitoringRuleSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectMonitoringRule) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectMonitoringRule) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectMonitoringRule) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectMonitoringRuleSetIDs(t *testing.T) {
	var (
		value = make(ProjectMonitoringRuleSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectMonitoringRule)
	value[1] = new(ProjectMonitoringRule)
	value[2] = new(ProjectMonitoringRule)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectMonitoringRuleMatchSetWalk(t *testing.T) {
	var (
		value = make(ProjectMonitoringRuleMatchSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectMonitoringRuleMatch) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectMonitoringRuleMatch) error { return fmt.Errorf("walk error") }))
}

func TestProjectMonitoringRuleMatchSetFilter(t *testing.T) {
	var (
		value = make(ProjectMonitoringRuleMatchSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectMonitoringRuleMatch) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectMonitoringRuleMatch) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectMonitoringRuleMatch) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectMonitoringRuleMatchSetIDs(t *testing.T) {
	var (
		value = make(ProjectMonitoringRuleMatchSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectMonitoringRuleMatch)
	value[1] = new(ProjectMonitoringRuleMatch)
	value[2] = new(ProjectMonitoringRuleMatch)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectMonitoringRuleFiringSetWalk(t *testing.T) {
	var (
		value = make(ProjectMonitoringRuleFiringSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectMonitoringRuleFiring) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectMonitoringRuleFiring) error { return fmt.Errorf("walk error") }))
}

func TestProjectMonitoringRuleFiringSetFilter(t *testing.T) {
	var (
		value = make(ProjectMonitoringRuleFiringSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectMonitoringRuleFiring) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectMonitoringRuleFiring) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectMonitoringRuleFiring) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectMonitoringRuleFiringSetIDs(t *testing.T) {
	var (
		value = make(ProjectMonitoringRuleFiringSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectMonitoringRuleFiring)
	value[1] = new(ProjectMonitoringRuleFiring)
	value[2] = new(ProjectMonitoringRuleFiring)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectRiskFrameworkSetWalk(t *testing.T) {
	var (
		value = make(ProjectRiskFrameworkSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectRiskFramework) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectRiskFramework) error { return fmt.Errorf("walk error") }))
}

func TestProjectRiskFrameworkSetFilter(t *testing.T) {
	var (
		value = make(ProjectRiskFrameworkSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectRiskFramework) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectRiskFramework) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectRiskFramework) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectRiskFrameworkSetIDs(t *testing.T) {
	var (
		value = make(ProjectRiskFrameworkSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectRiskFramework)
	value[1] = new(ProjectRiskFramework)
	value[2] = new(ProjectRiskFramework)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectRequestSetWalk(t *testing.T) {
	var (
		value = make(ProjectRequestSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectRequest) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectRequest) error { return fmt.Errorf("walk error") }))
}

func TestProjectRequestSetFilter(t *testing.T) {
	var (
		value = make(ProjectRequestSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectRequest) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectRequest) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectRequest) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectRequestSetIDs(t *testing.T) {
	var (
		value = make(ProjectRequestSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectRequest)
	value[1] = new(ProjectRequest)
	value[2] = new(ProjectRequest)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectRequestPersonSetWalk(t *testing.T) {
	var (
		value = make(ProjectRequestPersonSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectRequestPerson) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectRequestPerson) error { return fmt.Errorf("walk error") }))
}

func TestProjectRequestPersonSetFilter(t *testing.T) {
	var (
		value = make(ProjectRequestPersonSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectRequestPerson) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectRequestPerson) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectRequestPerson) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectRequestMessageSetWalk(t *testing.T) {
	var (
		value = make(ProjectRequestMessageSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectRequestMessage) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectRequestMessage) error { return fmt.Errorf("walk error") }))
}

func TestProjectRequestMessageSetFilter(t *testing.T) {
	var (
		value = make(ProjectRequestMessageSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectRequestMessage) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectRequestMessage) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectRequestMessage) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectRequestMessageSetIDs(t *testing.T) {
	var (
		value = make(ProjectRequestMessageSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectRequestMessage)
	value[1] = new(ProjectRequestMessage)
	value[2] = new(ProjectRequestMessage)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestChatRoomSetWalk(t *testing.T) {
	var (
		value = make(ChatRoomSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ChatRoom) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ChatRoom) error { return fmt.Errorf("walk error") }))
}

func TestChatRoomSetFilter(t *testing.T) {
	var (
		value = make(ChatRoomSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ChatRoom) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ChatRoom) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ChatRoom) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestChatRoomSetIDs(t *testing.T) {
	var (
		value = make(ChatRoomSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ChatRoom)
	value[1] = new(ChatRoom)
	value[2] = new(ChatRoom)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestChatMemberSetWalk(t *testing.T) {
	var (
		value = make(ChatMemberSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ChatMember) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ChatMember) error { return fmt.Errorf("walk error") }))
}

func TestChatMemberSetFilter(t *testing.T) {
	var (
		value = make(ChatMemberSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ChatMember) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ChatMember) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ChatMember) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestChatMessageSetWalk(t *testing.T) {
	var (
		value = make(ChatMessageSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ChatMessage) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ChatMessage) error { return fmt.Errorf("walk error") }))
}

func TestChatMessageSetFilter(t *testing.T) {
	var (
		value = make(ChatMessageSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ChatMessage) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ChatMessage) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ChatMessage) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestChatMessageSetIDs(t *testing.T) {
	var (
		value = make(ChatMessageSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ChatMessage)
	value[1] = new(ChatMessage)
	value[2] = new(ChatMessage)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestChatReactionSetWalk(t *testing.T) {
	var (
		value = make(ChatReactionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ChatReaction) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ChatReaction) error { return fmt.Errorf("walk error") }))
}

func TestChatReactionSetFilter(t *testing.T) {
	var (
		value = make(ChatReactionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ChatReaction) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ChatReaction) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ChatReaction) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectSubmissionSetWalk(t *testing.T) {
	var (
		value = make(ProjectSubmissionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectSubmission) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectSubmission) error { return fmt.Errorf("walk error") }))
}

func TestProjectSubmissionSetFilter(t *testing.T) {
	var (
		value = make(ProjectSubmissionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectSubmission) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectSubmission) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectSubmission) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectSubmissionSetIDs(t *testing.T) {
	var (
		value = make(ProjectSubmissionSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectSubmission)
	value[1] = new(ProjectSubmission)
	value[2] = new(ProjectSubmission)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectPrivacyNoticeSetWalk(t *testing.T) {
	var (
		value = make(ProjectPrivacyNoticeSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectPrivacyNotice) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectPrivacyNotice) error { return fmt.Errorf("walk error") }))
}

func TestProjectPrivacyNoticeSetFilter(t *testing.T) {
	var (
		value = make(ProjectPrivacyNoticeSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectPrivacyNotice) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectPrivacyNotice) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectPrivacyNotice) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectPrivacyNoticeSetIDs(t *testing.T) {
	var (
		value = make(ProjectPrivacyNoticeSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectPrivacyNotice)
	value[1] = new(ProjectPrivacyNotice)
	value[2] = new(ProjectPrivacyNotice)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectEndUserSetWalk(t *testing.T) {
	var (
		value = make(ProjectEndUserSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectEndUser) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectEndUser) error { return fmt.Errorf("walk error") }))
}

func TestProjectEndUserSetFilter(t *testing.T) {
	var (
		value = make(ProjectEndUserSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectEndUser) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectEndUser) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectEndUser) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectEndUserSetIDs(t *testing.T) {
	var (
		value = make(ProjectEndUserSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectEndUser)
	value[1] = new(ProjectEndUser)
	value[2] = new(ProjectEndUser)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestProjectPrivacyNoticeVersionSetWalk(t *testing.T) {
	var (
		value = make(ProjectPrivacyNoticeVersionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ProjectPrivacyNoticeVersion) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ProjectPrivacyNoticeVersion) error { return fmt.Errorf("walk error") }))
}

func TestProjectPrivacyNoticeVersionSetFilter(t *testing.T) {
	var (
		value = make(ProjectPrivacyNoticeVersionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ProjectPrivacyNoticeVersion) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ProjectPrivacyNoticeVersion) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ProjectPrivacyNoticeVersion) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestProjectPrivacyNoticeVersionSetIDs(t *testing.T) {
	var (
		value = make(ProjectPrivacyNoticeVersionSet, 3)
		req   = require.New(t)
	)

	value[0] = new(ProjectPrivacyNoticeVersion)
	value[1] = new(ProjectPrivacyNoticeVersion)
	value[2] = new(ProjectPrivacyNoticeVersion)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestDmlConnectionSetWalk(t *testing.T) {
	var (
		value = make(DmlConnectionSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*DmlConnection) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*DmlConnection) error { return fmt.Errorf("walk error") }))
}

func TestDmlConnectionSetFilter(t *testing.T) {
	var (
		value = make(DmlConnectionSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*DmlConnection) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*DmlConnection) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*DmlConnection) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestDmlConnectionSetIDs(t *testing.T) {
	var (
		value = make(DmlConnectionSet, 3)
		req   = require.New(t)
	)

	value[0] = new(DmlConnection)
	value[1] = new(DmlConnection)
	value[2] = new(DmlConnection)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestDmlMappingSetWalk(t *testing.T) {
	var (
		value = make(DmlMappingSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*DmlMapping) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*DmlMapping) error { return fmt.Errorf("walk error") }))
}

func TestDmlMappingSetFilter(t *testing.T) {
	var (
		value = make(DmlMappingSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*DmlMapping) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*DmlMapping) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*DmlMapping) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestDmlMappingSetIDs(t *testing.T) {
	var (
		value = make(DmlMappingSet, 3)
		req   = require.New(t)
	)

	value[0] = new(DmlMapping)
	value[1] = new(DmlMapping)
	value[2] = new(DmlMapping)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestDmlImportRunSetWalk(t *testing.T) {
	var (
		value = make(DmlImportRunSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*DmlImportRun) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*DmlImportRun) error { return fmt.Errorf("walk error") }))
}

func TestDmlImportRunSetFilter(t *testing.T) {
	var (
		value = make(DmlImportRunSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*DmlImportRun) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*DmlImportRun) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*DmlImportRun) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestDmlImportRunSetIDs(t *testing.T) {
	var (
		value = make(DmlImportRunSet, 3)
		req   = require.New(t)
	)

	value[0] = new(DmlImportRun)
	value[1] = new(DmlImportRun)
	value[2] = new(DmlImportRun)
	value[0].ID = 1
	value[1].ID = 2
	value[2].ID = 3

	{
		val := value.FindByID(2)
		req.Equal(uint64(2), val.ID)
	}

	{
		val := value.FindByID(4)
		req.Nil(val)
	}

	{
		val := value.IDs()
		req.Equal(len(val), len(value))
	}
}

func TestApigwProfilerHitSetWalk(t *testing.T) {
	var (
		value = make(ApigwProfilerHitSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ApigwProfilerHit) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ApigwProfilerHit) error { return fmt.Errorf("walk error") }))
}

func TestApigwProfilerHitSetFilter(t *testing.T) {
	var (
		value = make(ApigwProfilerHitSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ApigwProfilerHit) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ApigwProfilerHit) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ApigwProfilerHit) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestApigwProfilerAggregationSetWalk(t *testing.T) {
	var (
		value = make(ApigwProfilerAggregationSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*ApigwProfilerAggregation) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*ApigwProfilerAggregation) error { return fmt.Errorf("walk error") }))
}

func TestApigwProfilerAggregationSetFilter(t *testing.T) {
	var (
		value = make(ApigwProfilerAggregationSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*ApigwProfilerAggregation) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*ApigwProfilerAggregation) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*ApigwProfilerAggregation) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}

func TestDmlColumnMapSetWalk(t *testing.T) {
	var (
		value = make(DmlColumnMapSet, 3)
		req   = require.New(t)
	)

	{
		err := value.Walk(func(*DmlColumnMap) error { return nil })
		req.NoError(err)
	}

	req.Error(value.Walk(func(*DmlColumnMap) error { return fmt.Errorf("walk error") }))
}

func TestDmlColumnMapSetFilter(t *testing.T) {
	var (
		value = make(DmlColumnMapSet, 3)
		req   = require.New(t)
	)

	{
		set, err := value.Filter(func(*DmlColumnMap) (bool, error) { return true, nil })
		req.NoError(err)
		req.Equal(len(set), len(value))
	}

	{
		found := false
		set, err := value.Filter(func(*DmlColumnMap) (bool, error) {
			if !found {
				found = true
				return found, nil
			}
			return false, nil
		})
		req.NoError(err)
		req.Len(set, 1)
	}

	{
		_, err := value.Filter(func(*DmlColumnMap) (bool, error) {
			return false, fmt.Errorf("filter error")
		})
		req.Error(err)
	}
}
