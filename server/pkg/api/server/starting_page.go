package server

import (
	"bytes"
	"io/fs"

	"go.uber.org/zap"

	"github.com/crusttech/human/server/assets"
	"github.com/crusttech/human/server/pkg/options"
)

// The page a browser gets while the server boots. Nothing else is served
// then, so it carries its own styles and the logo inline.
const startingPageHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>@Human</title>
<style>
:root { --canvas: #f4f4f5; --strong: #18181b; --muted: #71717a; --line: #e4e4e7; --primary: #e56b5b; }
html { height: 100%; font-size: 15px; }
body { margin: 0; min-height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 1rem; padding: 2rem 1rem; box-sizing: border-box; text-align: center; background: var(--canvas); color: var(--muted); font-family: system-ui, -apple-system, 'Segoe UI', sans-serif; }
.logo svg { display: block; height: 36px; width: auto; }
.spinner { width: 1.5rem; height: 1.5rem; border-radius: 50%; border: 2.5px solid var(--line); border-top-color: var(--primary); animation: spin 0.9s linear infinite; }
h1 { margin: 0; font-size: 1.3333rem; font-weight: 600; color: var(--strong); }
p { margin: 0.125rem 0 0; font-size: 0.8667rem; }
@keyframes spin { to { transform: rotate(360deg); } }
@media (prefers-reduced-motion: reduce) { .spinner { animation: none; } }
</style>
</head>
<body>
<div class="logo"><!-- logo --></div>
<div class="spinner" role="status" aria-label="Starting"></div>
<div>
<h1>@Human is starting</h1>
<p>This page reloads by itself in a few seconds.</p>
</div>
</body>
</html>
`

// startingPage fills the page's logo in from the server's assets.
func startingPage(log *zap.Logger, hOpt options.HttpServerOpt) []byte {
	svg, err := fs.ReadFile(assets.Files(log, hOpt.AssetsPath), "logo.svg")
	if err != nil {
		log.Warn("could not read the logo for the starting page", zap.Error(err))
	}

	return bytes.ReplaceAll([]byte(startingPageHTML), []byte("<!-- logo -->"), svg)
}
