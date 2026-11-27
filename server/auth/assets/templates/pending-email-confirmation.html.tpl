{{ template "inc_header.html.tpl" . }}
<div class="panel">
	<div class="panel-body">
		<h1 class="title">{{ tr "pending-email-confirmation.template.title" }}</h1>
		<p class="text" role="alert">{{ tr "pending-email-confirmation.template.instructions" }}</p>
		<a data-test-id="link-login" class="btn btn-primary btn-block" href="{{ links.Login }}">
			{{ tr "pending-email-confirmation.template.back" }}
		</a>
	</div>
</div>
<p class="below">
	{{ tr "pending-email-confirmation.template.signup-question" }}
	<a data-test-id="link-signup" href="{{ links.Signup }}">{{ tr "pending-email-confirmation.template.signup" }}</a>
</p>
{{ template "inc_footer.html.tpl" . }}
