{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<form method="POST" action="{{ links.Signup }}" class="panel-body">
		<h1 class="title">{{ tr "signup.template.title" }}</h1>
		{{ .csrfField }}
		{{ template "form-error" .form.error }}
		<div class="field">
			<label class="label" for="signupFormEmail">{{ tr "signup.template.form.email.label" }}</label>
			<input
				data-test-id="input-email"
				type="email"
				class="input"
				name="email"
				id="signupFormEmail"
				required
				placeholder="{{ tr "signup.template.form.email.placeholder" }}"
				autocomplete="username"
				value="{{ .form.email }}"
			>
		</div>
		<div class="field">
			<label class="label" for="signupFormPassword">{{ tr "signup.template.form.password.label" }}</label>
			<input
				data-test-id="input-password"
				type="password"
				class="input"
				name="password"
				id="signupFormPassword"
				required
				placeholder="{{ tr "signup.template.form.password.placeholder" }}"
				autocomplete="new-password"
			>
		</div>
		<div class="field">
			<label class="label" for="signupFormName">{{ tr "signup.template.form.name.label" }}</label>
			<input
				data-test-id="input-name"
				type="text"
				class="input"
				name="name"
				id="signupFormName"
				placeholder="{{ tr "signup.template.form.name.placeholder" }}"
				value="{{ .form.name }}"
				autocomplete="name"
			>
		</div>
		<button id="submit" data-test-id="button-submit" class="btn btn-primary btn-block" type="submit">
			{{ tr "signup.template.form.button.sign-up" }}
		</button>
	</form>
</div>
<p class="below">{{ tr "signup.template.log-in" "link" links.Login }}</p>
{{ template "inc_footer.html.tpl" . }}
