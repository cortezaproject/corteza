{{ template "inc_header.html.tpl" set (set . "activeNav" "clients") "layout" "account" }}
<form method="POST" action="{{ links.AuthorizedClients }}" class="panel">
	{{ .csrfField }}
	{{ range .authorizedClients }}
	<div class="row-item">
		<div class="row-text">
			<div class="row-title">{{ .Name }}</div>
			<div class="panel-description">
				{{ tr "authorized-clients.template.list.authorized-on" }}
				<time datetime="{{ .ConfirmedAt | date "2006-01-02T15:04:05Z07:00" }}">{{ .ConfirmedAt | date "Mon, 02 Jan 2006 15:04 MST" }}</time>
			</div>
		</div>
		<button data-test-id="button-revoke-access" type="submit" name="revoke" value="{{ .ID }}" class="btn btn-sm btn-danger">
			{{ tr "authorized-clients.template.list.buttons.revoke" }}
		</button>
	</div>
	{{ else }}
	<div class="row-item">
		<p data-test-id="text-empty-list" class="text muted">{{ tr "authorized-clients.template.list.empty" }}</p>
	</div>
	{{ end }}
</form>
{{ template "inc_footer.html.tpl" . }}
