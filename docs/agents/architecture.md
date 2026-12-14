# Architecture Reference

Rujukan utama arsitektur, konvensi, dan workflow untuk project ini.
Ditulis 2026-12-14 berdasarkan riset: `../../Laravel/point-of-sales/` (Dikasir PHP),
docs `go.laravel.com` v0.3.0, `.agents/skills/*`, dan [aihero.dev/skills](https://www.aihero.dev/skills).

## Stack

| Lapisan | Pilihan | Catatan |
|---------|---------|---------|
| Framework | Laravel for Go (`go.laravel.com` v0.3.0) | Module name `app` |
| DB | PostgreSQL (`postgres.Driver`) | PHP Dikasir pakai MySQL; semua query portabel, tidak ada yang mengunci MySQL |
| Frontend | Inertia v3 + React 19 + Tailwind + TypeScript | Vite Plus (`vp`), bukan Vite biasa |
| Auth | Session guard built-in (`auth.Session[models.User]`) | RBAC via `auth.Ability` policies |
| Testing | `tests.New(t)` + `laraveltest.RefreshDatabase` | Feature test HTTP-first |

## Arsitektur Backend

### Multi-Tenant (SaaS) — ADR 0001

- **Tenant = akun bisnis** (unit isolasi data); **outlet = cabang di dalam
  tenant**; `PUSAT` = gudang pusat non-sales. Lihat `docs/adr/0001-multi-tenant-architecture.md`.
- **Shared schema + `tenant_id`** di setiap tabel bisnis; scope otomatis via
  middleware (resolve tenant dari sesi per request), bukan `where tenant_id`
  manual. Cross-tenant (platform admin) pakai query eksplisit.
- **Auth**: sesi per tenant; satu user bisa anggota beberapa tenant.
  Registrasi self-service → tenant baru + admin pertama + outlet default +
  gudang `PUSAT`.
- **Platform admin**: dashboard terpisah (tenant, plan, subscription, support).
- **Plan + subscription sejak awal**; pembayaran menyusul.
- RBAC per user + outlet di dalam tenant via `auth.Ability`.

### Layering

```
Route → Handler → Policy (authorize) → Action/Service → Model
                       │
                       └→ Inertia page component
```

Semua query bisnis lewat tenant scope; handler platform admin bypass scope.

Handler **tipis**: baca typed input → authorize → aksi → response.
Logika multi-step yang dipakai ulang hidup di `actions/` sebagai fungsi biasa,
bukan struct wrapper. External client (payment gateway, dll) hidup di
`services/services.go` — dibangun sekali di startup, dishare semua request.

### Direct mapping dari Dikasir PHP

| PHP Dikasir | Go ini |
|--------------|--------|
| `Http/Controllers` | `handlers/<resource>/` package, action function (`Index`, `Store`, …) |
| `Http/Requests` (FormRequest) | struct input + method `Rules() validation.Rules` (`r.Validate[T]()`) |
| `Actions` | `actions/<domain>.go` — fungsi biasa (`ctx` first, `error` return) |
| `Services` | `services/services.go` (dependency startup) ATAU fungsi `actions/` (domain) |
| `Queries` (26 query object) | **hilang** — query langsung via `model.Query[T]()`; ekstrak fungsi bersama hanya kalau dipakai ulang |
| `Data` (readonly DTO) | struct typed input handler |
| `Policies` (class) | `policies/<domain>.go` — fungsi yang return `auth.Ability[models.User]` |
| `Enums` | const/iota inline di model file |
| `Support` | `support/<domain>/` (value object, custom error) |
| Spatie RBAC | `auth.Ability` + permission; super-admin bypass via wrapper |
| `DB::transaction` | `db.Transaction(ctx, func…)`, `lockForUpdate` untuk stok |
| Middleware custom | di package fiturnya (mis. `shifts.Active`), bukan folder `middleware/` |
| Sanctum API token | `routes/api.go` + bearer token (API v1 publik/mobile) |

### Where things live

| Lokasi | Isi |
|--------|-----|
| `routes/` | `web.go` (session + Inertia), `api.go` (stateless `/api`), `channels.go` |
| `handlers/` | satu package per resource; verb custom → sub-resource package baru (`handlers/checkout/`), bukan verb baru |
| `actions/` | operasi domain multi-step, grouped per file (`actions/checkout.go`) |
| `models/` | struct + relasi; enum & ability model-specific inline |
| `policies/` | authorization functions |
| `services/` | wiring dependency (`Services` struct, `New`, `From`) |
| `support/` | value objects, custom errors, custom drivers |
| `jobs/`, `events/`, `listeners/`, `commands/` | background & scheduled work; listed di `bootstrap/app.go` |
| `database/migrations/`, `factories/`, `seeders/` | schema & data |
| `bootstrap/app.go` | registrasi eksplisit: routes, middleware, drivers, migrations, seeders, jobs, listeners, services |
| `resources/js/` | Inertia pages + components (lihat Frontend) |
| `tests/feature/` | feature tests per resource |
| `docs/adr/` | keputusan arsitektur |
| `docs/agents/` | konfigurasi engineering skills |

### Konvensi kode (dari skill `writing-laravel-go-apps`)

- Nama: noun domain untuk type, verb untuk operasi, `Is/Has/Can/Should` untuk predicate.
- File dibaca top-down: operasi high-level dulu, helper unexported setelahnya.
- Query langsung, concrete type, control flow terlihat; **tanpa repository interface**
  kecuali ada kebutuhan nyata.
- Handler return `*web.Response`; gagal via `web.Fail(err)` / `web.Abort(status)`.
- Di bawah handler: wrap error `fmt.Errorf("...: %w", err)`.
- `context.Context` first di semua fungsi I/O; dari handler pakai `r`.
- Waktu selalu `date.Now(ctx)` (test bisa `client.Travel`).
- Eager load + `WithCount` untuk list; pagination selalu deterministic `OrderBy`.
- Prefer `404` atas `403` saat isolation lintas tenant tidak boleh membocorkan eksistensi.
- `json` tag wajib di struct yang di-decode.
- Env dibaca di `services.New` / config, bukan di handler.
- Comment jarang; hanya *why* non-obvious.
- `gofmt -w .`, `go vet ./...`.

### Testing

- `tests/feature/<resource>_test.go`, package `feature_test`, client `tests.New(t)`.
- HTTP feature test dulu: `client.Get/Post/Patch/Delete/PostJSON`, `AssertRedirect`,
  `AssertInertia(...).AssertProp(...)`, `AssertDatabaseHas`.
- Fake subsystem: `queuetest`, `mailtest`, `notificationtest`, `eventtest`, `httpclienttest`.
- Factory inline: `client.Create(factories.User)`, jangan hardcode ID.
- Job/listener/scheduled diuji langsung (`client.Attempt`), bukan via scheduler.
- Coverage per endpoint: unauthenticated, unauthorized/cross-tenant, invalid input, happy path.
- `go test ./...`; DB test = Postgres.

## Frontend

- Inertia-first: setiap halaman = `resources/js/pages/<Area>/<Page>.tsx`, di-render
  via `inertia.Render("Area/Page", props)`.
- Shared props (user, outlet, permission, settings) dirakit di `bootstrap/app.go` `share`.
- Prinsip yang diadopsi dari ADR-0004 Dikasir (frontend-ui-structure):
  - `Components/UI` = primitif presentational (Button, Input, Modal, Table, StatCard…)
    — tidak pernah import Inertia/axios/services.
  - `Components/App` = chrome (sidebar, navbar, outlet switcher).
  - Domain folder (`POS`, `DineIn`, `Kitchen`, `Receipt`) = komposisi domain.
  - `Layouts` = page shell; `Pages` = route screen.
  - Radius scale: control `rounded-lg`, surface `rounded-xl`, modal `rounded-2xl`, pill `rounded-full`.
  - Dark mode: page `slate-950`, surface `slate-900`, elevated `slate-800`.
  - Format currency/date/number terpusat.
- i18n (`react-i18next`, namespace `id.json` + `en.json`) menyusul saat port modul.
- Typecheck: `npm run types:check`; lint/format: `npm run check` / `check:fix`; build: `npm run build`.

## API

- `routes/api.go` = REST API publik/mobile (setara API v1 PHP), stateless, bearer token.
- Web dashboard = Inertia; API tidak extend handler web.

## Git Workflow (Git Flow, sama seperti Dikasir PHP)

| Branch | Fungsi |
|--------|--------|
| `main` | Production. Hanya dari PR `development` |
| `development` | Integrasi. Feature branch merge via PR |
| `feature/*` | Kerja fitur. Dari `development`, PR ke `development` |
| `fix/*` | Hotfix. Dari `main`, PR ke `main` + `development` |
| `release/*` | RC. Dari `development`, merge ke `main` |

Conventional Commits: `feat:`, `fix:`, `docs:`, `chore:`, `refactor:`, `test:`,
scope opsional (`feat(pos): …`).

Sebelum PR: `gofmt -w .`, `go vet ./...`, `go test ./...`, `npm run check`, `npm run types:check`, `npm run build`.

## Engineering Skills Workflow (mattpocock/skills)

Alur: **grill → spec → tickets → implement → review**, dengan state disimpan
di repo supaya lintas sesi:

| Stage | Skill | Output |
|-------|-------|--------|
| Ide → keputusan | `grill-with-docs` / `grilling` | keputusan tercatat |
| Spec | `to-spec` | `.scratch/<feature>/spec.md` |
| Tickets | `to-tickets` | `.scratch/<feature>/issues/NN-<slug>.md` |
| Implement | `implement` / `tdd` (test-first) | kode + test |
| Review | `code-review` (Standards + Spec) | revisi |
| Domain | `domain-modeling` | `GLOSSARY.md`, `docs/adr/` |

Repo setup: `docs/agents/issue-tracker.md` (GitHub Issues via `gh`),
`docs/agents/triage-labels.md` (5 label kanonik), `docs/agents/domain.md` (baca
`GLOSSARY.md` + ADR sebelum explore; flag konflik ADR).

Triage state machine: `needs-triage` → `needs-info` → `ready-for-agent` /
`ready-for-human` → `wontfix`.

## Konvensi yang perlu diputuskan (open)

1. **Scope**: rewrite penuh Dikasir (48 modul) atau subset dulu? Rekomendasi:
   mulai dari fondasi (models + migrasi + auth/RBAC) lalu domain POS transaksi.
2. **RBAC**: Dikasir pakai Spatie permission string; Go pakai `auth.Ability`.
   Perlu mapping permission → ability (mis. `products-access` → `abilities.Products`).
3. **Step-up auth** (konfirmasi password untuk aksi sensitif) — implementasi
   middleware custom di package pemilik fitur.
4. **i18n**: kapan mulai (sejak modul pertama, atau setelah core stabil).
5. **WhatsApp gateway** (Node service terpisah) dan **offline mode** (IndexedDB +
   REST sync) — dua fitur yang paling butuh API-first; pastikan `routes/api.go`
   desainnya siap sejak awal.
