	</main>
	{{ template "inc_toasts.html.tpl" .alerts }}
	<footer class="foot">
		<span>
			{{ tr "inc_footer.code-link" }}
			<a data-test-id="link-github" href="https://github.com/crusttech/human" target="_blank" rel="noopener">GitHub</a>
		</span>
	</footer>
	<script src="{{ links.AuthAssets }}/script.js?{{ buildtime }}"></script>
</body>
</html>
