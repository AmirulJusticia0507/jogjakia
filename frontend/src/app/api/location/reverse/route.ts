import { NextRequest, NextResponse } from "next/server";

export const runtime = "nodejs";

export async function GET(request: NextRequest) {
  const latitude = Number(request.nextUrl.searchParams.get("lat"));
  const longitude = Number(request.nextUrl.searchParams.get("lon"));
  if (!Number.isFinite(latitude) || !Number.isFinite(longitude)
    || latitude < -90 || latitude > 90 || longitude < -180 || longitude > 180) {
    return NextResponse.json({ error: "Koordinat lokasi tidak valid." }, { status: 400 });
  }

  const target = new URL("https://nominatim.openstreetmap.org/reverse");
  target.searchParams.set("format", "jsonv2");
  target.searchParams.set("addressdetails", "1");
  target.searchParams.set("zoom", "10");
  target.searchParams.set("lat", String(latitude));
  target.searchParams.set("lon", String(longitude));

  try {
    const response = await fetch(target, {
      headers: {
        Accept: "application/json",
        "Accept-Language": "id,en",
        "User-Agent": "JogjaKIA/1.0 (https://github.com/AmirulJusticia0507/jogjakia)",
      },
      cache: "no-store",
      signal: AbortSignal.timeout(8000),
    });
    if (!response.ok) {
      return NextResponse.json({ error: "Pencarian wilayah dari peta sedang tidak tersedia." }, { status: 502 });
    }
    const data = await response.json() as { display_name?: string; address?: Record<string, string> };
    if (!data.display_name || !data.address) {
      return NextResponse.json({ error: "Wilayah untuk lokasi ini tidak ditemukan." }, { status: 404 });
    }
    return NextResponse.json(
      { display_name: data.display_name, address: data.address },
      { headers: { "Cache-Control": "no-store" } },
    );
  } catch {
    return NextResponse.json({ error: "Pencarian wilayah dari peta gagal. Anda tetap bisa memilih secara manual." }, { status: 502 });
  }
}
