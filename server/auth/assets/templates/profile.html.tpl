{{ template "inc_header.html.tpl" set (set . "activeNav" "profile") "layout" "account" }}
<form
	method="POST"
	action="{{ links.Profile }}"
	enctype="multipart/form-data"
	id="profile-form"
	class="shell-form"
>
	{{ .csrfField }}
	{{ template "form-error" .form.error }}

	<div class="panel">
		<div class="panel-head">
			<span class="tile">{{ template "icon-id-card" }}</span>
			<div class="panel-head-text">
				<h2 class="panel-title">{{ tr "profile.template.about.title" }}</h2>
				<div class="panel-description">{{ tr "profile.template.about.description" }}</div>
			</div>
		</div>
		<div class="panel-grid">
			<div class="field">
				<div class="label">
					<label for="profileFormEmail">{{ tr "profile.template.form.email.label" }}</label>
					{{ if .emailUnconfirmed }}
					<span class="pill pill-warn">{{ tr "profile.template.form.email.not-verified" }}</span>
					{{ end }}
				</div>
				<input
					data-test-id="input-email"
					type="email"
					class="input"
					name="email"
					id="profileFormEmail"
					autocomplete="username"
					readonly
					value="{{ .form.email }}"
				>
				{{ if .emailUnconfirmed }}
				<div class="help">
					{{ tr "profile.template.form.email.resend-confirmation-link" "link" links.PendingEmailConfirmation }}
				</div>
				{{ end }}
			</div>

			<div class="field">
				<label class="label" for="profileFormName">{{ tr "profile.template.form.name.label" }}</label>
				<input
					data-test-id="input-name"
					type="text"
					class="input"
					name="name"
					id="profileFormName"
					placeholder="{{ tr "profile.template.form.name.placeholder" }}"
					value="{{ .form.name }}"
					autocomplete="name"
				>
			</div>

			<div class="field">
				<label class="label" for="profileFormHandle">{{ tr "profile.template.form.handle.label" }}</label>
				<input
					data-test-id="input-handle"
					type="text"
					class="input handle-mask"
					name="handle"
					id="profileFormHandle"
					placeholder="{{ tr "profile.template.form.handle.placeholder" }}"
					value="{{ .form.handle }}"
					autocomplete="nickname"
				>
			</div>

			{{ if .avatarEnabled }}
			<div class="field">
				<span class="label">{{ tr "profile.template.form.avatar.label" }}</span>
				<div class="cluster">
					{{ if .isAvatar }}
					<span class="avatar"><img src="{{ .form.avatarUrl }}" alt=""></span>
					{{ else }}
					<span
						class="avatar"
						id="avatarInitials"
						{{ if .form.initialBgColor }}style="background-color: {{ .form.initialBgColor }}; color: {{ .form.initialTextColor }};"{{ end }}
					>{{ .form.initials }}</span>
					{{ end }}
					<label for="avatar" class="btn btn-sm">{{ tr "profile.template.form.avatar.upload" }}</label>
					<input id="avatar" name="avatar" value="avatar" type="file" class="sr-only" accept="image/*">
					{{ if .isUploadedAvatar }}
					<button name="avatar-delete" value="avatar-delete" class="btn btn-sm btn-danger">
						{{ tr "profile.template.form.avatar.delete" }}
					</button>
					{{ end }}
				</div>
			</div>
			{{ end }}
		</div>
	</div>

	<div class="panel">
		<div class="panel-head">
			<span class="tile">{{ template "icon-sun" }}</span>
			<div class="panel-head-text">
				<h2 class="panel-title">{{ tr "profile.template.display.title" }}</h2>
				<div class="panel-description">{{ tr "profile.template.display.description" }}</div>
			</div>
		</div>
		<div class="panel-grid">
			<input type="hidden" name="displayShown" value="1">
			<div class="field">
				<label class="label" for="profileFormTheme">{{ tr "profile.template.form.theme.label" }}</label>
				<select data-test-id="select-theme" class="input" name="theme" id="profileFormTheme">
					<option value="" {{ if not .form.theme }}selected{{ end }}>{{ tr "profile.template.form.theme.system" }}</option>
					<option value="light" {{ if eq .form.theme "light" }}selected{{ end }}>{{ tr "profile.template.form.theme.light" }}</option>
					<option value="dark" {{ if eq .form.theme "dark" }}selected{{ end }}>{{ tr "profile.template.form.theme.dark" }}</option>
				</select>
			</div>

			<div class="field">
				<label class="label" for="profileFormPreferredLanguage">{{ tr "profile.template.form.preferred-language.label" }}</label>
				<select data-test-id="select-language" class="input" name="preferredLanguage" id="profileFormPreferredLanguage">
					{{ $prefLang := .form.preferredLanguage }}
					<option value="" {{ if not $prefLang }}selected{{ end }}>{{ tr "profile.template.form.preferred-language.system" }}</option>
					{{ range .languages }}
					<option value="{{ .Tag }}" {{ if eq $prefLang .Tag.String }}selected{{ end }}>
						{{ .LocalizedName }} ({{ .Name }})
					</option>
					{{ end }}
				</select>
			</div>

			<div class="field">
				<label class="label" for="profileFormTextDirection">{{ tr "profile.template.form.text-direction.label" }}</label>
				<select data-test-id="select-text-direction" class="input" name="textDirection" id="profileFormTextDirection">
					<option value="" {{ if not .form.textDirection }}selected{{ end }}>{{ tr "profile.template.form.text-direction.system" }}</option>
					<option value="ltr" {{ if eq .form.textDirection "ltr" }}selected{{ end }}>{{ tr "profile.template.form.text-direction.ltr" }}</option>
					<option value="rtl" {{ if eq .form.textDirection "rtl" }}selected{{ end }}>{{ tr "profile.template.form.text-direction.rtl" }}</option>
				</select>
			</div>
		</div>
		<div class="panel-body">
			<input type="hidden" name="mentionEmailsShown" value="1">
			<label class="toggle-card" for="profileFormMentionEmails">
				<span class="toggle-card-text">
					<span class="label">{{ tr "profile.template.form.mention-emails.label" }}</span>
					<span class="help">{{ tr "profile.template.form.mention-emails.description" }}</span>
				</span>
				<input
					data-test-id="checkbox-mention-emails"
					class="switch-input"
					type="checkbox"
					role="switch"
					name="mentionEmails"
					value="1"
					id="profileFormMentionEmails"
					{{ if eq .form.mentionEmails "1" }}checked{{ end }}
				>
				<span class="switch" aria-hidden="true"></span>
			</label>
		</div>
	</div>
</form>
{{ template "inc_footer.html.tpl" . }}
