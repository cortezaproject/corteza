{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<div class="panel-body">
		<div>
			<h1 class="title login-title">{{ tr "login.template.title" }}</h1>
			<div class="subtitle">{{ tr "login.template.subtitle" }}</div>
		</div>

		{{ if .settings.LocalEnabled }}
		<form method="POST" action="{{ links.Login }}" class="form-stack">
			{{ .csrfField }}
			{{ template "form-error" .form.error }}
			<div class="field">
				<label class="label" for="loginFormEmail">{{ tr "login.template.form.email.label" }}</label>
				<input
					data-test-id="input-email"
					type="email"
					class="input"
					name="email"
					id="loginFormEmail"
					required
					placeholder="{{ tr "login.template.form.email.placeholder" }}"
					value="{{ if .form }}{{ .form.email }}{{ end }}"
					autocomplete="username"
				>
			</div>
			{{ if not .form.splitCredentialsCheck }}
			<div class="field">
				<div class="label">
					<label for="loginFormPassword">{{ tr "login.template.form.password.label" }}</label>
					{{ if .settings.PasswordResetEnabled }}
					<a data-test-id="link-request-password-reset" href="{{ links.RequestPasswordReset }}">
						{{ tr "login.template.links.request-password-reset" }}
					</a>
					{{ end }}
				</div>
				<input
					data-test-id="input-password"
					type="password"
					class="input"
					name="password"
					id="loginFormPassword"
					required
					placeholder="{{ tr "login.template.form.password.placeholder" }}"
					autocomplete="current-password"
				>
			</div>
			{{ if .enableRememberMe }}
			<label class="switch-row" for="loginFormKeepSession">
				<span>{{ tr "login.template.form.keep-session" }}</span>
				<input
					data-test-id="checkbox-keep-session"
					class="switch-input"
					type="checkbox"
					role="switch"
					name="keep-session"
					value="true"
					id="loginFormKeepSession"
					checked
				>
				<span class="switch" aria-hidden="true"></span>
			</label>
			{{ end }}
			<button data-test-id="button-login" class="btn btn-primary btn-block" type="submit">
				{{ tr "login.template.form.button.login" }}
			</button>
			{{ else }}
			<button
				data-test-id="button-continue"
				class="btn btn-primary btn-block"
				name="keep-session"
				value="true"
				type="submit"
			>
				{{ tr "login.template.form.button.continue" }}
			</button>
			{{ end }}
		</form>
		{{ end }}

		{{ $external := and .settings.ExternalEnabled .providers }}
		{{ if $external }}
		{{ if .settings.LocalEnabled }}
		<div class="divider">{{ tr "login.template.or" }}</div>
		{{ end }}
		<div class="stack">
			{{ range .providers }}
			<a href="{{ links.External }}/{{ .Handle }}" class="btn btn-block">
				{{ tr "login.template.links.external.login-with" "idp" (coalesce .Label .Handle) }}
			</a>
			{{ end }}
		</div>
		{{ end }}

		{{ if not (or .settings.LocalEnabled $external) }}
		<p class="text">{{ tr "login.template.disabled" }}</p>
		{{ end }}
	</div>
</div>
{{ if and .settings.LocalEnabled .settings.SignupEnabled }}
<p class="below">
	{{ tr "login.template.links.signup-question" }}
	<a data-test-id="link-signup" href="{{ links.Signup }}">{{ tr "login.template.links.signup" }}</a>
</p>
{{ end }}
{{ template "inc_footer.html.tpl" . }}
