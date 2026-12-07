# GEO Auditor (Go)

GEO (Generative Engine Optimization) readiness audit tool. Built with Go + Echo backend and React + Tailwind frontend, following pentools architecture.

## Run

```bash
make build && make run
# → http://localhost:8080
```

## API

```
GET /api/audit?url=https://example.com
```

Returns JSON with score, grade, categories, checks, and fixes.

## Checks (20, 80 points)

| Category | Points | Checks |
|----------|--------|--------|
| AI Readiness | 25 | robots.txt, AI crawlers, llms.txt, title, description, key pages |
| Structured Data | 20 | JSON-LD, Organization schema, FAQPage schema |
| Technical SEO | 20 | Title, meta description, OG tags, canonical, HTTPS, sitemap |
| Content Structure | 15 | Single H1, 2+ H2s, FAQ section |
