<!doctype html>
{{- $rtl := list "ar" "he" "fa" "ur" "ps" "sd" -}}
<html data-color-mode="{{ .theme }}" lang="{{ language }}" dir="{{ if has (language | splitList "-" | first) $rtl }}rtl{{ else }}ltr{{ end }}"{{ with .brandStyle }} style="{{ . }}"{{ end }}>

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
