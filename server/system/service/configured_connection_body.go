package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime"
	"strings"

	"github.com/crusttech/human/server/system/types"
)

// unsetField stands in for an optional placeholder left unset while a body
// is resolved; resolveBody removes the JSON value it fills.
const unsetField = "⁣human-unset⁣"

// resolveBody resolves a request body template. In a JSON body, and in the
// JSON parts of a multipart body, a value that is only an unset optional
// placeholder is left out: an object drops the key, an array the element,
// and an array emptied that way is dropped too. Anywhere else an unset
// placeholder resolves to "".
func resolveBody(tpl types.ConnectionTemplate, vars map[string]any, contentType string) (string, error) {
	body, err := resolveTemplateMarked(tpl, vars, nil, unsetField)
	if err != nil || !strings.Contains(body, unsetField) {
		return body, err
	}

	if pruned, ok := pruneJSONBody(body); ok {
		body = pruned
	} else if mediaType, params, e := mime.ParseMediaType(contentType); e == nil && strings.HasPrefix(mediaType, "multipart/") && params["boundary"] != "" {
		body = pruneMultipartBody(body, params["boundary"])
	}

	return strings.ReplaceAll(body, unsetField, ""), nil
}

// pruneJSONBody drops unset values from a JSON document; ok is false when the
// body is not JSON.
func pruneJSONBody(body string) (string, bool) {
	dec := json.NewDecoder(strings.NewReader(body))
	dec.UseNumber()

	var doc any
	if dec.Decode(&doc) != nil || dec.More() {
		return "", false
	}

	doc, _ = pruneUnset(doc)

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if enc.Encode(doc) != nil {
		return "", false
	}
	return strings.TrimSuffix(buf.String(), "\n"), true
}

// pruneUnset removes unset values from a decoded JSON value; keep is false
// when the value itself is unset.
func pruneUnset(v any) (out any, keep bool) {
	switch t := v.(type) {
	case string:
		return t, t != unsetField
	case map[string]any:
		for k, el := range t {
			if el, keep := pruneUnset(el); keep {
				t[k] = el
			} else {
				delete(t, k)
			}
		}
		return t, true
	case []any:
		kept := make([]any, 0, len(t))
		for _, el := range t {
			if el, keep := pruneUnset(el); keep {
				kept = append(kept, el)
			}
		}
		return kept, len(kept) > 0 || len(t) == 0
	default:
		return v, true
	}
}

// pruneMultipartBody drops unset values from each part of a multipart body
// whose content type is JSON, leaving the rest of the body as written.
func pruneMultipartBody(body, boundary string) string {
	delim := "--" + boundary
	parts := strings.Split(body, delim)
	for i, part := range parts {
		sep := strings.Index(part, "\r\n\r\n")
		if sep < 0 || !strings.Contains(strings.ToLower(part[:sep]), "json") {
			continue
		}
		content := part[sep+4:]
		trimmed := strings.TrimRight(content, "\r\n")
		if pruned, ok := pruneJSONBody(trimmed); ok {
			parts[i] = part[:sep+4] + pruned + content[len(trimmed):]
		}
	}
	return strings.Join(parts, delim)
}

// headerValue is the first value of a header, matched case-insensitively.
func headerValue(headers map[string][]string, name string) string {
	for k, vv := range headers {
		if strings.EqualFold(k, name) && len(vv) > 0 {
			return vv[0]
		}
	}
	return ""
}

// textResponse reads a response whose content type is not JSON: text comes
// back as {content, contentType}; anything else is refused, since an
// operation returns text only. ok is false for JSON or no content type.
func textResponse(headers map[string][]string, body []byte) (map[string]any, bool, error) {
	mediaType, _, err := mime.ParseMediaType(headerValue(headers, "Content-Type"))
	if err != nil {
		return nil, false, nil
	}
	switch {
	case mediaType == "application/json" || strings.HasSuffix(mediaType, "+json"):
		return nil, false, nil
	case strings.HasPrefix(mediaType, "text/"),
		mediaType == "application/xml" || strings.HasSuffix(mediaType, "+xml"),
		mediaType == "application/rtf":
		return map[string]any{"content": strings.TrimPrefix(string(body), "\ufeff"), "contentType": mediaType}, true, nil
	default:
		return nil, true, fmt.Errorf("the response is a file of type %s, and operations return text only: ask for a text format such as text/plain, text/csv or text/html", mediaType)
	}
}

// resolveSelector fills the {{name}} placeholders in a selector's segments,
// such as the value of a filter (items[title={{title}}]). A segment whose
// placeholder has no value is left as written, so it matches nothing.
func resolveSelector(selector []string, vars map[string]any) []string {
	out := make([]string, len(selector))
	for i, seg := range selector {
		out[i] = seg
		if strings.Contains(seg, "{{") {
			if v, err := resolveTemplate(types.ConnectionTemplate{Value: seg}, vars); err == nil {
				out[i] = v
			}
		}
	}
	return out
}

// isStepValueSelector reports whether a selector starts at "$name": a value a
// step's responseMap set, rather than the last response. $rows, $bodyText,
// $bodyHtml, $file, $attachments and $attachmentFiles are not.
func isStepValueSelector(selector []string) bool {
	return len(selector) > 0 && strings.HasPrefix(selector[0], "$") && !isSheetRowsSelector(selector) && !isMailBodySelector(selector) &&
		!isFileSelector(selector) && !isMailAttachmentsSelector(selector) && !isMailAttachmentFilesSelector(selector)
}

// stepValueOutput reads an output whose selector starts at "$name". A Boolean
// output says whether that value is there: false when no step set it.
func stepValueOutput(field types.ConnectionOperationOutputField, vars map[string]any) (any, bool) {
	if !isStepValueSelector(field.Selector) {
		return nil, false
	}
	v := extractByPath(vars[field.Selector[0][1:]], resolveSelector(field.Selector[1:], vars))
	if field.Type != "Boolean" {
		return v, true
	}
	if b, ok := v.(bool); ok {
		return b, true
	}
	return v != nil && varString(v) != "", true
}
