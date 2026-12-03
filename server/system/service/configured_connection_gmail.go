package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/mail"
	"sort"
	"strings"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

const gmailBaseURL = "https://gmail.googleapis.com/gmail/v1"

// gmailSystemLabels are the system labels a message can be given or relieved
// of, in the order the label picker lists them after the account's own labels.
var gmailSystemLabels = []atypes.SelectItem{
	{Value: "INBOX", Label: "Inbox"},
	{Value: "STARRED", Label: "Starred"},
	{Value: "IMPORTANT", Label: "Important"},
	{Value: "UNREAD", Label: "Unread"},
	{Value: "SPAM", Label: "Spam"},
	{Value: "CATEGORY_PERSONAL", Label: "Category: Personal"},
	{Value: "CATEGORY_SOCIAL", Label: "Category: Social"},
	{Value: "CATEGORY_PROMOTIONS", Label: "Category: Promotions"},
	{Value: "CATEGORY_UPDATES", Label: "Category: Updates"},
	{Value: "CATEGORY_FORUMS", Label: "Category: Forums"},
}

func (svc *configuredConnection) syncGmailLabels(ctx context.Context, cc *types.ConfiguredConnection) error {
	labels, err := listGmailLabels(ctx, google.NewWrapper(gmailBaseURL, cc.ID))
	if err != nil {
		svc.services.logger.Warn("google discovery: gmail labels unavailable",
			zap.Uint64("ccID", cc.ID), zap.Error(err))
		return fmt.Errorf("could not list Gmail labels (is the Gmail API enabled?): %w", err)
	}
	raw, _ := json.Marshal(labels)
	return svc.saveDiscovery(ctx, cc, map[string]json.RawMessage{"labels": raw})
}

// listGmailLabels lists the account's own labels by name, then the system
// labels of gmailSystemLabels the account has.
func listGmailLabels(ctx context.Context, gmail connectionRunner) ([]atypes.SelectItem, error) {
	_, _, body, err := gmail.Run(ctx, "GET", "/users/me/labels", nil, nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Labels []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"labels"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	own := []atypes.SelectItem{}
	system := map[string]bool{}
	for _, l := range resp.Labels {
		if l.Type == "system" {
			system[l.ID] = true
			continue
		}
		own = append(own, atypes.SelectItem{Value: l.ID, Label: l.Name})
	}
	sort.SliceStable(own, func(i, j int) bool {
		return strings.ToLower(own[i].Label) < strings.ToLower(own[j].Label)
	})
	for _, l := range gmailSystemLabels {
		if system[l.Value] {
			own = append(own, l)
		}
	}
	return own, nil
}

// resolveGmailLabel turns a labelId given as a label's name (its Gmail name or
// the picker's label, any case) into that label's ID, from the labels the
// connection's discovery holds. Anything else is left as given.
func resolveGmailLabel(vars map[string]any, discovery map[string]json.RawMessage) {
	given, ok := vars["labelId"].(string)
	if !ok || strings.TrimSpace(given) == "" {
		return
	}
	given = strings.TrimSpace(given)

	labels := append([]atypes.SelectItem{}, gmailSystemLabels...)
	if raw, ok := discovery["labels"]; ok {
		var found []atypes.SelectItem
		if json.Unmarshal(raw, &found) == nil {
			labels = append(found, labels...)
		}
	}

	for _, l := range labels {
		if l.Value == given {
			return
		}
	}
	for _, l := range labels {
		if strings.EqualFold(l.Label, given) || strings.EqualFold(l.Value, given) {
			vars["labelId"] = l.Value
			return
		}
	}
}

// applyMimeReply makes a message a reply to the one whose header list is held
// in vars under rp.Headers: To defaults to its Reply-To or From (its To,
// without rp.Me, when the original is rp.Me's own), Reply all adds its To and
// Cc to the Cc, Subject defaults to "Re: " and its subject, and In-Reply-To
// and References thread it. An original that cannot be read leaves the
// message as it is.
func applyMimeReply(rp *types.ConnectionMimeReply, vars map[string]any, to, subject *string, headers map[string]string) {
	original, ok := vars[rp.Headers]
	if !ok {
		return
	}
	header := func(name string) string {
		list, _ := original.([]any)
		for _, el := range list {
			h, _ := el.(map[string]any)
			if n, _ := h["name"].(string); strings.EqualFold(n, name) {
				v, _ := h["value"].(string)
				return strings.TrimSpace(v)
			}
		}
		return ""
	}

	me := strings.ToLower(strings.TrimSpace(resolveMimeField(rp.Me, vars)))
	all := strings.EqualFold(resolveMimeField(rp.All, vars), "true")

	sender := header("Reply-To")
	if sender == "" {
		sender = header("From")
	}
	origTo := parseAddresses(header("To"))
	ownOriginal := me != "" && containsAddress(parseAddresses(header("From")), me)

	if strings.TrimSpace(*to) == "" {
		if ownOriginal {
			*to = formatAddresses(withoutAddresses(origTo, me))
		}
		if strings.TrimSpace(*to) == "" {
			*to = sender
		}
	}

	if all {
		toAddrs := parseAddresses(*to)
		var cc []*mail.Address
		cc = append(cc, parseAddresses(headers["Cc"])...)
		if !ownOriginal {
			cc = append(cc, origTo...)
		}
		cc = append(cc, parseAddresses(header("Cc"))...)
		skip := map[string]bool{me: true}
		for _, a := range toAddrs {
			skip[strings.ToLower(a.Address)] = true
		}
		var merged []*mail.Address
		for _, a := range cc {
			key := strings.ToLower(a.Address)
			if key == "" || skip[key] {
				continue
			}
			skip[key] = true
			merged = append(merged, a)
		}
		headers["Cc"] = formatAddresses(merged)
	}

	if strings.TrimSpace(*subject) == "" {
		s := header("Subject")
		if !strings.HasPrefix(strings.ToLower(s), "re:") {
			s = strings.TrimSpace("Re: " + s)
		}
		*subject = s
	}

	if id := header("Message-ID"); id != "" {
		headers["In-Reply-To"] = id
		headers["References"] = strings.TrimSpace(header("References") + " " + id)
	}
}

// parseAddresses reads an address list, falling back to its comma-separated
// parts taken as bare addresses when it does not parse.
func parseAddresses(list string) []*mail.Address {
	list = strings.TrimSpace(list)
	if list == "" {
		return nil
	}
	if aa, err := mail.ParseAddressList(list); err == nil {
		return aa
	}
	var out []*mail.Address
	for _, part := range strings.Split(list, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, &mail.Address{Address: part})
		}
	}
	return out
}

func containsAddress(list []*mail.Address, addr string) bool {
	for _, a := range list {
		if strings.EqualFold(a.Address, addr) {
			return true
		}
	}
	return false
}

func withoutAddresses(list []*mail.Address, addr string) []*mail.Address {
	var out []*mail.Address
	for _, a := range list {
		if !strings.EqualFold(a.Address, addr) {
			out = append(out, a)
		}
	}
	return out
}

func formatAddresses(list []*mail.Address) string {
	parts := make([]string, 0, len(list))
	for _, a := range list {
		if a.Name == "" {
			parts = append(parts, a.Address)
		} else {
			parts = append(parts, a.String())
		}
	}
	return strings.Join(parts, ", ")
}

// resolveMimeField resolves a mime_build field, where a placeholder with no
// value stands for nothing.
func resolveMimeField(tpl string, vars map[string]any) string {
	t := types.ConnectionTemplate{Value: tpl}
	for _, m := range placeholderRe.FindAllStringSubmatch(tpl, -1) {
		t.Placeholders = append(t.Placeholders, types.ConnectionPlaceholder{Name: m[1]})
	}
	v, _ := resolveTemplate(t, vars)
	return v
}
