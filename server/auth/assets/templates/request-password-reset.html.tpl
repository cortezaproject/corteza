{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<form method="POST" action="{{ links.RequestPasswordReset }}" class="panel-body">
		<div>
			<h1 class="title">{{ tr "request-password-reset.template.title" }}</h1>
			<div class="subtitle">{{ tr "request-password-reset.template.subtitle" }}</div>
		</div>
		{{ .csrfField }}
		{{ template "form-error" .form.error }}
		<div class="field">
			<label class="label" for="resetRequestFormEmail">{{ tr "request-password-reset.template.form.email.label" }}</label>
			<input
				data-test-id="input-email"
				type="email"
				class="input"
				name="email"
				id="resetRequestFormEmail"
				required
				placeholder="{{ tr "request-password-reset.template.form.email.placeholder" }}"
				autocomplete="username"
				value="{{ if .form }}{{ .form.email }}{{ end }}"
			>
		</div>
		<button data-test-id="button-password-reset" class="btn btn-primary btn-block" type="submit">
			{{ tr "request-password-reset.template.form.buttons.request" }}
		</button>
	</form>
</div>
<p class="below">{{ tr "request-password-reset.template.links" "signup" links.Signup "login" links.Login }}</p>
{{ template "inc_footer.html.tpl" . }}
