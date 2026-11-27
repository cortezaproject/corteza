{{- $activeNav := default "" .activeNav -}}
{{- $who := default "" (coalesce .user.Name .user.Handle) -}}
<div class="panel account-head">
	<div class="panel-head">
		<span class="tile tile-primary">{{ template "icon-user" }}</span>
		<div class="panel-head-text">
			<h1 class="panel-title">{{ tr "inc_nav.template.title" }}</h1>
			<div class="panel-description">
				{{ $who }}{{ with .user.Email }}{{ if $who }} · {{ end }}{{ . }}{{ end }}
			</div>
		</div>
		{{- if eq $activeNav "profile" }}
		{{- with .user.UpdatedAt }}
		<span class="help">{{ tr "inc_nav.template.saved" "at" (date "02 Jan 2006 15:04" .) }}</span>
		{{- end }}
		<button
			data-test-id="button-submit"
			type="submit"
			form="profile-form"
			class="btn btn-sm btn-primary"
		>
			{{ tr "profile.template.form.buttons.submit" }}
		</button>
		{{- else if and (eq $activeNav "sessions") .sessions (gt (len .sessions) 1) }}
		<button
			data-test-id="button-logout-from-everywhere"
			type="submit"
			form="sessions-all-form"
			name="delete-all-but-current"
			value="true"
			class="btn btn-sm btn-danger"
		>
			{{ tr "sessions.template.delete-all" }}
		</button>
		{{- end }}
	</div>
	<nav class="tabs" aria-label="{{ tr "inc_nav.template.title" }}">
		<a
			data-test-id="link-tab-profile"
			class="tab"
			{{ if eq $activeNav "profile" }}aria-current="page"{{ end }}
			href="{{ links.Profile }}"
		>{{ tr "inc_nav.template.class.your-profile" }}</a>
		<a
			data-test-id="link-tab-security"
			class="tab"
			{{ if eq $activeNav "security" }}aria-current="page"{{ end }}
			href="{{ links.Security }}"
		>{{ tr "inc_nav.template.class.security" }}</a>
		<a
			data-test-id="link-tab-login-session"
			class="tab"
			{{ if eq $activeNav "sessions" }}aria-current="page"{{ end }}
			href="{{ links.Sessions }}"
		>{{ tr "inc_nav.template.class.login-session" }}</a>
		<a
			data-test-id="link-tab-authorized-clients"
			class="tab"
			{{ if eq $activeNav "clients" }}aria-current="page"{{ end }}
			href="{{ links.AuthorizedClients }}"
		>{{ tr "inc_nav.template.class.authorized-clients" }}</a>
	</nav>
</div>
