{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<div class="panel-body">
		{{ if .form.error }}
		<h1 class="title">{{ tr "error-internal.template.title" }}</h1>
		{{ template "form-error" .form.error }}
		{{ else }}
		<h1 class="title" role="status">{{ tr "logout.template.log-out" }}</h1>
		<p class="text">{{ tr "logout.template.instructions" }}</p>
		{{ end }}
		<a data-test-id="link-login" class="btn btn-primary btn-block" href="{{ .link }}">
			{{ tr "logout.template.log-in" }}
		</a>
	</div>
</div>
{{ template "inc_footer.html.tpl" . }}
