{{ template "inc_header.html.tpl" set (set . "activeNav" "security") "layout" "account" }}
{{ if .settings.LocalEnabled }}
<div class="panel">
	<div class="row-item">
		<span class="tile">{{ template "icon-lock" }}</span>
		<div class="row-text">
			<h2 class="panel-title">{{ tr "security.template.password.title" }}</h2>
			<div class="panel-description">{{ tr "security.template.password.description" }}</div>
		</div>
		<a data-test-id="link-change-password" class="btn btn-sm" href="{{ links.ChangePassword }}">
			{{ tr "security.template.password.change-link" }}
		</a>
	</div>
</div>
{{ end }}

<form method="POST" action="{{ links.Security }}" class="panel">
	{{ .csrfField }}
	<div class="panel-head">
		<span class="tile">{{ template "icon-shield" }}</span>
		<div class="panel-head-text">
			<h2 class="panel-title">{{ tr "security.template.mfa.title" }}</h2>
			<div class="panel-description">{{ tr "security.template.mfa.description" }}</div>
		</div>
	</div>
	{{ if or .settings.MultiFactor.TOTP.Enabled .settings.MultiFactor.EmailOTP.Enabled }}
	{{ if .settings.MultiFactor.TOTP.Enabled }}
	<div class="row-item">
		<div class="row-text">
			<div class="row-title">
				{{ tr "security.template.mfa.totp.title" }}
				{{ if .totpEnforced }}
				<span class="pill pill-ok">{{ tr "security.template.mfa.on" }}</span>
				{{ else }}
				<span class="pill">{{ tr "security.template.mfa.off" }}</span>
				{{ end }}
			</div>
			<div class="panel-description">
				{{ tr "security.template.mfa.totp.description" }}
				{{ if .settings.MultiFactor.TOTP.Enforced }}{{ tr "security.template.mfa.required" }}{{ end }}
			</div>
		</div>
		{{ if .totpEnforced }}
		{{ if not .settings.MultiFactor.TOTP.Enforced }}
		<button data-test-id="button-disable-totp" name="action" value="disableTOTP" class="btn btn-sm btn-danger">
			{{ tr "security.template.mfa.totp.disable" }}
		</button>
		{{ end }}
		{{ else }}
		<button data-test-id="button-configure-totp" name="action" value="configureTOTP" class="btn btn-sm btn-primary">
			{{ tr "security.template.mfa.totp.configure" }}
		</button>
		{{ end }}
	</div>
	{{ end }}

	{{ if .settings.MultiFactor.EmailOTP.Enabled }}
	<div class="row-item">
		<div class="row-text">
			<div class="row-title">
				{{ tr "security.template.mfa.email.title" }}
				{{ if .emailOtpEnforced }}
				<span class="pill pill-ok">{{ tr "security.template.mfa.on" }}</span>
				{{ else }}
				<span class="pill">{{ tr "security.template.mfa.off" }}</span>
				{{ end }}
			</div>
			<div class="panel-description">
				{{ tr "security.template.mfa.email.description" }}
				{{ if .settings.MultiFactor.EmailOTP.Enforced }}{{ tr "security.template.mfa.required" }}{{ end }}
			</div>
		</div>
		{{ if .emailOtpEnforced }}
		{{ if not .settings.MultiFactor.EmailOTP.Enforced }}
		<button data-test-id="button-disable-email-otp" name="action" value="disableEmailOTP" class="btn btn-sm btn-danger">
			{{ tr "security.template.mfa.email.disable" }}
		</button>
		{{ end }}
		{{ else }}
		<button data-test-id="button-enable-email-otp" name="action" value="enableEmailOTP" class="btn btn-sm btn-primary">
			{{ tr "security.template.mfa.email.enable" }}
		</button>
		{{ end }}
	</div>
	{{ end }}
	{{ else }}
	<div class="row-item">
		<p class="text muted" role="alert">{{ tr "security.template.mfa.all-disabled" }}</p>
	</div>
	{{ end }}
</form>
{{ template "inc_footer.html.tpl" . }}
