package service

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/crusttech/human/server/system/types"
)

// The create-detailed-event body after the flat-template rewrite. attendees is
// a single {{attendees}} placeholder; wrapCalendarAttendees supplies the objects.
const calendarEventBody = `{"summary": "{{summary}}", "description": "{{description}}", ` +
	`"start": {"dateTime": "{{startTime}}", "timeZone": "{{timeZone}}"}, ` +
	`"end": {"dateTime": "{{endTime}}", "timeZone": "{{timeZone}}"}, ` +
	`"location": "{{location}}", "attendees": {{attendees}}}`

func renderCalendarBody(t *testing.T, attendees any) map[string]any {
	t.Helper()

	vars := map[string]any{
		"summary":   "Sync",
		"startTime": "2026-10-10T10:00:00Z",
		"endTime":   "2026-10-10T11:00:00Z",
		"timeZone":  "UTC",
	}
	if attendees != nil {
		vars["attendees"] = attendees
	}
	wrapCalendarAttendees(vars)

	tpl := types.ConnectionTemplate{
		Value: calendarEventBody,
		Placeholders: []types.ConnectionPlaceholder{
			{Name: "summary", Required: true},
			{Name: "startTime", Required: true},
			{Name: "endTime", Required: true},
			{Name: "description"},
			{Name: "location"},
			{Name: "timeZone"},
			{Name: "attendees"},
		},
	}

	out, err := resolveTemplate(tpl, vars)
	if err != nil {
		t.Fatalf("resolveTemplate error: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("rendered body is not valid JSON: %v\n%s", err, out)
	}
	return parsed
}

func attendeeEmails(t *testing.T, body map[string]any) []string {
	t.Helper()
	raw, ok := body["attendees"].([]any)
	if !ok {
		t.Fatalf("attendees is not an array: %#v", body["attendees"])
	}
	emails := make([]string, 0, len(raw))
	for _, item := range raw {
		obj, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("attendee is not an object: %#v", item)
		}
		email, ok := obj["email"].(string)
		if !ok {
			t.Fatalf("attendee has no email string: %#v", obj)
		}
		emails = append(emails, email)
	}
	return emails
}

func TestCalendarAttendees_List(t *testing.T) {
	body := renderCalendarBody(t, []any{"a@example.com", "b@example.com"})
	got := attendeeEmails(t, body)
	if len(got) != 2 || got[0] != "a@example.com" || got[1] != "b@example.com" {
		t.Errorf("unexpected attendees: %v", got)
	}
}

func TestCalendarAttendees_CommaString(t *testing.T) {
	body := renderCalendarBody(t, "a@example.com, b@example.com")
	got := attendeeEmails(t, body)
	if len(got) != 2 || got[0] != "a@example.com" || got[1] != "b@example.com" {
		t.Errorf("comma-separated string not split into objects: %v", got)
	}
}

func TestCalendarAttendees_Empty(t *testing.T) {
	// No attendees provided — body must stay valid JSON with an empty array,
	// not a dangling "attendees": that breaks the payload.
	body := renderCalendarBody(t, nil)
	raw, ok := body["attendees"].([]any)
	if !ok || len(raw) != 0 {
		t.Errorf("expected empty attendees array, got %#v", body["attendees"])
	}
}

func mergedEmails(objs []map[string]string) []string {
	out := make([]string, 0, len(objs))
	for _, o := range objs {
		out = append(out, o["email"])
	}
	return out
}

func TestMergeCalendarAttendees_AppendsAndDedupes(t *testing.T) {
	// existing attendees come back from Google as {email, responseStatus} objects;
	// new ones are plain emails. The merge must keep existing and add new, once each.
	existing := []any{
		map[string]any{"email": "keep@example.com", "responseStatus": "accepted"},
		map[string]any{"email": "dup@example.com"},
	}
	got := mergedEmails(mergeCalendarAttendees(existing, []any{"dup@example.com", "new@example.com"}))
	want := []string{"keep@example.com", "dup@example.com", "new@example.com"}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
}

func TestBuildCalendarUpdateBody_OmitsEmptyFields(t *testing.T) {
	// Only summary filled — the PATCH must carry summary alone, so the event's
	// other fields stay untouched (no empty "" that would clear them).
	body := map[string]any{}
	if err := json.Unmarshal(buildCalendarUpdateBody(map[string]any{
		"summary":     "New title",
		"description": "",
		"startTime":   "",
		"endTime":     "",
		"timeZone":    "",
	}), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body["summary"] != "New title" {
		t.Errorf("summary missing: %#v", body)
	}
	for _, k := range []string{"description", "start", "end", "location", "attendees"} {
		if _, ok := body[k]; ok {
			t.Errorf("empty field %q should be omitted, got %#v", k, body[k])
		}
	}
}

func TestBuildCalendarUpdateBody_TimeAndAttendees(t *testing.T) {
	body := map[string]any{}
	if err := json.Unmarshal(buildCalendarUpdateBody(map[string]any{
		"startTime": "2026-10-15T15:00:00",
		"endTime":   "2026-10-15T16:00:00",
		"timeZone":  "Asia/Dhaka",
		"attendees": []any{"a@example.com"},
	}), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	start, ok := body["start"].(map[string]any)
	if !ok || start["dateTime"] != "2026-10-15T15:00:00" || start["timeZone"] != "Asia/Dhaka" {
		t.Errorf("start wrong: %#v", body["start"])
	}
	atts, ok := body["attendees"].([]any)
	if !ok || len(atts) != 1 || atts[0].(map[string]any)["email"] != "a@example.com" {
		t.Errorf("attendees wrong: %#v", body["attendees"])
	}
}

func TestMergeCalendarAttendees_NoExisting(t *testing.T) {
	// Event with no current attendees (responseMap found nothing → nil).
	got := mergedEmails(mergeCalendarAttendees(nil, []any{"a@example.com"}))
	if len(got) != 1 || got[0] != "a@example.com" {
		t.Errorf("expected [a@example.com], got %v", got)
	}
}

func TestResolveTemplatePath_EncodesReservedIds(t *testing.T) {
	// A calendarId with "#" (public holiday calendars) must not turn into a URL
	// fragment, and the "?query" tail plus the eventId must survive intact.
	tpl := types.ConnectionTemplate{
		Value: "/{{calendarId}}/events/{{eventId}}?fields=attendees",
		Placeholders: []types.ConnectionPlaceholder{
			{Name: "calendarId", Required: true},
			{Name: "eventId", Required: true},
		},
	}
	vars := map[string]any{
		"calendarId": "en.bd#holiday@group.v.calendar.google.com",
		"eventId":    "20261020_dh1lhflbg6c148eapaod4mqvho",
	}

	got, err := resolveTemplatePath(tpl, vars)
	if err != nil {
		t.Fatalf("resolveTemplatePath error: %v", err)
	}
	if strings.Contains(got, "#") {
		t.Fatalf("raw # left in resolved path, will become a fragment: %s", got)
	}

	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("resolved path does not parse: %v (%s)", err, got)
	}
	if u.Fragment != "" {
		t.Fatalf("unexpected fragment %q from %s", u.Fragment, got)
	}
	if u.Query().Get("fields") != "attendees" {
		t.Fatalf("query tail lost: %s", got)
	}
	if !strings.Contains(u.Path, "en.bd#holiday@group.v.calendar.google.com") {
		t.Fatalf("calendarId not preserved in decoded path: %q", u.Path)
	}
	if !strings.Contains(u.Path, "20261020_dh1lhflbg6c148eapaod4mqvho") {
		t.Fatalf("eventId not preserved in decoded path: %q", u.Path)
	}
}
