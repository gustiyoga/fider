# Fider v0.42.0 + Indonesian (id) locale

Custom build of upstream Fider `v0.42.0` with one addition: the `id` locale ("Bahasa Indonesia").
Branch: `id-locale`. Database migrations are those of stock v0.42.0 (no custom migrations); upgrading from v0.40.0 applies 2 upstream migrations, so rolling back to v0.40.0 needs a DB restore.

## What changed vs upstream
- `locale/id/client.json`, `locale/id/server.json` (254 + 84 keys, same keys/order as `en`)
- `id` registered in `app/models/enum/locale.go`, `locale/locales.ts`, `lingui.config.js`, `public/ssr.tsx`, `Makefile` (locale-reset list)
- `scripts/check-locale-parity.js`: key/placeholder/tag parity check vs `en` (`node scripts/check-locale-parity.js id`)
- `.github/workflows/build-id-image.yml`, this file

## Build locally
    docker build -t fider-id:v0.42.0-id1 .
Uses upstream's multi-stage `Dockerfile` unchanged (needs network; the UI stage runs `npm ci`).

## Build in CI
Push a tag `v0.42.0-id1`; the workflow builds linux/amd64 and pushes `ghcr.io/gustiyoga/fider:v0.42.0-id1`
(make the GHCR package visible/pullable from the VPS, or `docker login ghcr.io` there).

## Use
Swap the compose `image:` to the custom tag, `docker compose pull && docker compose up -d`, then
Admin > Settings > set the language to "Bahasa Indonesia".
Rollback: set the image tag back to the previous one (e.g. v0.40.0-id1) and restore the pre-upgrade DB dump (the new migrations are not reversible).
