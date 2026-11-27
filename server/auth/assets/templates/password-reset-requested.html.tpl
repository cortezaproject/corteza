{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<div class="panel-body">
		<h1 class="title">{{ tr "password-reset-requested.template.title" }}</h1>
		<p data-test-id="div-reset-instructions" class="text" role="alert">
			{{ tr "password-reset-requested.template.instructions" }}
		</p>
		<a data-test-id="link-return-to-login-page" class="btn btn-primary btn-block" href="{{ links.Login }}">
			{{ tr "password-reset-requested.template.back" }}
		</a>
	</div>
</div>
{{ template "inc_footer.html.tpl" . }}
