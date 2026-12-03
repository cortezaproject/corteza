{{ template "inc_header.html.tpl" . }}
{{- with .signIn }}
<div class="panel" data-test-id="connection-oauth2" data-ok="{{ .ok }}">
	<div class="panel-body">
		{{- if .ok }}
		<p><span class="pill pill-ok">{{ tr "connection-oauth2.template.signed-in.pill" }}</span></p>
		<h1 class="title" role="status">{{ .title }}</h1>
		<p class="text">{{ with .account }}{{ . }} {{ end }}{{ tr "connection-oauth2.template.signed-in.closes" }}</p>
		<button type="button" class="btn btn-block" data-close>{{ tr "connection-oauth2.template.close" }}</button>
		{{- else }}
		<p><span class="pill pill-danger">{{ tr "connection-oauth2.template.failed.pill" }}</span></p>
		<h1 class="title">{{ .title }}</h1>
		<div class="band band-danger" role="alert" data-test-id="connection-oauth2-reason">{{ .reason }}</div>
		<button type="button" class="btn btn-primary btn-block" data-close>{{ tr "connection-oauth2.template.close" }}</button>
		{{- end }}
	</div>
</div>
<script>
	// Tells the console that opened this window how the sign-in went; a
	// signed-in window then closes itself. A window nobody opened keeps its page
	// and has no Close button, since a browser refuses to close it.
	(function () {
		var result = {
			type: 'human:connection-oauth2',
			ok: {{ .ok }},
			configuredConnectionID: {{ .configuredConnectionID }},
			reason: {{ .reason }}
		}
		var close = document.querySelector('[data-close]')

		if (!window.opener) {
			close.remove()
			return
		}

		try {
			window.opener.postMessage(result, '*')
		} catch (e) {}

		close.addEventListener('click', function () { window.close() })
		if (result.ok) {
			setTimeout(function () { window.close() }, 1200)
		}
	})()
</script>
{{- end }}
{{ template "inc_footer.html.tpl" . }}
