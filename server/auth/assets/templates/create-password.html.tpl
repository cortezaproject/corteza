{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<form method="POST" action="{{ links.CreatePassword }}" class="panel-body">
		<h1 class="title">{{ tr "create-password.template.title" }}</h1>
		{{ .csrfField }}
		{{ template "form-error" .form.error }}
		<div class="field">
			<label class="label" for="createPasswordFormEmail">{{ tr "create-password.template.form.email.label" }}</label>
			<input
				data-test-id="input-email"
				type="email"
				class="input"
				name="email"
				id="createPasswordFormEmail"
				readonly
				value="{{ .user.Email }}"
			>
		</div>
		<div class="field">
			<label class="label" for="createPasswordFormPassword">{{ tr "create-password.template.form.password.label" }}</label>
			<input
				data-test-id="input-password"
				type="password"
				class="input"
				name="password"
				id="createPasswordFormPassword"
				required
				autocomplete="new-password"
				placeholder="{{ tr "create-password.template.form.password.placeholder" }}"
			>
		</div>
		<button data-test-id="button-create-password" class="btn btn-primary btn-block" type="submit">
			{{ tr "create-password.template.form.button.create-password" }}
		</button>
	</form>
</div>
{{ template "inc_footer.html.tpl" . }}
