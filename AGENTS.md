
# AGENTS.md — Engineering Rules for AI Assistants

## Tech Stack & Conventions

- **Backend**: Go 1.23+, gunakan `context.Context` di seluruh layer (`handler -> service -> repository`). Gunakan `sqlc` atau query terparameterisasi ketat; dilarang string concatenation SQL.
- **Frontend**: Next.js App Router, Server Components untuk initial fetch, Client Components (`'use client'`) hanya untuk form interaktif dan state klinis. Gunakan Tailwind CSS + Shadcn UI.
- **Database**: PostgreSQL 17. Semua timestamp wajib `TIMESTAMPTZ` (UTC di DB, dikonversi ke `Asia/Jakarta` di layer presentasi).

## Domain Invariants (Wajib Dipatuhi Kode)

1. **RBAC Hierarchy**:
   - `kia.diy` hanya bisa assign `kia.kabkota`.
   - `kia.kabkota` hanya bisa assign `kia.faskes` di dalam `kabkota_id` miliknya.
   - `kia.faskes` hanya bisa assign `kia.nakes` di dalam `faskes_id` miliknya.
2. **Assignment Eligibility**:
   - Fungsi `AssignRole()` wajib memvalidasi: `targetUser.UserType == "ASN_DIY"` ATAU `strings.HasPrefix(targetUser.VerificationStatus, "verified_")`.
3. **Clinical Episode Integrity**:
   - Penomoran `K1..K8`, `KF1..KF4`, `KN1..KN3` tidak boleh dikirim sebagai input bebas dari frontend; backend menghitungnya secara deterministik dari selisih `visit_date` terhadap `HPHT` atau `birth_date`[cite: 2].
   - Setiap catatan `KIPI` wajib memiliki foreign key `immunization_id` yang valid[cite: 4].
   - Operasi penutupan ANC akibat persalinan dan pembukaan PNC + Neonatal wajib dibungkus dalam satu `pgx.Tx` / SQL transaction[cite: 2].
