"use client";

import { useId, useState } from "react";
import { useRouter } from "next/navigation";

const errorMessages: Record<string, string> = {
  conflict: "Data bertentangan dengan akun lain, misalnya NIK sudah terhubung. Periksa kembali sebelum menyetujui.",
  forbidden: "Anda tidak memiliki peran verifikator DIY yang aktif.",
  invalid_input: "Keputusan belum lengkap. Catatan wajib diisi saat menolak pengajuan.",
  not_pending: "Pengajuan ini sudah ditinjau. Muat ulang halaman untuk melihat status terbaru.",
  not_found: "Pengajuan tidak ditemukan.",
  verification_unavailable: "Layanan verifikasi belum tersedia.",
  backend_not_configured: "Layanan backend belum dikonfigurasi.",
  backend_unreachable: "Layanan backend belum dapat dihubungi. Silakan coba lagi.",
};

export function ReviewForm({ submissionId }: { submissionId: string }) {
  const router = useRouter();
  const groupName = useId();
  const [decision, setDecision] = useState<"approved" | "rejected">("approved");
  const [registered, setRegistered] = useState(false);
  const [resident, setResident] = useState(false);
  const [note, setNote] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (decision === "rejected" && note.trim().length < 3) {
      setError(errorMessages.invalid_input);
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      const response = await fetch(`/api/backend/verification/submissions/${submissionId}/review`, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({
          decision,
          dtsen_registered: registered,
          diy_resident: resident,
          note,
        }),
      });
      if (!response.ok) {
        const body: { error?: string } | null = await response.json().catch(() => null);
        setError(errorMessages[body?.error ?? ""] ?? "Keputusan belum dapat disimpan. Silakan coba lagi.");
        setSubmitting(false);
        return;
      }
      router.refresh();
    } catch {
      setError(errorMessages.backend_unreachable);
      setSubmitting(false);
    }
  }

  return (
    <form className="verify-form verify-review" onSubmit={handleSubmit}>
      <h4>Keputusan verifikator</h4>
      <div className="verify-choice-row" role="radiogroup" aria-label="Keputusan verifikasi">
        <label className="verify-choice">
          <input
            type="radio"
            name={groupName}
            checked={decision === "approved"}
            onChange={() => setDecision("approved")}
          />
          Setujui
        </label>
        <label className="verify-choice">
          <input
            type="radio"
            name={groupName}
            checked={decision === "rejected"}
            onChange={() => setDecision("rejected")}
          />
          Tolak
        </label>
      </div>

      <div className="verify-field">
        <label>Dimensi hasil verifikasi</label>
        <label className="verify-check">
          <input
            type="checkbox"
            checked={registered}
            disabled={decision === "rejected"}
            onChange={(event) => setRegistered(event.target.checked)}
          />
          <span>Terdata pada DTSEN / sumber kependudukan resmi</span>
        </label>
        <label className="verify-check">
          <input
            type="checkbox"
            checked={resident}
            disabled={decision === "rejected"}
            onChange={(event) => setResident(event.target.checked)}
          />
          <span>Berdomisili di Daerah Istimewa Yogyakarta</span>
        </label>
        <p className="verify-hint">
          Status akhir dihitung backend dari dua dimensi ini. Verifikator tidak memilih kode status secara langsung.
        </p>
      </div>

      <div className="verify-field">
        <label htmlFor={`review-note-${submissionId}`}>Catatan peninjauan</label>
        <textarea
          id={`review-note-${submissionId}`}
          value={note}
          maxLength={2000}
          onChange={(event) => setNote(event.target.value)}
          placeholder={decision === "rejected" ? "Wajib diisi saat menolak pengajuan." : "Opsional untuk persetujuan."}
        />
      </div>

      {error && <p className="verify-alert verify-alert-error" role="alert">{error}</p>}
      <div className="verify-actions">
        <button className="verify-submit" type="submit" disabled={submitting}>
          {submitting ? "Menyimpan…" : decision === "approved" ? "Setujui pengajuan" : "Tolak pengajuan"}
        </button>
      </div>
    </form>
  );
}
