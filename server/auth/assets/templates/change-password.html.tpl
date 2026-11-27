{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<form method="POST" action="{{ links.ChangePassword }}" class="panel-body">
		<h1 class="title">{{ tr "change-password.template.title" }}</h1>
		{{ .csrfField }}
		{{ template "form-error" .form.error }}
		<div class="field">
			<label class="label" for="changePasswordFormEmail">{{ tr "change-password.template.form.email.label" }}</label>
			<input
				data-test-id="input-email"
				type="email"
				class="input"
				name="email"
				id="changePasswordFormEmail"
				readonly
				autocomplete="username"
				value="{{ .user.Email }}"
			>
		</div>
		<div class="field">
			<label class="label" for="changePasswordFormOld">{{ tr "change-password.template.form.old-password.label" }}</label>
			<input
				data-test-id="input-old-password"
				type="password"
				class="input"
				name="oldPassword"
				id="changePasswordFormOld"
				required
				autocomplete="current-password"
				placeholder="{{ tr "change-password.template.form.old-password.placeholder" }}"
			>
		</div>
		<div class="field">
			<label class="label" for="changePasswordFormNew">{{ tr "change-password.template.form.new-password.label" }}</label>
			<input
				data-test-id="input-new-password"
				type="password"
				class="input"
				name="newPassword"
				id="changePasswordFormNew"
				required
				autocomplete="new-password"
				placeholder="{{ tr "change-password.template.form.new-password.placeholder" }}"
			>
		</div>
		<button data-test-id="button-change-password" class="btn btn-primary btn-block" type="submit">
			{{ tr "change-password.template.form.button.change-password" }}
		</button>
	</form>
</div>
<p class="below"><a href="{{ links.Security }}">{{ tr "change-password.template.back" }}</a></p>
{{ template "inc_footer.html.tpl" . }}
