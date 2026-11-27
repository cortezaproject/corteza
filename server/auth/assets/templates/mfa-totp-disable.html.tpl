{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<form class="panel-body" method="POST" action="{{ links.MfaTotpDisable }}">
		{{ .csrfField }}
		<h1 class="title">{{ tr "mfa-totp-disable.template.title" }}</h1>
		<p class="text">{{ tr "mfa-totp-disable.template.instructions" }}</p>
		{{ with .form.error }}
		<div class="band band-danger" role="alert">{{ . }}</div>
		{{ end }}
		<div class="field">
			<label class="label" for="totpDisableFormCode">{{ tr "mfa.template.totp.code" }}</label>
			<input
				type="text"
				inputmode="numeric"
				required
				class="input input-code mfa-code-mask"
				name="code"
				id="totpDisableFormCode"
				maxlength="7"
				minlength="6"
				placeholder="000 000"
				autocomplete="one-time-code"
			>
		</div>
		<button class="btn btn-danger btn-block" name="keep-session" value="true" type="submit">
			{{ tr "mfa-totp-disable.template.button.remove" }}
		</button>
	</form>
</div>
<p class="below"><a href="{{ links.Security }}">{{ tr "change-password.template.back" }}</a></p>
{{ template "inc_footer.html.tpl" . }}
