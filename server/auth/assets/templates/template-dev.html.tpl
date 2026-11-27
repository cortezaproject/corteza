<!doctype html>
<html lang="en" data-color-mode="light">
	<head>
		<meta charset="utf-8">
		<meta name="viewport" content="width=device-width, initial-scale=1">
		<link href="{{ links.AuthAssets }}/fonts.css" rel="stylesheet">
		<link href="{{ links.AuthAssets }}/style.css?{{ buildtime }}" rel="stylesheet">
		<title>@Human auth templates</title>
		<style>
			body { display: flex; height: 100vh; }
			.dev-list { flex: none; width: 18rem; height: 100vh; overflow: auto; padding: 1rem; border-inline-end: 1px solid var(--auth-line); background: var(--auth-card); }
			.dev-list ul { list-style: none; margin: 0.25rem 0 1rem; padding: 0; }
			.dev-preview { flex: 1; border: 0; height: 100vh; }
		</style>
		<script>
			window.addEventListener('load', function () {
				if (location.hash) document.getElementById('preview').src = location.hash.substring(1)
			})
		</script>
	</head>
	<body>
		<nav class="dev-list">
			{{ range .templates }}
			<code class="help">{{ .Template }}.html.tpl</code>
			<ul>
				{{ range .Scenes }}
				<li>
					<a
						target="preview"
						href="/auth/dev/scenarios?template={{ .Template }}&scene={{ .Name }}"
						onclick="location.hash=this.href"
					>{{ .Name }}</a>
				</li>
				{{ end }}
			</ul>
			{{ end }}
		</nav>
		<iframe name="preview" id="preview" class="dev-preview" src="about:blank"></iframe>
	</body>
</html>
