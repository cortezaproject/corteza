{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<form method="POST" action="{{ links.AcceptInvite }}" class="panel-body">
		<h1 class="title">{{ tr "invite.template.title" }}</h1>
		{{ .csrfField }}
		{{ template "form-error" .form.error }}
		<div class="field">
			<label class="label" for="inviteFormEmail">{{ tr "invite.template.form.email.label" }}</label>
			<input
				data-test-id="input-email"
				type="email"
				class="input"
				name="email"
				id="inviteFormEmail"
				readonly
				value="{{ .user.Email }}"
			>
		</div>
		<div class="field">
			<label class="label" for="inviteFormPassword">{{ tr "invite.template.form.new-password.label" }}</label>
			<input
				data-test-id="input-new-password"
				type="password"
				class="input"
				name="password"
				id="inviteFormPassword"
				required
				autocomplete="new-password"
				placeholder="{{ tr "invite.template.form.new-password.placeholder" }}"
			>
		</div>
		<button data-test-id="button-change-password" class="btn btn-primary btn-block" type="submit">
			{{ tr "invite.template.form.buttons.password" }}
		</button>
	</form>
</div>
{{ template "inc_footer.html.tpl" . }}
