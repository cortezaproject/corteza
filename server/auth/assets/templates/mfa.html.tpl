{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<div class="panel-body">
		<h1 class="title">{{ tr "mfa.template.title" }}</h1>

		{{ if .emailOtpPending }}
		<form class="form-stack" method="POST" action="{{ links.Mfa }}">
			{{ .csrfField }}
			<p class="text">{{ tr "mfa.template.email.instructions" }}</p>
			{{ with .form.emailOtpError }}
			<div class="band band-danger" role="alert">{{ . }}</div>
			{{ end }}
			<div class="field">
				<label class="label" for="mfaFormEmailCode">{{ tr "mfa.template.email.code" }}</label>
				<input
					type="text"
					inputmode="numeric"
					required
					class="input input-code mfa-code-mask"
					name="code"
					id="mfaFormEmailCode"
					maxlength="7"
					minlength="6"
					placeholder="000 000"
					autocomplete="one-time-code"
				>
			</div>
			<button class="btn btn-primary btn-block" name="action" value="verifyEmailOtp" type="submit">
				{{ tr "mfa.template.email.verify" }}
			</button>
			<a href="{{ links.Mfa }}?action=resendEmailOtp" class="btn btn-block">
				{{ tr "mfa.template.email.resend" }}
			</a>
		</form>
		{{ else if not .emailOtpDisabled }}
		<p class="confirmed"><span class="icon-ok">{{ template "icon-check-circle" }}</span> {{ tr "mfa.template.email.confirmed" }}</p>
		{{ end }}

		{{ if .totpPending }}
		<form class="form-stack" method="POST" action="{{ links.Mfa }}">
			{{ .csrfField }}
			<p class="text">{{ tr "mfa.template.totp.instructions" }}</p>
			{{ with .form.totpError }}
			<div class="band band-danger" role="alert">{{ . }}</div>
			{{ end }}
			<div class="field">
				<label class="label" for="mfaFormTotpCode">{{ tr "mfa.template.totp.code" }}</label>
				<input
					type="text"
					inputmode="numeric"
					required
					class="input input-code mfa-code-mask"
					name="code"
					id="mfaFormTotpCode"
					maxlength="7"
					minlength="6"
					placeholder="000 000"
					autocomplete="one-time-code"
				>
			</div>
			<button class="btn btn-primary btn-block" type="submit" name="action" value="verifyTotp">
				{{ tr "mfa.template.totp.verify" }}
			</button>
		</form>
		{{ else if and (not .totpDisabled) (not .totpPending) (not .totpUnconfigured) }}
		<p class="confirmed"><span class="icon-ok">{{ template "icon-check-circle" }}</span> {{ tr "mfa.template.totp.confirmed" }}</p>
		{{ end }}
	</div>
</div>
<p class="below"><a data-test-id="link-logout" href="{{ links.Logout }}">{{ tr "mfa.template.sign-out" }}</a></p>
{{ template "inc_footer.html.tpl" . }}
