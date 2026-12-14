import type { Metadata, Viewport } from "next";
import type { ReactNode } from "react";
import { ServiceWorkerRegister } from "./service-worker-register";
import "./globals.css";

export const metadata: Metadata = {
  applicationName: "JogjaKIA",
  title: {
    default: "JogjaKIA — Layanan Kesehatan Ibu & Anak DIY",
    template: "%s | JogjaKIA",
  },
  description:
    "Layanan kesehatan ibu dan anak Daerah Istimewa Yogyakarta dalam satu perjalanan yang terhubung.",
  manifest: "/manifest.webmanifest",
  appleWebApp: {
    capable: true,
    statusBarStyle: "default",
    title: "JogjaKIA",
  },
  icons: {
    icon: [{ url: "/icons/icon.svg", type: "image/svg+xml" }],
    apple: [{ url: "/icons/icon-192.png", type: "image/png" }],
  },
};

export const viewport: Viewport = {
  themeColor: "#f7f8f4",
  width: "device-width",
  initialScale: 1,
};

export default function RootLayout({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <html lang="id">
      <body>{children}</body>
      <ServiceWorkerRegister />
    </html>
  );
}
