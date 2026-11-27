<!doctype html>
{{- $rtl := list "ar" "he" "fa" "ur" "ps" "sd" -}}
{{- $dir := .textDirection -}}
{{- if not $dir }}{{ $dir = ternary "rtl" "ltr" (has (language | splitList "-" | first) $rtl) }}{{ end -}}
{{- $layout := default "card" .layout -}}
<html data-color-mode="{{ .theme }}" lang="{{ language }}" dir="{{ $dir }}"{{ if not .textDirection }} data-dir="system"{{ end }}{{ with .brandStyle }} style="{{ . }}"{{ end }}{{ with .brandStyleDark }} data-dark-style="{{ . }}"{{ end }}>

<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<link rel="icon" id="favicon" href="{{ default (print links.Assets "/icon.svg") .brandIcon }}">

	<link href="{{ links.AuthAssets }}/fonts.css" rel="stylesheet">
	<link href="/custom.css" rel="stylesheet">
	<link href="{{ links.AuthAssets }}/style.css?{{ buildtime }}" rel="stylesheet">

	<title>@Human</title>
	<script>
		// The system's direction and colour scheme, where the user picked neither
		(function () {
			var html = document.documentElement

			if (html.dataset.dir === 'system') {
				try {
					var locale = new Intl.Locale(new Intl.DateTimeFormat().resolvedOptions().locale)
					var info = (locale.getTextInfo && locale.getTextInfo()) || locale.textInfo
					var rtl = ['ar', 'he', 'fa', 'ur', 'ps', 'sd']
					html.dir = info && info.direction ? info.direction : rtl.indexOf(locale.language) >= 0 ? 'rtl' : 'ltr'
				} catch (e) {}
			}

			if (html.dataset.colorMode !== 'system') return

			var light = html.getAttribute('style') || ''
			var media = window.matchMedia('(prefers-color-scheme: dark)')
			var apply = function () {
				var dark = media.matches
				html.dataset.colorMode = dark ? 'dark' : 'light'
				html.setAttribute('style', dark && html.dataset.darkStyle ? html.dataset.darkStyle : light)
				document.querySelectorAll('img[data-dark-src]').forEach(function (img) {
					img.src = dark ? img.dataset.darkSrc : img.dataset.lightSrc
				})
			}

			apply()
			document.addEventListener('DOMContentLoaded', apply)
			media.addEventListener('change', apply)
		})()
	</script>
	{{- with .authBg }}
	<style>
		body {
			{{ . }}
			background-size: cover;
			background-attachment: fixed;
		}
	</style>
	{{- end }}
</head>

<body{{ if .authBg }} class="has-background"{{ end }}>
{{- if eq $layout "card" }}
	<main class="stage">
		{{ template "logo" . }}
{{- else }}
	{{- if .user }}
	{{- $name := coalesce .user.Name .user.Handle .user.Email }}
	<header class="topbar">
		{{ template "logo" . }}
		<div class="topbar-actions">
			<a class="btn btn-sm" href="{{ links.Base }}">{{ tr "inc_header.menu" }}</a>
			<a data-test-id="link-logout" class="btn btn-sm btn-text" href="{{ links.Logout }}">{{ tr "inc_header.logout" }}</a>
			<a
				data-test-id="link-redirect-to-profile"
				class="avatar"
				href="{{ links.Profile }}"
				title="{{ tr "inc_header.logged-in-as" }} {{ $name }}"
				aria-label="{{ tr "inc_header.logged-in-as" }} {{ $name }}"
			>{{ initials $name }}</a>
		</div>
	</header>
	{{- end }}
	<main class="shell{{ if ne $layout "account" }} shell-medium{{ end }}">
		{{- if not .user }}
		<div class="cluster cluster-center">{{ template "logo" . }}</div>
		{{- end }}
		{{- if eq $layout "account" }}
		{{ template "inc_nav.html.tpl" . }}
		{{- end }}
{{- end }}
