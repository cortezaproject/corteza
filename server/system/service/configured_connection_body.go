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
// JSON parts of a multipart body, a value the template places inside a string
// is escaped for it, and a value that is only an unset optional placeholder
// is left out: an object drops the key, an array the element, and an array
// emptied that way is dropped too. Which parts are JSON is read from the
// template's own header lines. Anywhere else a value is written as given and
// an unset placeholder resolves to "", save that a value in a part's header
// lines may not hold a line break.
func resolveBody(tpl types.ConnectionTemplate, vars map[string]any, contentType string) (string, error) {
	body, err := fillBody(tpl, vars, contentType)
	if err != nil || !strings.Contains(body, unsetField) {
		return body, err
	}

	if pruned, ok := pruneJSONBody(body); ok {
		body = pruned
	}

	return strings.ReplaceAll(body, unsetField, ""), nil
}

// fillBody fills the placeholders of a body template, writing unsetField for
// an unset optional one. A body sent without a content type is JSON, which
// is what the API wrappers then declare.
func fillBody(tpl types.ConnectionTemplate, vars map[string]any, contentType string) (string, error) {
	mediaType, params, err := mime.ParseMediaType(contentType)
	switch {
	case contentType == "", err == nil && isJSONMediaType(mediaType):
		return fillJSON(tpl.Value, tpl.Placeholders, vars)
	case err == nil && strings.HasPrefix(mediaType, "multipart/") && params["boundary"] != "":
		return fillMultipart(tpl, vars, params["boundary"])
	default:
		return fillText(tpl.Value, tpl.Placeholders, vars, nil)
	}
}

// fillMultipart fills a multipart body template part by part. A part's
// header lines are filled as given, refusing a value with a line break; its
// content is JSON when the template's header lines name JSON, with unset
// values dropped, and is otherwise filled as given.
func fillMultipart(tpl types.ConnectionTemplate, vars map[string]any, boundary string) (string, error) {
	delim := "--" + boundary
	parts := strings.Split(tpl.Value, delim)
	for i, part := range parts {
		head, content := splitPart(part)
		isJSON := strings.Contains(strings.ToLower(head), "json")

		head, err := fillHeaderLines(head, tpl.Placeholders, vars)
		if err != nil {
			return "", err
		}
		if !isJSON {
			if content, err = fillText(content, tpl.Placeholders, vars, nil); err != nil {
				return "", err
			}
			parts[i] = head + content
			continue
		}

		if content, err = fillJSON(content, tpl.Placeholders, vars); err != nil {
			return "", err
		}
		if strings.Contains(content, unsetField) {
			trimmed := strings.TrimRight(content, "\r\n")
			if pruned, ok := pruneJSONBody(trimmed); ok {
				content = pruned + content[len(trimmed):]
			}
		}
		parts[i] = head + content
	}
	return strings.Join(parts, delim), nil
}

// splitPart splits a multipart part into its header lines, up to and
// including the blank line, and its content. A stretch with no blank line,
// such as the text after the closing delimiter, is all content.
func splitPart(part string) (head, content string) {
	sep := strings.Index(part, "\r\n\r\n")
	if sep < 0 {
		return "", part
	}
	return part[:sep+4], part[sep+4:]
}

// fillHeaderLines fills the placeholders of a part's header lines, refusing
// a value with a line break, which would start a header line of its own.
func fillHeaderLines(text string, placeholders []types.ConnectionPlaceholder, vars map[string]any) (string, error) {
	var (
		out  strings.Builder
		last int
	)
	for _, at := range placeholderRe.FindAllStringSubmatchIndex(text, -1) {
		out.WriteString(text[last:at[0]])
		v, err := fillText(text[at[0]:at[1]], placeholders, vars, nil)
		if err != nil {
			return "", err
		}
		if strings.ContainsAny(v, "\r\n") {
			return "", fmt.Errorf("%s: a value in a part's header lines cannot hold a line break", text[at[2]:at[3]])
		}
		out.WriteString(v)
		last = at[1]
	}
	out.WriteString(text[last:])
	return out.String(), nil
}

// fillJSON fills the placeholders of JSON text. A value that lands inside a
// string is escaped for it; one that stands alone is written as given, being
// JSON itself: a number, a list, an object.
func fillJSON(text string, placeholders []types.ConnectionPlaceholder, vars map[string]any) (string, error) {
	var (
		out      strings.Builder
		inString bool
		last     int
	)
	for _, at := range placeholderRe.FindAllStringIndex(text, -1) {
		inString = endsInJSONString(text[last:at[0]], inString)
		out.WriteString(text[last:at[0]])

		var escape func(string) string
		if inString {
			escape = jsonStringEscape
		}
		v, err := fillText(text[at[0]:at[1]], placeholders, vars, escape)
		if err != nil {
			return "", err
		}
		out.WriteString(v)
		last = at[1]
	}
	out.WriteString(text[last:])
	return out.String(), nil
}

// fillText fills the placeholders of text, passing each value through escape
// when one is given.
func fillText(text string, placeholders []types.ConnectionPlaceholder, vars map[string]any, escape func(string) string) (string, error) {
	return resolveTemplateMarked(types.ConnectionTemplate{Value: text, Placeholders: placeholders}, vars, escape, unsetField)
}

// endsInJSONString reports whether a stretch of JSON text ends inside a
// string, given whether it started in one.
func endsInJSONString(text string, inString bool) bool {
	for i := 0; i < len(text); i++ {
		switch {
		case text[i] == '"':
			inString = !inString
		case text[i] == '\\' && inString:
			i++
		}
	}
	return inString
}

// jsonStringEscape writes s as the inside of a JSON string, without the
// quotes around it.
func jsonStringEscape(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if enc.Encode(s) != nil {
		return s
	}
	quoted := strings.TrimSuffix(buf.String(), "\n")
	return quoted[1 : len(quoted)-1]
}

// isJSONMediaType reports whether a media type carries JSON.
func isJSONMediaType(mediaType string) bool {
	return mediaType == "application/json" || strings.HasSuffix(mediaType, "+json")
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
	case isJSONMediaType(mediaType):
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
