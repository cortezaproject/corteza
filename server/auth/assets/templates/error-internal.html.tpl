{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<div class="panel-body">
		<h1 class="title">{{ tr "error-internal.template.title" }}</h1>
		{{ with .error }}
		<div class="band band-danger" role="alert">{{ . }}</div>
		{{ end }}
		<p class="text">{{ tr "error-internal.template.instructions" }}</p>
		<a class="btn btn-primary btn-block" href="{{ links.Login }}">{{ tr "error-internal.template.back" }}</a>
	</div>
</div>
{{ template "inc_footer.html.tpl" . }}
