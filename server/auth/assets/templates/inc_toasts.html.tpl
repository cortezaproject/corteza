<div class="toast-container">
{{ range . }}
	<div class="toast toast-{{ .Type }}" role="alert" aria-live="polite" aria-atomic="true" data-autohide="5000">
		<div class="toast-body">
			{{ .Text | html }}
			<button type="button" class="toast-close" data-action="close-toast" aria-label="Close">{{ template "icon-times" }}</button>
		</div>
	</div>
{{ end }}
</div>
