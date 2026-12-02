// Format judul todo Meegle (pref "meegleTitle", disusun server — core.RenderTitle). Di sini hanya label &
// pratinjau; logika yang sama ada di Mac (MeegleTitle di Client.swift) dan Android (MeegleTitle.kt).

export const titleParts = {
  priority: 'Prioritas',
  state: 'State / node',
  owner: 'Node owner',
  id: 'ID tiket',
  type: 'Jenis',
  project: 'Proyek'
}

export const defaultTitleFormat = () => ({
  owner: 'full',
  hideSelf: false,
  parts: Object.keys(titleParts).map((part, i) => ({ part, show: i < 3 }))
})

// Format nama owner di judul (sama dengan core.OwnerName di server).
export const ownerFormats = {
  full: 'Nama lengkap',
  first: 'Nama depan saja',
  last: 'Nama belakang saja',
  initials: 'Inisial (MZK)'
}

export function ownerName(n, f) {
  const w = (n || '').trim().split(/\s+/).filter(Boolean)
  if (!w.length) return ''
  if (f === 'first') return w[0]
  if (f === 'last') return w[w.length - 1]
  if (f === 'initials') return w.map((x) => (x.match(/[\p{L}\p{N}]/u) || [''])[0].toUpperCase()).join('') || w.join(' ')
  return w.join(' ')
}

// Blok info di detail todo Meegle (pref "meegleInfo", disusun server — core.RenderInfo).
export const infoParts = {
  link: 'Tautan tiket',
  priority: 'Prioritas',
  state: 'State / node',
  owner: 'Node owner',
  due: 'Tanggal tenggat (kalau ada)',
  created: 'Tanggal dibuat',
  ongoing: 'Lama berjalan (on going)'
}

export const defaultInfoFormat = () => ({ parts: Object.keys(infoParts).map((part) => ({ part, show: true })) })

const infoSample = {
  link: 'https://project.larksuite.com/app/story/detail/23487115',
  priority: 'priority: p0',
  state: 'state: Backend Development',
  owner: 'node owner: Budi Santoso',
  due: 'due: 2026-06-01',
  created: 'created: 2026-05-13',
  ongoing: 'on going: 1 bulan 2 hari'
}

export function previewInfo(f) {
  return (f?.parts || []).filter((p) => p.show && infoSample[p.part]).map((p) => infoSample[p.part]).join('\n')
}

// Contoh untuk pratinjau.
const sample = {
  name: 'Payment link feature',
  priority: 'P0',
  state: 'Backend Development',
  owner: 'Budi Santoso',
  id: '#23487115',
  type: 'Features',
  project: 'Singapay APP'
}

export function previewTitle(f) {
  const tags = (f?.parts || []).filter((p) => p.show && sample[p.part]).map((p) => {
    let v = sample[p.part]
    if (p.part === 'priority') v = v.toLowerCase()
    if (p.part === 'owner') v = ownerName(v, f.owner)
    return `[${v}]`
  })
  return (tags.length ? tags.join('') + ' ' : '') + sample.name
}
