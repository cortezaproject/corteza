package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/mail"
	"sort"
	"strings"
	"unicode"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
	xhtml "golang.org/x/net/html"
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

// Selectors that read a Gmail message's body (format=full) off its MIME
// parts: the text part, else the HTML part as text; and the HTML part.
const (
	mailBodyTextSelector = "$bodyText"
	mailBodyHTMLSelector = "$bodyHtml"
)

// isMailBodySelector reports whether a selector is $bodyText or $bodyHtml.
func isMailBodySelector(selector []string) bool {
	return len(selector) == 1 && (selector[0] == mailBodyTextSelector || selector[0] == mailBodyHTMLSelector)
}

// mailBodyValue reads the body a mail body selector names off a Gmail
// message resource.
func mailBodyValue(message any, selector []string) string {
	text, html := gmailMessageBody(message)
	if selector[0] == mailBodyHTMLSelector {
		return html
	}
	return text
}

// gmailMessageBody decodes a Gmail message's first text/plain and first
// text/html part, walking nested multiparts and skipping attachments and
// attached messages. Without a text part the text is the HTML's. Bytes that
// are not UTF-8 are dropped.
func gmailMessageBody(message any) (text, html string) {
	m, _ := message.(map[string]any)
	var walk func(part map[string]any)
	walk = func(part map[string]any) {
		if part == nil {
			return
		}
		mimeType, _ := part["mimeType"].(string)
		mimeType = strings.ToLower(mimeType)
		body, _ := part["body"].(map[string]any)
		if filename, _ := part["filename"].(string); filename != "" {
			return
		}
		if id, _ := body["attachmentId"].(string); id != "" {
			return
		}
		switch mimeType {
		case "message/rfc822":
			return
		case "text/plain", "text/html":
			data, _ := body["data"].(string)
			decoded := decodeGmailData(data)
			if mimeType == "text/plain" && text == "" {
				text = strings.ReplaceAll(decoded, "\r\n", "\n")
			}
			if mimeType == "text/html" && html == "" {
				html = decoded
			}
			return
		}
		parts, _ := part["parts"].([]any)
		for _, p := range parts {
			pm, _ := p.(map[string]any)
			walk(pm)
		}
	}
	payload, _ := m["payload"].(map[string]any)
	walk(payload)
	if text == "" && html != "" {
		text = htmlToText(html)
	}
	return text, html
}

// decodeGmailData decodes a part's base64url body data, padded or not.
func decodeGmailData(data string) string {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(data, "="))
	if err != nil {
		return ""
	}
	return strings.ToValidUTF8(string(raw), "")
}

var (
	htmlSkipped = map[string]bool{"head": true, "style": true, "script": true, "title": true, "template": true}
	htmlBlocks  = map[string]bool{
		"address": true, "article": true, "aside": true, "blockquote": true, "dd": true, "div": true,
		"dl": true, "dt": true, "fieldset": true, "figure": true, "footer": true, "form": true,
		"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true, "header": true,
		"hr": true, "li": true, "main": true, "nav": true, "ol": true, "p": true, "pre": true,
		"section": true, "table": true, "tr": true, "ul": true,
	}
)

// htmlToText is an HTML body as plain text: block elements on lines of their
// own, a paragraph or <br><br> as one blank line, list items marked "- ".
func htmlToText(src string) string {
	root, err := xhtml.Parse(strings.NewReader(src))
	if err != nil {
		return ""
	}
	var (
		b       strings.Builder
		pending int
	)
	breakLines := func(n int) {
		if b.Len() > 0 && pending < n {
			pending = n
		}
	}
	write := func(s string) {
		if strings.TrimSpace(s) == "" && (b.Len() == 0 || pending > 0) {
			return
		}
		if pending > 0 {
			b.WriteString(strings.Repeat("\n", min(pending, 2)))
			pending = 0
		}
		b.WriteString(s)
	}
	var walk func(n *xhtml.Node)
	walk = func(n *xhtml.Node) {
		tag := ""
		if n.Type == xhtml.ElementNode {
			tag = strings.ToLower(n.Data)
			switch {
			case htmlSkipped[tag]:
				return
			case tag == "br":
				if b.Len() > 0 {
					pending++
				}
			case tag == "p":
				breakLines(2)
			case htmlBlocks[tag]:
				breakLines(1)
			case tag == "td" || tag == "th":
				write(" ")
			}
			if tag == "li" {
				write("- ")
			}
		}
		if n.Type == xhtml.TextNode {
			write(collapseSpace(n.Data))
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		if tag == "p" {
			breakLines(2)
		} else if htmlBlocks[tag] {
			breakLines(1)
		}
	}
	walk(root)

	lines := strings.Split(b.String(), "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// collapseSpace folds each run of whitespace into one space.
func collapseSpace(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !space {
				b.WriteByte(' ')
			}
			space = true
			continue
		}
		space = false
		b.WriteRune(r)
	}
	return b.String()
}

// Selectors that read a Gmail message's attachments (format=full): their
// names, types and sizes; or the files themselves, all of them or, with a
// name after the selector, the first of that name.
const (
	mailAttachmentsSelector     = "$attachments"
	mailAttachmentFilesSelector = "$attachmentFiles"
)

// isMailAttachmentsSelector reports whether a selector is $attachments.
func isMailAttachmentsSelector(selector []string) bool {
	return len(selector) == 1 && selector[0] == mailAttachmentsSelector
}

// isMailAttachmentFilesSelector reports whether a selector starts at
// $attachmentFiles.
func isMailAttachmentFilesSelector(selector []string) bool {
	return len(selector) > 0 && selector[0] == mailAttachmentFilesSelector
}

// gmailAttachmentPart is one attachment of a Gmail message.
type gmailAttachmentPart struct {
	name, mimeType, attachmentID, data string
	size                               int64
	inline                             bool
}

// gmailAttachments lists a message's named parts, walking nested multiparts.
// A part shown in the body (Content-Disposition inline with a Content-ID, such
// as a signature logo) is marked inline.
func gmailAttachments(message any) (out []gmailAttachmentPart) {
	m, _ := message.(map[string]any)
	var walk func(part map[string]any)
	walk = func(part map[string]any) {
		if part == nil {
			return
		}
		body, _ := part["body"].(map[string]any)
		if name, _ := part["filename"].(string); name != "" {
			p := gmailAttachmentPart{name: name}
			p.mimeType, _ = part["mimeType"].(string)
			p.attachmentID, _ = body["attachmentId"].(string)
			p.data, _ = body["data"].(string)
			p.size = jsonInt(body["size"])
			var disposition, contentID string
			headers, _ := part["headers"].([]any)
			for _, h := range headers {
				hm, _ := h.(map[string]any)
				name, _ := hm["name"].(string)
				value, _ := hm["value"].(string)
				switch strings.ToLower(name) {
				case "content-disposition":
					disposition = strings.ToLower(strings.TrimSpace(value))
				case "content-id":
					contentID = value
				}
			}
			p.inline = strings.HasPrefix(disposition, "inline") && contentID != ""
			out = append(out, p)
			return
		}
		parts, _ := part["parts"].([]any)
		for _, p := range parts {
			pm, _ := p.(map[string]any)
			walk(pm)
		}
	}
	payload, _ := m["payload"].(map[string]any)
	walk(payload)
	return out
}

// mailAttachmentsValue is the $attachments list: each attachment's name,
// type and size, inline images left out.
func mailAttachmentsValue(message any) []any {
	out := []any{}
	for _, p := range gmailAttachments(message) {
		if p.inline {
			continue
		}
		out = append(out, map[string]any{"name": p.name, "mimeType": p.mimeType, "size": p.size})
	}
	return out
}

// gmailAttachmentFiles fetches a message's attachments and saves each as a
// file: with a name, the first part of that name (inline ones included);
// without, every attachment but the inline images.
func gmailAttachmentFiles(ctx context.Context, execute func(ctx context.Context, method, path string, headers map[string][]string, payload []byte) (int, map[string][]string, []byte, error), message any, name string) ([]expr.TypedValue, error) {
	m, _ := message.(map[string]any)
	messageID, _ := m["id"].(string)

	var out []expr.TypedValue
	for _, p := range gmailAttachments(message) {
		if name != "" && p.name != name || name == "" && p.inline {
			continue
		}
		if p.size > connectorFileMax {
			return nil, connectorFileTooBig(ConnectorFile{Name: p.name, Content: make([]byte, p.size)})
		}
		data := p.data
		if p.attachmentID != "" {
			status, headers, body, err := execute(ctx, "GET", "/users/me/messages/"+messageID+"/attachments/"+p.attachmentID, nil, nil)
			if err != nil {
				return nil, fmt.Errorf("attachment %q: %w", p.name, err)
			}
			if err = checkHTTPResponse(status, headers, body); err != nil {
				return nil, fmt.Errorf("attachment %q: %w", p.name, err)
			}
			var att struct {
				Data string `json:"data"`
			}
			if err = json.Unmarshal(body, &att); err != nil {
				return nil, fmt.Errorf("attachment %q: %w", p.name, err)
			}
			data = att.Data
		}
		content, err := decodeBase64Any(data)
		if err != nil {
			return nil, fmt.Errorf("attachment %q: %w", p.name, err)
		}
		f, err := saveConnectorFile(ctx, ConnectorFile{Name: p.name, MimeType: p.mimeType, Content: content})
		if err != nil {
			return nil, err
		}
		out = append(out, f)
		if name != "" {
			break
		}
	}
	return out, nil
}

// mailAttachmentFilesOutput reads a $attachmentFiles output: a Boolean says
// whether the named attachment is there, an Integer how many files there
// are, an Attachment the first file, and anything else the list.
func mailAttachmentFilesOutput(field types.ConnectionOperationOutputField, files []expr.TypedValue) (any, error) {
	switch field.Type {
	case "Boolean":
		return len(files) > 0, nil
	case "Integer":
		return int64(len(files)), nil
	case connectorFileType:
		if len(files) == 0 {
			return nil, nil
		}
		return files[0], nil
	}
	return expr.NewArray(files)
}

// jsonInt reads a JSON number decoded either as float64 or, with UseNumber
// (as the poll decodes), as json.Number.
func jsonInt(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	}
	return 0
}
