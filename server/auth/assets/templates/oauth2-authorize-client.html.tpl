{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<form action="{{ links.OAuth2AuthorizeClient }}" method="POST" class="panel-body">
		{{ .csrfField }}
		<div>
			<h1 class="title">{{ tr "oauth2-authorize-client.template.title" "client" (coalesce .client.Name "") }}</h1>
			<div class="subtitle">{{ tr "inc_header.logged-in-as" }} {{ coalesce .user.Name .user.Handle .user.Email }}</div>
		</div>
		{{ if .invalidUser }}
		<div class="band band-danger" role="alert">
			{{ tr "oauth2-authorize-client.template.errors.invalid-user" "link" links.Profile }}
		</div>
		{{ end }}
		<p class="text">{{ tr "oauth2-authorize-client.template.form.question-for-client" "client" (coalesce .client.Name "") }}</p>
		<div class="cluster">
			<button
				data-test-id="button-allow"
				type="submit"
				name="allow"
				{{ if .disabled }}disabled{{ end }}
				class="btn btn-primary grow"
			>
				{{ tr "oauth2-authorize-client.template.form.buttons.allow" }}
			</button>
			<button data-test-id="button-deny" type="submit" name="deny" class="btn btn-danger grow">
				{{ tr "oauth2-authorize-client.template.form.buttons.deny" }}
			</button>
		</div>
	</form>
</div>
<p class="below">
	{{ tr "oauth2-authorize-client.template.links.mistake-question" }}
	<a data-test-id="link-logout" href="{{ links.Logout }}">{{ tr "oauth2-authorize-client.template.links.mistake" }}</a>
</p>
{{ template "inc_footer.html.tpl" . }}
