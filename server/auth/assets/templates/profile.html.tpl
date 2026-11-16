{{ template "inc_header.html.tpl" set . "activeNav" "profile" }}
<div class="card-body p-0">
	<form
		method="POST"
		action="{{ links.Profile }}"
        enctype="multipart/form-data"
		class="p-3"
	>
		{{ .csrfField }}

		{{ if .form.error }}
		<div
            data-test-id="error"
            class="text-danger mb-4 font-weight-bold"
            role="alert"
        >
			{{ .form.error }}
		</div>
		{{ end }}

        <div class="mb-3">
            <label for="profileFormEmail">{{ tr "profile.template.form.email.label" }}</label>
            <input
                data-test-id="input-email"
                type="email"
                class="form-control"
                name="email"
                id="profileFormEmail"
                placeholder="email@domain.ltd"
                autocomplete="username"
                readonly
                value="{{ .form.email }}"
                aria-label="{{ tr "profile.template.form.email.label" }}"
            >
            <div>
                {{ if .emailUnconfirmed }}
                <div class="form-text text-danger">
                	{{ tr "profile.template.form.email.resend-confirmation-link" "link" links.PendingEmailConfirmation }}
                </div>
                {{ end }}
            </div>
        </div>

		<div class="mb-3">
			<label for="profileFormName">{{ tr "profile.template.form.name.label" }}</label>
            <input
                data-test-id="input-name"
                type="text"
                class="form-control"
                name="name"
                id="profileFormName"
                placeholder="{{ tr "profile.template.form.name.placeholder" }}"
                value="{{ .form.name }}"
                autocomplete="name"
                aria-label="{{ tr "profile.template.form.name.label" }}"
            >
		</div>

		<div class="mb-3">
			<label for="profileFormHandle">{{ tr "profile.template.form.handle.label" }}</label>
            <input
                data-test-id="input-handle"
                type="text"
                class="form-control handle-mask"
                name="handle"
                id="profileFormHandle"
                placeholder="{{ tr "profile.template.form.handle.placeholder" }}"
                value="{{ .form.handle }}"
                autocomplete="handle"
                aria-label="{{ tr "profile.template.form.handle.label" }}"
            >
		</div>


		<input type="hidden" name="displayShown" value="1">

		<div class="mb-3">
			<label for="profileFormTheme">{{ tr "profile.template.form.theme.label" }}</label>
			<select
				data-test-id="select-theme"
				class="form-control"
				name="theme"
				id="profileFormTheme"
				aria-label="{{ tr "profile.template.form.theme.label" }}"
			>
				<option value="" {{ if not .form.theme }}selected{{ end }}>{{ tr "profile.template.form.theme.system" }}</option>
				<option value="light" {{ if eq .form.theme "light" }}selected{{ end }}>{{ tr "profile.template.form.theme.light" }}</option>
				<option value="dark" {{ if eq .form.theme "dark" }}selected{{ end }}>{{ tr "profile.template.form.theme.dark" }}</option>
			</select>
		</div>

		<div class="mb-3">
			<label for="profileFormPreferredLanguage">{{ tr "profile.template.form.preferred-language.label" }}</label>
			<select
                data-test-id="select-language"
                class="form-control"
				name="preferredLanguage"
                id="profileFormPreferredLanguage"
                aria-label="{{ tr "profile.template.form.preferred-language.label" }}"
                value="{{ .form.preferredLanguage }}"
			>
			{{ $prefLang := .form.preferredLanguage }}
				<option value="" {{ if not $prefLang }}selected{{ end }}>{{ tr "profile.template.form.preferred-language.system" }}</option>
			{{ range .languages }}
				<option
					value="{{ .Tag }}"
					{{ if eq $prefLang .Tag.String }}selected{{ end }}
				>
					{{ .LocalizedName }} ({{ .Name }})
				</option>
			{{ end }}
			</select>
		</div>

		<div class="mb-3">
			<label for="profileFormTextDirection">{{ tr "profile.template.form.text-direction.label" }}</label>
			<select
				data-test-id="select-text-direction"
				class="form-control"
				name="textDirection"
				id="profileFormTextDirection"
				aria-label="{{ tr "profile.template.form.text-direction.label" }}"
			>
				<option value="" {{ if not .form.textDirection }}selected{{ end }}>{{ tr "profile.template.form.text-direction.system" }}</option>
				<option value="ltr" {{ if eq .form.textDirection "ltr" }}selected{{ end }}>{{ tr "profile.template.form.text-direction.ltr" }}</option>
				<option value="rtl" {{ if eq .form.textDirection "rtl" }}selected{{ end }}>{{ tr "profile.template.form.text-direction.rtl" }}</option>
			</select>
		</div>

		<div class="mb-3">
			<input type="hidden" name="mentionEmailsShown" value="1">
			<label class="toggle-card" for="profileFormMentionEmails">
				<span class="toggle-card-text">
					<span class="toggle-card-label">{{ tr "profile.template.form.mention-emails.label" }}</span>
					<span class="toggle-card-description">{{ tr "profile.template.form.mention-emails.description" }}</span>
				</span>
				<input
					data-test-id="checkbox-mention-emails"
					class="toggle-card-input"
					type="checkbox"
					role="switch"
					name="mentionEmails"
					value="1"
					id="profileFormMentionEmails"
					{{ if eq .form.mentionEmails "1" }}checked{{ end }}
				>
				<span class="toggle-card-switch" aria-hidden="true"></span>
			</label>
		</div>

        {{ if .avatarEnabled }}
        <hr/>
        <div class="mb-3">
            <label>{{ tr "profile.template.form.avatar.label" }}</label>
            <div class="d-flex align-items-center" style="gap: 1rem;">
                {{ if .isAvatar }}
                <div class="avatar-preview">
                    <img src="{{ .form.avatarUrl }}" alt="Profile Photo">
                </div>
                {{ else }}
                <div class="avatar-preview avatar-initials" id="avatarInitials"
                     style="background-color: {{ if .form.initialBgColor }}{{ .form.initialBgColor }}{{ else }}var(--auth-surface-200){{ end }}; color: {{ if .form.initialTextColor }}{{ .form.initialTextColor }}{{ else }}var(--auth-text-color){{ end }};">
                    {{ .form.initials }}
                </div>
                {{ end }}
                <div class="d-flex align-items-center" style="gap: 0.5rem;">
                    <label for="avatar" class="btn btn-light btn-sm" style="margin-bottom: 0; color: var(--auth-text-color); cursor: pointer;">
                    {{ tr "profile.template.form.avatar.upload" }}
                    </label>
                    <input id="avatar" name="avatar" value="avatar" type="file" class="sr-only" accept="image/*">

                    {{ if .isUploadedAvatar }}
                    <button
                        name="avatar-delete"
                        value="avatar-delete"
                        class="btn btn-danger btn-sm"
                    >
                        {{ tr "profile.template.form.avatar.delete" }}
                    </button>
                    {{ end }}
                </div>
            </div>
        </div>


        {{ end }}

        <div>
            <button
                data-test-id="button-submit"
                type="submit"
                class="btn btn-primary btn-block btn-lg"
            >
                {{ tr "profile.template.form.buttons.submit" }}
            </button>
        </div>
	</form>
</div>
{{ template "inc_footer.html.tpl" . }}
