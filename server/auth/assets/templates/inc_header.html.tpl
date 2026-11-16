<!doctype html>
{{- $rtl := list "ar" "he" "fa" "ur" "ps" "sd" -}}
{{- $dir := .textDirection -}}
{{- if not $dir }}{{ $dir = ternary "rtl" "ltr" (has (language | splitList "-" | first) $rtl) }}{{ end -}}
<html data-color-mode="{{ .theme }}" lang="{{ language }}" dir="{{ $dir }}"{{ if not .textDirection }} data-dir="system"{{ end }}{{ with .brandStyle }} style="{{ . }}"{{ end }}{{ with .brandStyleDark }} data-dark-style="{{ . }}"{{ end }}>

<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<link rel="preconnect" href="https://fonts.googleapis.com">
	<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
	<link rel="icon" id="favicon" href="{{ default (print links.Assets "/icon.svg") .brandIcon }}">

	<!-- Fonts -->
	<link href="{{ links.AuthAssets }}/fonts.css" rel="stylesheet">

	<!-- Custom CSS -->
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
	<style>
		body {
			font-size: 1rem !important;
			{{ .authBg }}
			background-size: cover;
			background-attachment: fixed;
		}
	</style>
</head>

<body>
	<header>
		{{ if .user }}
		<div class="d-flex justify-content-end align-items-center m-2 auth-topbar">
			<a class="btn btn-light btn-sm" href="{{ links.Base }}">
				{{ tr "inc_header.menu" }}
			</a>
			<a data-test-id="link-redirect-to-profile" class="btn btn-light btn-sm"
			 href="{{ links.Profile }}">
				<span class="auth-topbar-label">{{ tr "inc_header.logged-in-as" }}</span>
				{{ coalesce .user.Name .user.Handle .user.Email }}
			</a>
			<a data-test-id="link-logout" class="btn btn-light btn-sm" href="{{ links.Logout }}">
			 {{ tr "inc_header.logout" }}
			</a>
		</div>
		{{ end }}
	</header>

	<main class="auth">
		<div class="tabs card">
{{ template "inc_nav.html.tpl" . }}
