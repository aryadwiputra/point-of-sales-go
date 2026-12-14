# ADR 0001 — Multi-Tenant Architecture (SaaS)

## Status

Accepted (2026-12-14).

## Context

Dikasir PHP tetap hidup sebagai single-tenant reference (satu install = satu
bisnis, multi-outlet di dalamnya). Project Go ini adalah sistem paralel yang
ditujukan sebagai **SaaS**: banyak bisnis (tenant) dalam satu database, plus
billing/subscription dan registrasi self-service.

## Decision

**Shared schema + `tenant_id` di setiap tabel bisnis, scope otomatis via
middleware** (bukan ditulis manual di tiap query).

- **Tenant = akun bisnis.** Outlet = cabang di dalam tenant (konsisten dengan
  Dikasir: satu bisnis punya beberapa outlet). `PUSAT` = gudang/dapur pusat
  non-sales, tetap per tenant.
- Semua tabel bisnis (`products`, `transactions`, `outlets`, `warehouses`,
  `customers`, dst) membawa `tenant_id`.
- Tenant di-resolve sekali per request dari sesi/login → middleware menyuntikkan
  ke context → query builder/handler memakai scope itu, bukan `where tenant_id`
  manual.
- **Model A + C**: scope otomatis (A) + middleware resolve (C); query eksplisit
  `tenant_id` hanya untuk cross-tenant (admin platform).
- **Auth**: sesi per tenant. Satu user bisa menjadi member dari lebih dari satu
  tenant; sesi aktif menentukan tenant. Registrasi self-service membuat tenant
  baru + admin pertama + outlet default + gudang `PUSAT`.
- **Platform admin**: dashboard terpisah dari dashboard tenant — mengelola
  tenant, langganan, plan, usage, dan support. Tidak tercampur dengan
  dashboard bisnis.
- **Billing sejak Fase 1**: tabel `plans` + `subscriptions` ikut migrasi
  awal; pembayaran (gateway) menyusul dengan integrasi pembayaran.
- Permission/RBAC tetap per user + per outlet di dalam tenant (pola Dikasir),
  diimplementasikan via `auth.Ability` policies.

## Consequences

- Setiap query bisnis wajib lewat scope tenant; kebocoran antar tenant hanya
  mungkin lewat bug di middleware — bukan kelalaian per query.
- Migrasi baru selalu menyertakan `tenant_id` untuk tabel bisnis baru.
- Cross-tenant reporting (platform) pakai query eksplisit, bukan scope.
- Dikasir PHP tidak berubah; tidak ada sinkronisasi data paksa di antara
  keduanya.
- Onboarding: registrasi → setup wizard per tenant (meniru `/setup` Dikasir).
