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
    if (p.part === 'owner' && f.owner === 'first') v = v.split(/\s+/)[0]
    return `[${v}]`
  })
  return (tags.length ? tags.join('') + ' ' : '') + sample.name
}
