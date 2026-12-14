"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { RegionPicker } from "./region-picker";

const errorMessages: Record<string, string> = {
  already_pending: "Pengajuan Anda masih menunggu peninjauan. Tunggu keputusan verifikator sebelum mengirim ulang.",
  conflict: "NIK atau data pengajuan bertentangan dengan akun lain. Periksa kembali data Anda atau hubungi administrator.",
  invalid_input: "Data belum valid. Pastikan NIK terdiri dari 16 digit dan nomor telepon menggunakan format Indonesia.",
  ktp_document_required: "Dokumen KTP wajib diunggah.",
  ktp_document_unreadable: "Dokumen KTP tidak dapat dibaca. Silakan pilih berkas lain.",
  ktp_document_too_large: "Dokumen KTP terlalu besar. Unggah berkas maksimal 8 MB.",
  ktp_document_type_not_supported: "Jenis berkas tidak didukung. Gunakan JPG, PNG, atau PDF.",
  forbidden: "Hanya akun non-ASN yang dapat mengajukan verifikasi.",
  verification_unavailable: "Layanan verifikasi belum tersedia di lingkungan ini.",
  backend_not_configured: "Layanan backend belum dikonfigurasi.",
  backend_unreachable: "Layanan backend belum dapat dihubungi. Silakan coba lagi.",
};

export function VerificationForm({
  defaultName,
  defaultPhone = "",
}: {
  defaultName: string;
  defaultPhone?: string;
}) {
  const router = useRouter();
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitting(true);
    setError(null);
    setSuccess(null);
    const form = event.currentTarget;
    try {
      const response = await fetch("/api/backend/verification/submissions", {
        method: "POST",
        body: new FormData(form),
      });
      if (!response.ok) {
        const body: { error?: string } | null = await response.json().catch(() => null);
        setError(errorMessages[body?.error ?? ""] ?? "Pengajuan belum dapat dikirim. Silakan coba lagi.");
        setSubmitting(false);
        return;
      }
      form.reset();
      setSuccess("Pengajuan terkirim. Status akun akan diperbarui setelah verifikator meninjau data Anda.");
      router.refresh();
    } catch {
      setError(errorMessages.backend_unreachable);
      setSubmitting(false);
    }
  }

  return (
    <form className="verify-form" onSubmit={handleSubmit}>
      <div className="verify-field">
        <label htmlFor="verification-nik">NIK</label>
        <input
          id="verification-nik"
          name="nik"
          type="text"
          inputMode="numeric"
          autoComplete="off"
          minLength={16}
          maxLength={16}
          pattern="[0-9]{16}"
          placeholder="16 digit NIK"
          required
        />
        <p className="verify-hint">Gunakan NIK yang tertera pada KTP. NIK hanya dipakai untuk pemeriksaan identitas.</p>
      </div>
      <div className="verify-field">
        <label htmlFor="verification-name">Nama lengkap sesuai KTP</label>
        <input
          id="verification-name"
          name="full_name"
          type="text"
          autoComplete="name"
          defaultValue={defaultName}
          maxLength={200}
          required
        />
      </div>
      <div className="verify-field">
        <label htmlFor="verification-phone">Nomor telepon</label>
        <input
          id="verification-phone"
          name="phone_number"
          type="tel"
          inputMode="tel"
          autoComplete="tel"
          defaultValue={defaultPhone}
          placeholder="08xxxxxxxxxx"
          required
        />
        <p className="verify-hint">Nomor digunakan untuk menghubungi Anda bila data perlu dikonfirmasi.</p>
      </div>
      <div className="verify-field">
        <label htmlFor="verification-ktp">Dokumen KTP</label>
        <input
          id="verification-ktp"
          name="ktp"
          type="file"
          accept="image/jpeg,image/png,application/pdf"
          required
        />
        <p className="verify-hint">Format JPG, PNG, atau PDF, maksimal 8 MB. Berkas tidak disimpan di browser atau cache offline.</p>
      </div>
      <RegionPicker />
      {error && <p className="verify-alert verify-alert-error" role="alert">{error}</p>}
      {success && <p className="verify-alert verify-alert-success" role="status">{success}</p>}
      <div className="verify-actions">
        <button className="verify-submit" type="submit" disabled={submitting}>
          {submitting ? "Mengirim pengajuan…" : "Kirim pengajuan"}
        </button>
      </div>
    </form>
  );
}
