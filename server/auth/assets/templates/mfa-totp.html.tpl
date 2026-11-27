{{ template "inc_header.html.tpl" set . "layout" "medium" }}
<div class="panel">
	<div class="panel-head">
		<span class="tile">{{ template "icon-mobile" }}</span>
		<div class="panel-head-text">
			<h1 class="panel-title">{{ tr "mfa-totp.template.title" }}</h1>
			<div class="panel-description">{{ tr "mfa-totp.template.description" }}</div>
		</div>
	</div>
	<div data-test-id="div-configure-TOTP" class="setup">
		<div class="stack">
			{{ if .enforced }}
			<p data-test-id="p-enforced-TOTP" class="band band-danger">{{ tr "mfa-totp.template.enforced" }}</p>
			{{ end }}
			<ol class="steps">
				<li>
					{{ tr "mfa-totp.template.step-install"
						"lastpass" "https://lastpass.com/auth/"
						"android" "https://play.google.com/store/apps/details?id=com.google.android.apps.authenticator2"
						"iphone" "https://apps.apple.com/us/app/google-authenticator/id388497605"
						"authy" "https://authy.com" }}
				</li>
				<li>{{ tr "mfa-totp.template.step-scan" }}</li>
				<li>{{ tr "mfa-totp.template.step-enter" }}</li>
			</ol>
		</div>
		<form class="stack" method="POST" action="{{ links.MfaTotpNewSecret }}">
			{{ .csrfField }}
			<div class="cluster">
				<img class="qr" alt="{{ tr "mfa-totp.template.qr" }}" src="{{ if .devQRImage }}{{ .devQRImage }}{{ else }}{{ links.MfaTotpQRImage }}{{ end }}">
				<div class="field grow">
					<span class="label">{{ tr "mfa-totp.template.key" }}</span>
					<span class="value">{{ .secret }}</span>
				</div>
			</div>
			{{ with .form.error }}
			<div class="band band-danger" role="alert">{{ . }}</div>
			{{ end }}
			<div class="field">
				<label class="label" for="totpFormCode">{{ tr "mfa.template.totp.code" }}</label>
				<input
					type="text"
					inputmode="numeric"
					required
					class="input input-code mfa-code-mask"
					name="code"
					id="totpFormCode"
					maxlength="7"
					minlength="6"
					placeholder="000 000"
					autocomplete="one-time-code"
				>
			</div>
			<div class="cluster">
				<button
					data-test-id="button-submit"
					class="btn btn-primary grow"
					name="keep-session"
					value="true"
					type="submit"
				>
					{{ tr "mfa-totp.template.form.button" }}
				</button>
				{{ if not .enforced }}
				<a class="btn btn-text" href="{{ links.Security }}">{{ tr "mfa-totp.template.form.cancel" }}</a>
				{{ end }}
			</div>
		</form>
	</div>
</div>
{{ template "inc_footer.html.tpl" . }}
