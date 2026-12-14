"use client";

import { useEffect, useMemo, useState } from "react";

type Region = { kode: string; nama: string; level: string };
type Level = "provinsi" | "kab_kota" | "kecamatan" | "desa";
type ReverseResult = { display_name: string; address: Record<string, string> };

const levels: Array<{ key: Level; label: string }> = [
  { key: "provinsi", label: "Provinsi" },
  { key: "kab_kota", label: "Kabupaten/kota" },
  { key: "kecamatan", label: "Kecamatan" },
  { key: "desa", label: "Desa/kelurahan" },
];

async function loadRegions(level: Level, parentCode?: string): Promise<Region[]> {
  const query = new URLSearchParams({ "filter[level]": level, "page[number]": "1", "page[size]": "100" });
  if (parentCode) query.set("filter[induk_kode]", parentCode);
  const response = await fetch(`/api/backend/wilayah?${query.toString()}`, { cache: "no-store" });
  if (!response.ok) throw new Error("Daftar wilayah belum dapat dimuat.");
  const body = await response.json() as { data?: Region[] };
  return body.data ?? [];
}

function normalized(value: string): string {
  return value.normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase()
    .replace(/\b(kabupaten|kab\.?|kota|provinsi|daerah istimewa|daerah khusus)\b/g, " ")
    .replace(/[^a-z0-9]+/g, " ").trim();
}

function matchRegion(regions: Region[], candidates: Array<string | undefined>): Region | undefined {
  for (const candidate of candidates) {
    if (!candidate) continue;
    const key = normalized(candidate);
    const match = regions.find((region) => normalized(region.nama) === key);
    if (match) return match;
  }
  return undefined;
}

function Autocomplete({
  id, label, level, parentCode, value, disabled, onChange,
}: {
  id: string;
  label: string;
  level: Level;
  parentCode?: string;
  value?: Region;
  disabled?: boolean;
  onChange: (value?: Region) => void;
}) {
  const [options, setOptions] = useState<Region[]>([]);
  const [query, setQuery] = useState(value?.nama ?? "");
  const [open, setOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => setQuery(value?.nama ?? ""), [value?.kode, value?.nama]);
  useEffect(() => {
    setOptions([]);
    if (disabled) return;
    const controller = new AbortController();
    setLoading(true);
    setError("");
    loadRegions(level, parentCode)
      .then((rows) => { if (!controller.signal.aborted) setOptions(rows); })
      .catch(() => { if (!controller.signal.aborted) setError("Daftar wilayah gagal dimuat. Coba lagi."); })
      .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => controller.abort();
  }, [level, parentCode, disabled]);

  const results = useMemo(() => {
    const needle = normalized(query);
    return options.filter((item) => !needle || normalized(item.nama).includes(needle)).slice(0, 8);
  }, [options, query]);

  function choose(region: Region) {
    onChange(region);
    setQuery(region.nama);
    setOpen(false);
  }

  return (
    <div className="verify-field region-autocomplete">
      <label htmlFor={id}>{label}</label>
      <input
        id={id}
        type="search"
        role="combobox"
        aria-autocomplete="list"
        aria-expanded={open && results.length > 0}
        aria-controls={`${id}-options`}
        autoComplete="off"
        placeholder={disabled ? "Pilih wilayah di atas dahulu" : `Cari ${label.toLowerCase()}…`}
        value={query}
        disabled={disabled || loading}
        onFocus={() => setOpen(true)}
        onChange={(event) => {
          setQuery(event.target.value);
          if (value) onChange(undefined);
          setOpen(true);
        }}
        onKeyDown={(event) => {
          if (event.key === "ArrowDown" && results.length > 0) {
            event.preventDefault();
            setOpen(true);
            document.getElementById(`${id}-options`)?.querySelector<HTMLButtonElement>("button")?.focus();
          } else if (event.key === "Escape") {
            setOpen(false);
          } else if (event.key === "Enter" && results.length > 0) {
            event.preventDefault();
            choose(results[0]);
          }
        }}
        onBlur={(event) => {
          const nextFocus = event.relatedTarget;
          if (nextFocus instanceof Node && event.currentTarget.parentElement?.contains(nextFocus)) return;
          window.setTimeout(() => setOpen(false), 120);
        }}
      />
      {open && !disabled && results.length > 0 && (
        <div className="region-options" id={`${id}-options`} role="listbox" aria-label={`Hasil ${label}`}>
          {results.map((region) => (
            <button key={region.kode} type="button" role="option" aria-selected={value?.kode === region.kode} onMouseDown={(event) => event.preventDefault()} onClick={() => choose(region)}>
              {region.nama}
            </button>
          ))}
        </div>
      )}
      {loading && <p className="verify-hint">Memuat pilihan wilayah…</p>}
      {error && <p className="verify-hint" role="status">{error}</p>}
    </div>
  );
}

export function RegionPicker() {
  const [selected, setSelected] = useState<Array<Region | undefined>>([]);
  const [locating, setLocating] = useState(false);
  const [locationMessage, setLocationMessage] = useState("");
  const village = selected[3];

  async function useCurrentLocation() {
    setLocationMessage("");
    if (!navigator.geolocation) {
      setLocationMessage("Browser ini tidak menyediakan lokasi perangkat. Anda tetap bisa memilih wilayah secara manual.");
      return;
    }
    setLocating(true);
    navigator.geolocation.getCurrentPosition(async ({ coords }) => {
      try {
        const params = new URLSearchParams({ lat: String(coords.latitude), lon: String(coords.longitude) });
        const response = await fetch(`/api/location/reverse?${params.toString()}`, { cache: "no-store" });
        const body = await response.json() as ReverseResult & { error?: string };
        if (!response.ok) throw new Error(body.error ?? "Wilayah untuk lokasi ini tidak ditemukan.");
        const address = body.address;
        const provinces = await loadRegions("provinsi");
        const province = matchRegion(provinces, [address.state, address.province]);
        const regencies = province ? await loadRegions("kab_kota", province.kode) : [];
        const regency = matchRegion(regencies, [address.county, address.city, address.municipality, address.state_district]);
        const districts = regency ? await loadRegions("kecamatan", regency.kode) : [];
        const district = matchRegion(districts, [address.city_district, address.district, address.suburb]);
        const villages = district ? await loadRegions("desa", district.kode) : [];
        const villageMatch = matchRegion(villages, [address.village, address.town, address.neighbourhood, address.quarter]);
        setSelected([province, regency, district, villageMatch]);
        setLocationMessage(`Perkiraan lokasi peta: ${body.display_name}. Periksa dan pilih hasil wilayah yang sesuai sebelum mengirim.`);
      } catch (error) {
        setLocationMessage(error instanceof Error ? error.message : "Lokasi tidak dapat dicocokkan. Pilih wilayah secara manual.");
      } finally {
        setLocating(false);
      }
    }, (error) => {
      setLocating(false);
      setLocationMessage(error.code === error.PERMISSION_DENIED
        ? "Izin lokasi tidak diberikan. Anda tetap bisa memilih wilayah secara manual."
        : "Lokasi tidak dapat dibaca. Anda tetap bisa memilih wilayah secara manual.");
    }, { enableHighAccuracy: false, timeout: 10000, maximumAge: 60000 });
  }

  return (
    <fieldset className="region-picker">
      <legend>Domisili saat ini <span>(opsional)</span></legend>
      <p className="verify-hint">Pilih wilayah untuk membantu verifikator memahami domisili Anda. Pilihan ini tidak menentukan hasil verifikasi secara otomatis.</p>
      <button className="region-locate" type="button" onClick={useCurrentLocation} disabled={locating}>
        {locating ? "Mencari lokasi…" : "◎ Gunakan lokasi saya"}
      </button>
      <p className="region-privacy">Jika dipilih, browser meminta izin lokasi. Koordinat dipakai sesaat untuk mencari nama wilayah melalui OpenStreetMap; koordinat tidak disimpan oleh JogjaKIA.</p>
      {locationMessage && <p className="verify-hint" role="status">{locationMessage}</p>}
      {levels.map((item, index) => (
        <Autocomplete
          key={item.key}
          id={`residence-${item.key}`}
          label={item.label}
          level={item.key}
          parentCode={index > 0 ? selected[index - 1]?.kode : undefined}
          value={selected[index]}
          disabled={index > 0 && !selected[index - 1]}
          onChange={(value) => setSelected((current) => {
            const next = [...current];
            next[index] = value;
            for (let child = index + 1; child < levels.length; child++) next[child] = undefined;
            return next;
          })}
        />
      ))}
      <input type="hidden" name="residence_village_code" value={village?.kode ?? ""} />
      <p className="verify-hint">Pilih sampai desa/kelurahan agar lokasi domisili tercatat. Anda bisa mengetik nama untuk menyaring pilihan.</p>
      <p className="region-attribution">Pencarian lokasi oleh <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noreferrer">© OpenStreetMap contributors</a>.</p>
    </fieldset>
  );
}
