# Negden Laravel Go website

- Use the installed `go.laravel.com` module's bundled docs before changing framework APIs: `go list -m -f '{{.Dir}}' go.laravel.com`, then read `docs/views.md`, `docs/templates.md`, `docs/routing.md` or `docs/console.md` as appropriate.
- Public routes and export share `routes.Pages()` and the embedded templates in `resources/views`. Keep existing `.html` URLs, bilingual content, support email and privacy disclosures intact unless a requested change requires updating them.
- Edit assets in `public/`; root website files are generated.
- Validate with `go test ./...` and `go vet ./...`, then run `go run . site:export --output=..` from this directory.
- Keep the exporter allowlist narrow. Do not copy source, `.env`, storage or credentials into the static bundle. The app uses stateless routes for its public pages.
