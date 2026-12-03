package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/system/types"
)

type (
	// ConnectorFile is a file a connector operation sends or receives.
	ConnectorFile struct {
		Name     string
		MimeType string
		Content  []byte
	}

	// ConnectorFileStore keeps the files connector operations receive as
	// @Human attachments, and opens the attachments they send.
	ConnectorFileStore interface {
		// Save stores a file and returns it as the TAQ's Attachment value.
		Save(ctx context.Context, f ConnectorFile) (expr.TypedValue, error)
		// Open reads the files a value names: an attachment, a list of them,
		// or a comma-separated list of attachment IDs.
		Open(ctx context.Context, v any) ([]ConnectorFile, error)
	}
)

// connectorFileMax is the largest file an operation sends or receives:
// Gmail's own attachment limit.
const connectorFileMax = 25 << 20

// connectorFileType is the operation input and output type of a file.
const connectorFileType = "Attachment"

// fileSelector is the output selector that saves the response body as a file.
const fileSelector = "$file"

var connectorFiles ConnectorFileStore

// SetConnectorFiles sets where connector operations keep and find files.
func SetConnectorFiles(s ConnectorFileStore) { connectorFiles = s }

// isFileSelector reports whether a selector is $file.
func isFileSelector(selector []string) bool {
	return len(selector) == 1 && selector[0] == fileSelector
}

// connectorFileTooBig is the reason a file over connectorFileMax is refused.
func connectorFileTooBig(f ConnectorFile) error {
	return fmt.Errorf("%s is %.1f MB, and connector operations take files of at most %d MB", fileLabel(f.Name), float64(len(f.Content))/(1<<20), connectorFileMax>>20)
}

func fileLabel(name string) string {
	if name == "" {
		return "the file"
	}
	return fmt.Sprintf("%q", name)
}

// openFileInputs reads the files of every Attachment input the caller gave.
// For an input X, {{X}} becomes the first file's content as base64, and
// {{XName}} and {{XType}} its name and type unless the caller gave them; the
// files themselves are returned by input name, for mime_build.
func openFileInputs(ctx context.Context, op types.ConnectionOperation, vars map[string]any) (map[string][]ConnectorFile, error) {
	files := map[string][]ConnectorFile{}
	for _, ip := range op.Input {
		if ip.Type != connectorFileType {
			continue
		}
		v, ok := vars[ip.Name]
		if !ok || blankVar(v) {
			delete(vars, ip.Name)
			continue
		}
		if connectorFiles == nil {
			return nil, fmt.Errorf("%s: files are not available on this server", ip.Name)
		}
		ff, err := connectorFiles.Open(ctx, v)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ip.Name, err)
		}
		for i := range ff {
			if len(ff[i].Content) > connectorFileMax {
				return nil, connectorFileTooBig(ff[i])
			}
			if ff[i].MimeType == "" {
				ff[i].MimeType = sniffFileType(ff[i])
			}
		}
		files[ip.Name] = ff
		delete(vars, ip.Name)
		if len(ff) == 0 {
			continue
		}
		vars[ip.Name] = base64.StdEncoding.EncodeToString(ff[0].Content)
		for suffix, value := range map[string]string{"Name": ff[0].Name, "Type": ff[0].MimeType} {
			if cur, ok := vars[ip.Name+suffix]; !ok || blankVar(cur) {
				vars[ip.Name+suffix] = value
			}
		}
	}
	return files, nil
}

// sniffFileType is a file's type from its name, else from its first bytes.
func sniffFileType(f ConnectorFile) string {
	if i := strings.LastIndex(f.Name, "."); i >= 0 {
		if t := mime.TypeByExtension(f.Name[i:]); t != "" {
			return t
		}
	}
	return http.DetectContentType(f.Content)
}

// fileOutput saves the response body as the file of a $file output. Its name
// and type come from the output's meta.fileName and meta.fileType templates,
// else the type from the response's Content-Type. No content is no file.
func fileOutput(ctx context.Context, field types.ConnectionOperationOutputField, respBody []byte, respHeaders map[string][]string, vars map[string]any) (any, error) {
	if len(respBody) == 0 {
		return nil, nil
	}

	f := ConnectorFile{
		Name:     metaTemplate(field.Meta, "fileName", vars),
		MimeType: metaTemplate(field.Meta, "fileType", vars),
		Content:  respBody,
	}
	if f.MimeType == "" {
		f.MimeType, _, _ = mime.ParseMediaType(headerValue(respHeaders, "Content-Type"))
	}
	f.Name = withExtension(f.Name, f.MimeType)
	return saveConnectorFile(ctx, f)
}

// saveConnectorFile stores a received file, refusing one over the limit.
func saveConnectorFile(ctx context.Context, f ConnectorFile) (expr.TypedValue, error) {
	if len(f.Content) > connectorFileMax {
		return nil, connectorFileTooBig(f)
	}
	if connectorFiles == nil {
		return nil, fmt.Errorf("files are not available on this server")
	}
	if f.Name == "" {
		f.Name = "file"
	}
	return connectorFiles.Save(ctx, f)
}

// metaTemplate resolves a meta value written as a template, such as
// "{{fileName}}"; a placeholder with no value leaves it empty.
func metaTemplate(meta map[string]any, key string, vars map[string]any) string {
	tpl, _ := meta[key].(string)
	if tpl == "" {
		return ""
	}
	v, err := resolveTemplateMarked(types.ConnectionTemplate{Value: tpl}, vars, nil, "")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(v)
}

// decodeBase64Any decodes base64 in either alphabet, padded or not.
func decodeBase64Any(s string) ([]byte, error) {
	s = strings.TrimRight(strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == ' ' {
			return -1
		}
		return r
	}, s), "=")
	if strings.ContainsAny(s, "-_") {
		return base64.RawURLEncoding.DecodeString(s)
	}
	return base64.RawStdEncoding.DecodeString(s)
}

// writeMIMEAttachment adds a file to a multipart message as a base64
// attachment part, its name RFC 2231 encoded when it is not ASCII.
func writeMIMEAttachment(mw *multipart.Writer, f ConnectorFile) error {
	name := f.Name
	if name == "" {
		name = "attachment"
	}
	contentType := f.MimeType
	if contentType == "" {
		contentType = sniffFileType(f)
	}
	if mt, params, err := mime.ParseMediaType(contentType); err == nil {
		params["name"] = name
		contentType = mime.FormatMediaType(mt, params)
	}
	w, err := mw.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {contentType},
		"Content-Disposition":       {mime.FormatMediaType("attachment", map[string]string{"filename": name})},
		"Content-Transfer-Encoding": {"base64"},
	})
	if err != nil {
		return err
	}
	enc := base64.StdEncoding.EncodeToString(f.Content)
	for len(enc) > 76 {
		if _, err = w.Write([]byte(enc[:76] + "\r\n")); err != nil {
			return err
		}
		enc = enc[76:]
	}
	_, err = w.Write([]byte(enc + "\r\n"))
	return err
}

// outputsBodyFile reports whether an operation saves its response body as a
// file, so a response that is not text or JSON is no error.
func outputsBodyFile(op types.ConnectionOperation) bool {
	for _, o := range op.Output {
		if isFileSelector(o.Selector) {
			return true
		}
	}
	return false
}

// inputParamTypes are the types an operation input accepts. A file input
// takes the IDs an upload leaves (first, the type a typed-in value is sent
// as), an attachment, or a list of them.
func inputParamTypes(t string) []string {
	if t == connectorFileType {
		return []string{"String", connectorFileType, "Array"}
	}
	return []string{normalizeParamType(t)}
}

// applyFileInputs draws a file input as the Attach Files field: one file, or
// several when the input's meta says multiple.
func applyFileInputs(segments []atypes.ConstructSegment, op types.ConnectionOperation) {
	for _, ip := range op.Input {
		if ip.Type != connectorFileType {
			continue
		}
		typ := "AttachmentUploadSingle"
		if multiple, _ := ip.Meta["multiple"].(bool); multiple {
			typ = "AttachmentUpload"
		}
		setInputTypeByArgument(segments, ip.Name, typ)
	}
}

// fileExtensions are the extensions of the formats Google exports to, where
// the MIME table's first pick would be another (.asc for text, say).
var fileExtensions = map[string]string{
	"application/pdf":           ".pdf",
	"text/plain":                ".txt",
	"text/csv":                  ".csv",
	"text/tab-separated-values": ".tsv",
	"text/html":                 ".html",
	"text/markdown":             ".md",
	"application/rtf":           ".rtf",
	"application/zip":           ".zip",
	"application/epub+zip":      ".epub",
	"image/png":                 ".png",
	"image/jpeg":                ".jpg",
	"image/svg+xml":             ".svg",
	"application/vnd.oasis.opendocument.text":                                   ".odt",
	"application/vnd.oasis.opendocument.spreadsheet":                            ".ods",
	"application/vnd.oasis.opendocument.presentation":                           ".odp",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   ".docx",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         ".xlsx",
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": ".pptx",
}

// withExtension adds the extension of a file's type to a name that has none
// of its own, so an exported Google Doc "Plan" saved as PDF is "Plan.pdf". A
// dot in a name ("Plan v1.2") is not taken for an extension unless it is one
// of a known type.
func withExtension(name, mimeType string) string {
	if name == "" || mimeType == "" {
		return name
	}
	if i := strings.LastIndex(name, "."); i >= 0 && mime.TypeByExtension(strings.ToLower(name[i:])) != "" {
		return name
	}
	ext := fileExtensions[mimeType]
	if ext == "" {
		if exts, _ := mime.ExtensionsByType(mimeType); len(exts) > 0 {
			ext = exts[0]
		}
	}
	return name + ext
}
