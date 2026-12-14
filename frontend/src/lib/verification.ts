export type UserProfile = {
  user: {
    id: string;
    user_type: "ASN_DIY" | "NON_ASN";
    full_name: string;
    email: string;
    verification_status: string;
  };
  roles: Array<{ role_code: string; region_id?: string; facility_id?: string }> | null;
};

export type VerificationSubmission = {
  id: string;
  user_id: string;
  nik: string;
  full_name: string;
  phone_number: string;
  residence_village_code?: string;
  residence_village_name?: string;
  status: "pending" | "approved" | "rejected";
  result_status?: string;
  review_note?: string;
  created_at: string;
  reviewed_at?: string;
  user_email?: string;
  user_verification_status?: string;
  ktp_available: boolean;
};

const verificationStatusLabels: Record<string, string> = {
  unverified: "Belum diverifikasi",
  pending: "Menunggu peninjauan",
  verified_registered_resident: "Terverifikasi · Terdata DTSEN · Warga DIY",
  verified_unregistered_resident: "Terverifikasi · Belum terdata DTSEN · Warga DIY",
  verified_registered_non_resident: "Terverifikasi · Terdata DTSEN · Non-warga DIY",
  verified_unregistered_non_resident: "Terverifikasi · Belum terdata DTSEN · Non-warga DIY",
  rejected: "Pengajuan ditolak",
  approved: "Disetujui",
};

export function verificationStatusLabel(status: string | undefined): string {
  if (!status) return "Belum ada status";
  return verificationStatusLabels[status] ?? status;
}

export function verificationTone(status: string | undefined): "pending" | "approved" | "rejected" | "neutral" {
  if (status === "pending") return "pending";
  if (status === "rejected") return "rejected";
  if (status === "approved" || status?.startsWith("verified_")) return "approved";
  return "neutral";
}

export function isVerified(status: string | undefined): boolean {
  return Boolean(status?.startsWith("verified_"));
}

export function maskNIK(nik: string): string {
  if (nik.length !== 16) return nik;
  return `${nik.slice(0, 4)} •••• •••• ${nik.slice(-4)}`;
}

export function formatDateTime(value: string | undefined): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone: "Asia/Jakarta",
  }).format(date);
}

export function hasDIYVerifierRole(profile: UserProfile): boolean {
  return profile.user.user_type === "ASN_DIY"
    && Boolean(profile.roles?.some((role) => role.role_code === "kia.diy"));
}
