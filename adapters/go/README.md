# Go HTTP interoperability (experimental)

This dependency-free Apache-2.0 adapter selects full HTML or HTMX fragments.
History restoration always receives a full page. Responses are private/no-store
by default and vary on both HTMX request headers. Callers retain ownership of
authorization, CSRF, HTML escaping, status codes and rendering. Callbacks write
body only; set other headers before Render. This is not a production security
boundary or a replacement for Core Web Contract IR.

Hard Find is the intended first pilot; no production integration is claimed.
Use Syntyr's optional integrations/htmx/syntyr.htmx.css for request indicators.
Run go test ./... and go vet ./... from this directory.
