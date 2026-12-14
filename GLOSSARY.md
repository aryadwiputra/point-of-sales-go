# Dikasir Go — GLOSSARY

Sistem kasir (POS) SaaS. Istilah domain mengikuti Dikasir PHP (referensi
perilaku), dengan tambahan konsep SaaS.

## Language

### Domain

**Tenant**:
Akun bisnis yang berlangganan platform. Milik satu owner; berisi outlet,
user, produk, dan transaksi. `Tenant` adalah unit isolasi data.
_Avoid_: Account, workspace, organization, business

**Outlet**:
Cabang fisik dalam satu tenant yang punya stok, shift, dan area dine-in
sendiri. `PUSAT` adalah gudang/dapur pusat non-sales.
_Avoid_: Branch, store, location

**Platform Admin**:
Dashboard terpisah yang mengelola tenant, langganan, plan, dan support —
bukan dashboard bisnis.
_Avoid_: Super admin (istilah Dikasir untuk role di dalam tenant), back office

**Plan**:
Paket langganan platform (fitur dan batas yang di-enable per tenant).
_Avoid_: Tier (untuk loyalty), package

**Subscription**:
Hubungan tenant ↔ plan yang aktif, dengan periode dan status.
_Avoid_: Billing cycle, membership

**Shift**:
Sesi kerja kasir dalam satu outlet dengan modal awal dan rekonsiliasi kas.
_Avoid_: Session, period

**Stock Opname**:
Sesi penghitungan stok fisik dibandingkan stok sistem per gudang.
_Avoid_: Stock take, inventory count

**Receivable / Payable**:
Piutang (uang masuk dari pelanggan) dan hutang (uang keluar ke supplier),
masing-masing dengan invoice dan umur (aging).
_Avoid_: Debt, credit, AR/AP

**Dine-In**:
Pesanan makan di tempat dengan meja, area, dan bill yang bisa digabung/dipecah.
_Avoid_: Eat-in, table service

**Member**:
Pelanggan yang terdaftar program loyalty (poin, tier, voucher).
_Avoid_: Customer (untuk konteks loyalty), client

**Modifier**:
Opsi tambahan pada produk (ukuran, suhu, topping) dengan harga tambahan.
_Avoid_: Add-on, variant

### UI Design (dari Dikasir PHP, dipertahankan)

**Surface**:
Kontainer kartu/panel yang berisi konten. Berbatas `rounded-xl` (kartu) atau
`rounded-2xl` (modal/drawer/hero).
_Avoid_: Box, panel, container

**Page**:
Latar belakang halaman penuh di belakang semua **Surface**. Di dark mode
selalu `slate-950`.
_Avoid_: Background, canvas

**Elevated**:
Elemen yang naik di atas **Surface** — dropdown, popover, panel nested, hover
row. Di dark mode `slate-800` (atau `slate-700` untuk divider/knob).
_Avoid_: Overlay, floating

**Stat Tile**:
Kartu ringkasan metrik tunggal. Selalu lewat `UI/StatCard` (variant `tone`
datar atau `gradient`).
_Avoid_: StatCard, KPI card, widget

**Radius Scale**:
Kontrol `rounded-lg`, kartu/surface `rounded-xl`, modal/drawer/hero
`rounded-2xl`, badge/pill/dot `rounded-full`.
_Avoid_: Mixed radii
