package service

import "strings"

const driveFolderMimeType = "application/vnd.google-apps.folder"

// prepareDriveVars resolves what Drive's flat templates cannot: driveQuery,
// the files.list q expression Find Files sends, and a share with anyone with
// the link, which takes no email, notification or message.
func prepareDriveVars(vars map[string]any) {
	vars["driveQuery"] = driveSearchQuery(varString(vars["nameContains"]), varString(vars["folderId"]), varString(vars["kind"]))

	if varString(vars["shareWith"]) == "anyone" {
		vars["emailAddress"] = ""
		vars["notify"] = ""
		vars["message"] = ""
	}
}

// driveSearchQuery is a Drive files.list q expression: name contains the
// text, directly inside the folder, of the kind (files, folders, any), never
// in the bin. A blank text or folder adds no clause.
func driveSearchQuery(name, folder, kind string) string {
	var clauses []string
	if name = strings.TrimSpace(name); name != "" {
		clauses = append(clauses, "name contains "+driveQuote(name))
	}
	if folder = strings.TrimSpace(folder); folder != "" {
		clauses = append(clauses, driveQuote(folder)+" in parents")
	}
	switch kind {
	case "files":
		clauses = append(clauses, "mimeType != "+driveQuote(driveFolderMimeType))
	case "folders":
		clauses = append(clauses, "mimeType = "+driveQuote(driveFolderMimeType))
	}
	clauses = append(clauses, "trashed = false")
	return strings.Join(clauses, " and ")
}

// driveQuote is a string literal of Drive's query language.
func driveQuote(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}
