// "Lihat" dari kartu aksi chat: /todo?lihat=ID, /pengingat?lihat=ID, /catatan?lihat=ID.
// Halaman tujuan memilih filter yang memuat item itu, membuka pratinjaunya (detail), lalu
// menggulir & menyorot barisnya sebentar. Parameter ?lihat dihapus lagi supaya muat ulang tidak mengulang.
import { nextTick, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { state, toast, refreshData } from './store'

/** Urutan bawaan daftar: yang paling terakhir dibuat di atas (id naik sesuai waktu dibuat). */
export const newestFirst = (a, b) => b.id - a.id

/** Tujuan tombol "Lihat" untuk satu item kartu aksi ({ kind, id }), atau null. */
export function revealTarget(it) {
  const path = { todo: '/todo', reminder: '/pengingat', note: '/catatan' }[it?.kind]
  return path && it.id ? { path, query: { lihat: String(it.id) } } : null
}

/**
 * Pasang di halaman daftar. items() = data halaman itu (dari state), open(x) = pilih filter & buka
 * pratinjau item x (dipanggil sebelum digulir).
 */
export function useReveal(items, open) {
  const route = useRoute()
  const router = useRouter()
  watch(
    () => [route.query.lihat, state.loaded],
    async ([q, loaded]) => {
      const id = Number(q)
      if (!id || !loaded) return
      router.replace({ query: { ...route.query, lihat: undefined } })
      let x = items().find((it) => it.id === id)
      if (!x) {
        // Baru dibuat & data di halaman belum diperbarui: muat sekali lagi.
        await refreshData().catch(() => {})
        x = items().find((it) => it.id === id)
      }
      if (!x) {
        toast('Item itu sudah tidak ada', 'error')
        return
      }
      open(x)
      await nextTick()
      const el = document.querySelector(`[data-reveal="${id}"]`)
      if (!el) return
      el.scrollIntoView({ behavior: 'smooth', block: 'center' })
      el.classList.remove('revealed')
      void el.offsetWidth // mulai ulang animasi
      el.classList.add('revealed')
    },
    { immediate: true },
  )
}
