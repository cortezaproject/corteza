{{ template "inc_header.html.tpl" set (set . "activeNav" "sessions") "layout" "account" }}
<form method="POST" action="{{ links.Sessions }}" id="sessions-all-form" hidden>
	{{ .csrfField }}
</form>
{{ range .sessions }}
<div class="panel">
	<div class="panel-top">
		<h2 class="panel-title">
			{{- $browser := browserName .UserAgent -}}
			{{- $system := browserSystem .UserAgent -}}
			{{- if and $browser $system }}{{ tr "sessions.template.list.browser-on" "browser" $browser "system" $system }}
			{{- else if or $browser $system }}{{ print $browser $system }}
			{{- else }}{{ tr "sessions.template.list.unknown-browser" }}
			{{- end -}}
		</h2>
		{{ if .Current }}
		<span class="pill pill-ok">{{ tr "sessions.template.list.current" }}</span>
		{{ else if .Expired }}
		<span class="pill pill-warn">{{ tr "sessions.template.list.expired" }}</span>
		{{ else if eq .ExpiresIn 0 }}
		<span class="pill pill-warn">{{ tr "sessions.template.list.today" }}</span>
		{{ end }}
	</div>
	<div class="facts">
		<div class="field">
			<span class="label">{{ tr "sessions.template.list.authorized-on" }}</span>
			<time class="value" datetime="{{ .CreatedAt | date "2006-01-02T15:04:05Z07:00" }}">{{ .CreatedAt | date "Mon, 02 Jan 2006 15:04 MST" }}</time>
		</div>
		<div class="field">
			<span class="label">{{ tr "sessions.template.list.expires" }}</span>
			<span class="value">
				<time datetime="{{ .ExpiresAt | date "2006-01-02T15:04:05Z07:00" }}">{{ .ExpiresAt | date "Mon, 02 Jan 2006 15:04 MST" }}</time>
				{{- if not .Expired }}
				{{- if eq .ExpiresIn 1 }} · {{ tr "sessions.template.list.tomorrow" }}
				{{- else if gt .ExpiresIn 1 }} · {{ tr "sessions.template.list.soon" "days" .ExpiresIn }}
				{{- end }}
				{{- end }}
			</span>
		</div>
		<div class="field">
			<span class="label">{{ tr "sessions.template.list.ip-address" }}</span>
			<span class="value">{{ .RemoteAddr }}{{ if and .SameRemoteAddr (not .Current) }} · {{ tr "sessions.template.list.same-machine" }}{{ end }}</span>
		</div>
		<div class="field">
			<span class="label">{{ tr "sessions.template.list.browser" }}</span>
			<span class="help">{{ .UserAgent }}{{ if and .SameUserAgent (not .Current) }} · {{ tr "sessions.template.list.same-browser" }}{{ end }}</span>
		</div>
	</div>
</div>
{{ end }}
{{ template "inc_footer.html.tpl" . }}
