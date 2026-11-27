{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<form method="POST" action="{{ links.ResetPassword }}" class="panel-body">
		<h1 class="title">{{ tr "reset-password.template.title" }}</h1>
		{{ .csrfField }}
		{{ template "form-error" .form.error }}
		<div class="field">
			<label class="label" for="reset-passwordFormEmail">{{ tr "reset-password.template.form.email.label" }}</label>
			<input
				data-test-id="input-email"
				type="email"
				class="input"
				name="email"
				id="reset-passwordFormEmail"
				readonly
				value="{{ .user.Email }}"
			>
		</div>
		<div class="field">
			<label class="label" for="reset-passwordFormPassword">{{ tr "reset-password.template.form.new-password.label" }}</label>
			<input
				data-test-id="input-new-password"
				type="password"
				class="input"
				name="password"
				id="reset-passwordFormPassword"
				required
				autocomplete="new-password"
				placeholder="{{ tr "reset-password.template.form.new-password.placeholder" }}"
			>
		</div>
		<button data-test-id="button-change-password" class="btn btn-primary btn-block" type="submit">
			{{ tr "reset-password.template.form.buttons.change-password" }}
		</button>
	</form>
</div>
{{ template "inc_footer.html.tpl" . }}
