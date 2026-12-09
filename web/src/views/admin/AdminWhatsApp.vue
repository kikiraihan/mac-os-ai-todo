<script setup>
// Admin → WhatsApp: koneksi WAHA, session pengirim (pilih / buat / scan QR), kirim tes, dan log pesan —
// pola halaman "Pengaturan WhatsApp" + "Simulator Kirim WA" di katilidev.
// WAHA dipakai bersama katilidev: session yang bukan buatan AI Todo hanya bisa dilihat & dipilih.
// Alamat & API key WAHA hanya dari .env server (tidak pernah dikirim ke sini).
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { del, get, post, put } from '../../api'
import { toast, errorText } from '../../store'
import { friendlyStamp } from '../../dates'
import Icon from '../../components/Icon.vue'

const tab = ref(readTab())
const info = ref(null) // GET /admin/whatsapp
const loading = ref(false)
const busy = ref('') // nama aksi yang sedang berjalan
const newName = ref('aitodo')
const qr = ref(null) // { name, status, qr }
let qrTimer = null
const test = ref({ number: '', text: '' })

function readTab() {
  try {
    const t = localStorage.getItem('admin-wa-tab')
    return ['koneksi', 'akses', 'grup', 'log'].includes(t) ? t : 'koneksi'
  } catch {
    return 'koneksi'
  }
}
function setTab(t) {
  tab.value = t
  try {
    localStorage.setItem('admin-wa-tab', t)
  } catch {
    // abaikan (mode privat)
  }
  if (t === 'log' && !list.value) loadList()
  if (t === 'grup' && !groups.value) loadGroups()
}

const statusLabel = {
  WORKING: 'Terhubung',
  SCAN_QR_CODE: 'Perlu scan QR',
  STARTING: 'Memulai…',
  STOPPED: 'Berhenti',
  FAILED: 'Gagal',
  NOT_FOUND: 'Belum ada',
}
const statusClass = (s) => (s === 'WORKING' ? 'ok' : s === 'SCAN_QR_CODE' || s === 'STARTING' ? 'warn' : 'danger')
const phoneOf = (s) => (s.me?.id ? '+' + s.me.id.split('@')[0] : '')

async function load() {
  loading.value = true
  try {
    info.value = await get('/admin/whatsapp')
    if (!accessDirty.value) resetAccessForm()
  } catch (e) {
    toast(errorText(e), 'error')
  } finally {
    loading.value = false
  }
}

// Mengembalikan true kalau aksi berhasil (mis. kartu QR hanya dibuka setelah session benar-benar dibuat).
async function act(name, fn, done) {
  busy.value = name
  try {
    await fn()
    if (done) toast(done)
    await load()
    return true
  } catch (e) {
    toast(errorText(e), 'error')
    return false
  } finally {
    busy.value = ''
  }
}

const useSession = (name) =>
  act('use:' + name, () => put('/admin/whatsapp/session', { session: name }), `Pesan sekarang dikirim lewat session “${name}”`)
const resetSession = () =>
  act('use:', () => put('/admin/whatsapp/session', { session: '' }), 'Kembali ke session dari .env (WAHA_SESSION)')

async function createSession() {
  const name = newName.value.trim()
  const ok = await act('create', () => post('/admin/whatsapp/sessions', { name }), `Session “${name}” dibuat — scan QR untuk memasangkan nomor`)
  if (ok) openQR(name)
}

async function sessionAction(s, action) {
  const ask = {
    stop: `Hentikan session “${s.name}”? Pesan tidak terkirim sampai dinyalakan lagi.`,
    logout: `Logout session “${s.name}”? Nomor WhatsApp terputus dan harus scan QR ulang.`,
    delete: `Hapus session “${s.name}” dari WAHA? Pairing nomor ikut hilang.`,
  }[action]
  if (ask && !confirm(ask)) return
  const label = { start: 'dinyalakan', stop: 'dihentikan', restart: 'dimulai ulang', logout: 'logout', delete: 'dihapus' }[action]
  await act(action + ':' + s.name, () =>
    action === 'delete' ? del(`/admin/whatsapp/sessions/${encodeURIComponent(s.name)}`)
      : post(`/admin/whatsapp/sessions/${encodeURIComponent(s.name)}/${action}`), `Session “${s.name}” ${label}`)
}

// QR: dimuat ulang tiap 5 detik sampai nomor terpasang (status WORKING), seperti katilidev.
async function pollQR() {
  if (!qr.value) return
  try {
    const res = await get(`/admin/whatsapp/sessions/${encodeURIComponent(qr.value.name)}`)
    qr.value = { name: qr.value.name, status: res.session.status, qr: res.qr || null, me: res.session.me, error: res.qrError || '' }
    if (res.session.status === 'WORKING') {
      stopQR()
      toast(`Nomor terhubung ke session “${res.session.name}”`)
      qr.value = { ...qr.value, done: true }
      load()
    }
  } catch (e) {
    qr.value = { ...qr.value, error: errorText(e) }
  }
}
function openQR(name) {
  stopQR()
  qr.value = { name, status: 'STARTING', qr: null }
  pollQR()
  qrTimer = setInterval(pollQR, 5000)
}
function stopQR() {
  clearInterval(qrTimer)
  qrTimer = null
}
function closeQR() {
  stopQR()
  qr.value = null
}

async function sendTest() {
  busy.value = 'test'
  try {
    const res = await post('/admin/whatsapp/test', test.value)
    toast(`Terkirim ke ${res.to} lewat session “${res.session}”`)
    test.value.text = ''
    if (list.value) loadList()
    load()
  } catch (e) {
    toast(errorText(e), 'error')
  } finally {
    busy.value = ''
  }
}

// --- Akses pengguna --------------------------------------------------------------------
// Siapa yang boleh memakai WhatsApp. Bawaan dari WAHA_USERS (.env); setelah diatur di sini, pilihan admin yang berlaku.
const access = ref({ all: true, users: new Set() })
const accessDirty = ref(false)
const userQuery = ref('')

function resetAccessForm() {
  const a = info.value?.access
  if (!a) return
  access.value = { all: a.all, users: new Set(a.users) }
  accessDirty.value = false
}
function setAll(all) {
  access.value = { ...access.value, all }
  accessDirty.value = true
}
function toggleUser(name) {
  const users = new Set(access.value.users)
  users.has(name) ? users.delete(name) : users.add(name)
  access.value = { ...access.value, users }
  accessDirty.value = true
}
function selectShown(on) {
  const users = new Set(access.value.users)
  for (const u of shownAccounts.value) on ? users.add(u.username) : users.delete(u.username)
  access.value = { ...access.value, users }
  accessDirty.value = true
}
const shownAccounts = computed(() => {
  const q = userQuery.value.trim().toLowerCase()
  const list = info.value?.accounts || []
  return q ? list.filter((u) => u.username.includes(q) || (u.displayName || '').toLowerCase().includes(q)) : list
})
const envText = computed(() => {
  const a = info.value?.access
  if (!a) return ''
  return a.envAll ? 'semua pengguna' : a.envUsers.length ? a.envUsers.join(', ') : 'tidak ada'
})

async function saveAccess(mode) {
  if (mode === 'env' && !confirm(`Kembali ke WAHA_USERS dari .env (${envText.value})?`)) return
  if (mode === 'list' && access.value.users.size === 0 &&
    !confirm('Tidak ada pengguna yang dipilih — semua pengguna berhenti menerima WhatsApp. Lanjutkan?')) return
  busy.value = 'access'
  try {
    const body = mode === 'list' ? { mode, users: [...access.value.users] } : { mode }
    const res = await put('/admin/whatsapp/access', body)
    info.value = { ...info.value, access: res.access, allUsers: res.access.all, users: res.access.users }
    resetAccessForm()
    toast(res.access.all ? 'Semua pengguna boleh memakai WhatsApp' : `${res.access.users.length} pengguna boleh memakai WhatsApp`)
  } catch (e) {
    toast(errorText(e), 'error')
  } finally {
    busy.value = ''
  }
}

// --- Grup tujuan -----------------------------------------------------------------------
// Grup yang diikuti nomor pengirim; yang dicentang boleh dipilih pengguna sebagai tujuan (maks. 3 per pengguna).
const groups = ref(null) // { allowed, available, session, max, error }
const groupSel = ref(new Set())
const groupsDirty = ref(false)
const groupQuery = ref('')

async function loadGroups() {
  try {
    groups.value = await get('/admin/whatsapp/groups')
    groupSel.value = new Set(groups.value.allowed.map((g) => g.id))
    groupsDirty.value = false
  } catch (e) {
    toast(errorText(e), 'error')
  }
}
// Daftar = grup pengirim + grup yang sudah dibuka tapi tidak terlihat lagi (mis. WAHA sedang tidak terjangkau).
const groupRows = computed(() => {
  if (!groups.value) return []
  const rows = [...groups.value.available]
  for (const g of groups.value.allowed) if (!rows.some((x) => x.id === g.id)) rows.push({ ...g, missing: true })
  const q = groupQuery.value.trim().toLowerCase()
  return q ? rows.filter((g) => (g.name || '').toLowerCase().includes(q) || g.id.includes(q)) : rows
})
function toggleGroup(id) {
  const s = new Set(groupSel.value)
  s.has(id) ? s.delete(id) : s.add(id)
  groupSel.value = s
  groupsDirty.value = true
}
async function saveGroups() {
  busy.value = 'groups'
  try {
    const res = await put('/admin/whatsapp/groups', { ids: [...groupSel.value] })
    groups.value = { ...groups.value, allowed: res.allowed }
    groupSel.value = new Set(res.allowed.map((g) => g.id))
    groupsDirty.value = false
    toast(res.allowed.length ? `${res.allowed.length} grup bisa dipilih pengguna` : 'Kirim ke grup dimatikan')
  } catch (e) {
    toast(errorText(e), 'error')
  } finally {
    busy.value = ''
  }
}

// --- Log pesan -------------------------------------------------------------------------
const list = ref(null) // { items, total, page, size, retentionDays }
const f = ref({ q: '', kind: '', status: '' })
const page = ref(1)
const selected = ref(new Set())
const kinds = { morning: 'Pesan pagi', evening: 'Pesan malam', reminder: 'Pengingat', test: 'Tes pengguna', admin: 'Tes admin' }
const pages = computed(() => (list.value ? Math.max(1, Math.ceil(list.value.total / list.value.size)) : 1))
const allChecked = computed(() => list.value?.items.length > 0 && list.value.items.every((x) => selected.value.has(x.id)))

async function loadList() {
  const p = new URLSearchParams({ page: page.value, size: 50 })
  for (const [k, v] of Object.entries(f.value)) if (v) p.set(k, v)
  try {
    list.value = await get(`/admin/whatsapp/messages?${p}`)
    selected.value = new Set()
  } catch (e) {
    toast(errorText(e), 'error')
  }
}
function search() {
  page.value = 1
  loadList()
}
function reset() {
  f.value = { q: '', kind: '', status: '' }
  search()
}
function go(p) {
  page.value = p
  loadList()
}
function toggle(id) {
  const s = new Set(selected.value)
  s.has(id) ? s.delete(id) : s.add(id)
  selected.value = s
}
function toggleAll() {
  selected.value = allChecked.value ? new Set() : new Set(list.value.items.map((x) => x.id))
}
async function remove(all) {
  if (!confirm(all ? 'Kosongkan SEMUA log pesan WhatsApp?' : `Hapus ${selected.value.size} log terpilih?`)) return
  try {
    const res = await post('/admin/whatsapp/messages/delete', all ? { all: true } : { ids: [...selected.value] })
    toast(`${res.deleted} log dihapus`)
    await Promise.all([loadList(), load()])
  } catch (e) {
    toast(errorText(e), 'error')
  }
}

const fmtMs = (ms) => (ms >= 1000 ? `${(ms / 1000).toFixed(1)} s` : `${Math.round(ms)} ms`)

onMounted(() => {
  load()
  if (tab.value === 'log') loadList()
  if (tab.value === 'grup') loadGroups()
})
onUnmounted(stopQR)
</script>

<template>
  <div class="page wide">
    <div class="page-head">
      <h1>WhatsApp</h1>
      <button class="btn" :disabled="loading" @click="tab === 'log' ? loadList() : tab === 'grup' ? loadGroups() : null; load()">
        <Icon name="refresh" :size="18" /> Muat ulang
      </button>
    </div>

    <div class="seg tabs" role="tablist" aria-label="Bagian">
      <button role="tab" :class="{ on: tab === 'koneksi' }" :aria-selected="tab === 'koneksi'" @click="setTab('koneksi')">Koneksi & session</button>
      <button role="tab" :class="{ on: tab === 'akses' }" :aria-selected="tab === 'akses'" @click="setTab('akses')">Akses pengguna</button>
      <button role="tab" :class="{ on: tab === 'grup' }" :aria-selected="tab === 'grup'" @click="setTab('grup')">Grup</button>
      <button role="tab" :class="{ on: tab === 'log' }" :aria-selected="tab === 'log'" @click="setTab('log')">Log pesan</button>
    </div>

    <template v-if="tab === 'koneksi'">
      <div v-if="info && !info.configured" class="card">
        <h3>Belum diatur</h3>
        <p class="muted small">Notifikasi WhatsApp mati karena <code>WAHA_BASE_URL</code> kosong. Di VPS ini AI Todo memakai WAHA milik
          katilidev: isi <code>COMPOSE_FILE</code>, <code>WAHA_BASE_URL=http://katilidev-waha:3000</code>, <code>WAHA_API_KEY</code>, dan
          <code>WAHA_USERS</code> di <code>.env</code> server, lalu jalankan ulang (lihat DEPLOY.md §4b).</p>
      </div>

      <template v-else-if="info">
        <div class="stats">
          <div class="stat"><span class="muted small">Session pengirim</span><b class="mono">{{ info.session }}</b></div>
          <div class="stat"><span class="muted small">Terkirim 7 hari</span><b>{{ info.sent7d }}</b></div>
          <div class="stat"><span class="muted small">Gagal 7 hari</span><b :class="{ bad: info.failed7d }">{{ info.failed7d }}</b></div>
          <div class="stat"><span class="muted small">Pengguna</span>
            <b class="small">{{ info.allUsers ? 'Semua' : info.users.join(', ') }}</b></div>
        </div>

        <section class="card">
          <h3>Koneksi WAHA</h3>
          <dl class="kv small">
            <dt>Alamat</dt><dd class="mono">{{ info.baseUrl }}</dd>
            <dt>API key</dt><dd>{{ info.hasKey ? 'Terpasang' : 'Kosong' }} <span class="muted">(WAHA_API_KEY, hanya di .env)</span></dd>
            <dt>Session bawaan</dt><dd class="mono">{{ info.envSession }} <span class="muted">(WAHA_SESSION)</span></dd>
            <dt>Boleh dipakai</dt>
            <dd>{{ info.allUsers ? 'semua pengguna' : info.users.join(', ') || 'tidak ada' }}
              <span class="muted">({{ info.access?.source === 'admin' ? 'diatur di admin' : 'WAHA_USERS' }})</span>
              <a href="#" class="small" @click.prevent="setTab('akses')">Atur</a></dd>
          </dl>
          <p v-if="info.error" class="small err-msg">WAHA tidak bisa dihubungi: {{ info.error }}</p>
        </section>

        <section class="card">
          <div class="row head">
            <h3 class="grow">Session</h3>
            <button v-if="info.session !== info.envSession" class="btn sm" :disabled="!!busy" @click="resetSession">
              Kembali ke {{ info.envSession }}
            </button>
          </div>
          <p class="muted small">Satu session = satu nomor WhatsApp pengirim. WAHA dipakai bersama katilidev: session
            <span class="tag">Bersama</span> hanya bisa dipilih; menghentikan, logout, atau menghapusnya dilakukan dari katilidev.</p>
          <div v-if="!info.sessions.length && !info.error" class="empty">Belum ada session di WAHA.</div>
          <div class="sessions">
            <div v-for="s in info.sessions" :key="s.name" class="session" :class="{ active: s.active }">
              <div class="grow">
                <div class="row">
                  <b class="mono">{{ s.name }}</b>
                  <span class="tag" :class="statusClass(s.status)">{{ statusLabel[s.status] || s.status }}</span>
                  <span v-if="s.active" class="tag accent">Dipakai AI Todo</span>
                  <span v-if="!s.owned" class="tag">Bersama</span>
                </div>
                <div class="small muted">{{ [s.me?.pushName, phoneOf(s), s.engine].filter(Boolean).join(' · ') || '—' }}</div>
              </div>
              <div class="row actions-row">
                <button v-if="!s.active" class="btn sm primary" :disabled="!!busy" @click="useSession(s.name)">Pakai</button>
                <button v-if="s.status === 'SCAN_QR_CODE'" class="btn sm" @click="openQR(s.name)">Scan QR</button>
                <template v-if="s.owned">
                  <button v-if="s.status === 'STOPPED' || s.status === 'FAILED'" class="btn sm" :disabled="!!busy"
                    @click="sessionAction(s, 'start')">Mulai</button>
                  <button v-else class="btn sm" :disabled="!!busy" @click="sessionAction(s, 'restart')">Mulai ulang</button>
                  <button v-if="s.status !== 'STOPPED'" class="btn sm" :disabled="!!busy" @click="sessionAction(s, 'stop')">Hentikan</button>
                  <button v-if="s.status === 'WORKING'" class="btn sm" :disabled="!!busy" @click="sessionAction(s, 'logout')">Logout</button>
                  <button v-if="!s.active" class="btn sm danger-text" :disabled="!!busy" :aria-label="`Hapus session ${s.name}`"
                    @click="sessionAction(s, 'delete')"><Icon name="trash" :size="16" /></button>
                </template>
              </div>
            </div>
          </div>
          <form class="row new-session" @submit.prevent="createSession">
            <input v-model="newName" class="grow" type="text" maxlength="64" placeholder="nama session, mis. aitodo"
              aria-label="Nama session baru" pattern="[A-Za-z0-9_-]+" />
            <button class="btn" :disabled="!!busy || !newName.trim()"><Icon name="plus" :size="16" /> Session baru</button>
          </form>
          <p class="hint">Session baru memakai nomor WhatsApp sendiri (scan QR dari HP: WhatsApp → Perangkat tertaut → Tautkan perangkat).</p>
        </section>

        <section v-if="qr" class="card qr-card">
          <div class="row head">
            <h3 class="grow">Scan QR · <span class="mono">{{ qr.name }}</span></h3>
            <button class="icon-btn" aria-label="Tutup" @click="closeQR"><Icon name="x" :size="16" /></button>
          </div>
          <p v-if="qr.done" class="small">✅ Terhubung{{ qr.me?.pushName ? ` sebagai ${qr.me.pushName}` : '' }}. Klik <b>Pakai</b> di daftar
            session supaya AI Todo mengirim lewat nomor ini.</p>
          <template v-else>
            <img v-if="qr.qr" :src="qr.qr" alt="Kode QR WhatsApp" class="qr" />
            <p v-else class="muted small">{{ qr.error || `Menunggu QR… (status: ${statusLabel[qr.status] || qr.status})` }}</p>
            <p class="hint">Buka WhatsApp di HP → Perangkat tertaut → Tautkan perangkat, lalu arahkan kamera ke kode ini. Dimuat ulang tiap 5 detik.</p>
          </template>
        </section>

        <section class="card">
          <h3>Kirim tes</h3>
          <form class="test-form" @submit.prevent="sendTest">
            <label class="field"><span>Nomor tujuan</span>
              <input v-model="test.number" type="tel" inputmode="tel" placeholder="0812 3456 7890" required /></label>
            <label class="field"><span>Pesan (opsional)</span>
              <textarea v-model="test.text" rows="3" maxlength="2000" placeholder="✅ Tes WhatsApp dari admin AI Todo." /></label>
            <div class="actions">
              <button class="btn primary" :disabled="busy === 'test'"><Icon name="send" :size="16" /> Kirim lewat “{{ info.session }}”</button>
            </div>
          </form>
        </section>
      </template>
      <div v-else class="empty">Memuat…</div>
    </template>

    <template v-else-if="tab === 'akses'">
      <div v-if="info && !info.configured" class="card">
        <p class="muted small">Atur koneksi WAHA dulu (tab Koneksi & session).</p>
      </div>
      <section v-else-if="info" class="card">
        <h3>Siapa yang boleh memakai WhatsApp</h3>
        <p class="muted small">Hanya pengguna yang diizinkan yang melihat bagian WhatsApp di pengaturannya (web, Android, Mac) dan
          menerima pesan rutin & pengingat lewat WhatsApp. Pengguna yang dicabut langsung berhenti menerima pesan; nomornya tetap
          tersimpan kalau nanti diizinkan lagi.</p>
        <p class="small">
          <span class="tag" :class="info.access.source === 'admin' ? 'accent' : ''">
            {{ info.access.source === 'admin' ? 'Diatur di admin' : 'Dari .env (WAHA_USERS)' }}</span>
          <span class="muted"> · WAHA_USERS di .env: {{ envText }}</span>
        </p>
        <div class="seg access-seg" role="radiogroup" aria-label="Akses WhatsApp">
          <button role="radio" :class="{ on: access.all }" :aria-checked="access.all" @click="setAll(true)">Semua pengguna</button>
          <button role="radio" :class="{ on: !access.all }" :aria-checked="!access.all" @click="setAll(false)">Pengguna terpilih</button>
        </div>
        <template v-if="!access.all">
          <div class="row user-tools">
            <input v-model="userQuery" type="search" class="grow" placeholder="Cari username / nama…" aria-label="Cari pengguna" />
            <button class="btn sm" type="button" @click="selectShown(true)">Pilih semua</button>
            <button class="btn sm" type="button" @click="selectShown(false)">Kosongkan</button>
          </div>
          <p class="small muted">{{ access.users.size }} dari {{ info.accounts.length }} pengguna dipilih</p>
          <div v-if="!shownAccounts.length" class="empty">Tidak ada pengguna yang cocok.</div>
          <ul class="user-list">
            <li v-for="u in shownAccounts" :key="u.username">
              <label class="check">
                <input type="checkbox" :checked="access.users.has(u.username)" @change="toggleUser(u.username)" />
                <b>{{ u.username }}</b>
                <span v-if="u.displayName && u.displayName !== u.username" class="muted">{{ u.displayName }}</span>
                <span v-if="u.disabled" class="tag">Nonaktif</span>
              </label>
            </li>
          </ul>
        </template>
        <div class="actions">
          <button v-if="info.access.source === 'admin'" class="btn" :disabled="!!busy" @click="saveAccess('env')">Kembali ke .env</button>
          <button v-if="accessDirty" class="btn" :disabled="!!busy" @click="resetAccessForm">Batal</button>
          <button class="btn primary" :disabled="!!busy || !accessDirty" @click="saveAccess(access.all ? 'all' : 'list')">Simpan</button>
        </div>
      </section>
      <div v-else class="empty">Memuat…</div>
    </template>

    <template v-else-if="tab === 'grup'">
      <div v-if="info && !info.configured" class="card">
        <p class="muted small">Atur koneksi WAHA dulu (tab Koneksi & session).</p>
      </div>
      <section v-else-if="groups" class="card">
        <h3>Grup yang boleh dipilih pengguna</h3>
        <p class="muted small">Daftar grup yang diikuti nomor pengirim (session <b class="mono">{{ groups.session }}</b>). Grup yang dicentang
          muncul di Pengaturan → WhatsApp pengguna (web, Android, Mac) sebagai tujuan, maks. 3 grup per pengguna. Tidak ada yang dicentang
          = kirim ke grup mati. Grup yang dibatalkan langsung berhenti menerima pesan.</p>
        <p class="wa-warn small">Pesan ke grup terbaca <b>semua anggota grup</b>. Bawaannya isi todo disembunyikan (hanya jumlah & tautan);
          pengguna sendiri yang bisa menampilkannya. Buka hanya grup yang memang untuk notifikasi AI Todo.</p>
        <p v-if="groups.error" class="small err-msg">Daftar grup tidak bisa diambil dari WAHA: {{ groups.error }}</p>
        <div class="row user-tools">
          <input v-model="groupQuery" type="search" class="grow" placeholder="Cari nama grup…" aria-label="Cari grup" />
        </div>
        <p class="small muted">{{ groupSel.size }} grup dibuka · nomor pengirim ada di {{ groups.available.length }} grup</p>
        <div v-if="!groupRows.length" class="empty">{{ groups.available.length ? 'Tidak ada grup yang cocok.' :
          'Nomor pengirim belum ikut grup mana pun. Masukkan nomor pengirim ke grup dari WhatsApp, lalu Muat ulang.' }}</div>
        <ul class="user-list">
          <li v-for="g in groupRows" :key="g.id">
            <label class="check">
              <input type="checkbox" :checked="groupSel.has(g.id)" @change="toggleGroup(g.id)" />
              <b>{{ g.name || 'Grup tanpa nama' }}</b>
              <span class="muted small mono">{{ g.id }}</span>
              <span v-if="g.missing" class="tag warn">Tidak terlihat di WAHA</span>
            </label>
          </li>
        </ul>
        <div class="actions">
          <button v-if="groupsDirty" class="btn" :disabled="!!busy" @click="loadGroups">Batal</button>
          <button class="btn primary" :disabled="!!busy || !groupsDirty" @click="saveGroups">Simpan</button>
        </div>
      </section>
      <div v-else class="empty">Memuat…</div>
    </template>

    <template v-else>
      <p class="muted small">Setiap percobaan kirim WhatsApp: pesan rutin pagi/malam, pengingat, dan tes. Isi pesan <b>tidak</b> disimpan
        (berisi todo pengguna) dan nomor / ID grup disamarkan.
        <template v-if="list">Log disimpan {{ list.retentionDays }} hari.</template></p>
      <div class="card">
        <form class="filters" @submit.prevent="search">
          <input v-model="f.q" type="search" class="grow" placeholder="Cari pengguna / nomor / session / error…" />
          <select v-model="f.kind" aria-label="Jenis">
            <option value="">Semua jenis</option>
            <option v-for="(label, k) in kinds" :key="k" :value="k">{{ label }}</option>
          </select>
          <select v-model="f.status" aria-label="Status">
            <option value="">Semua status</option>
            <option value="ok">Terkirim</option>
            <option value="error">Gagal</option>
          </select>
          <button class="btn primary"><Icon name="search" :size="18" /> Cari</button>
          <button class="btn" type="button" @click="reset">Reset</button>
        </form>
      </div>
      <div class="card scroll-x">
        <div class="row head">
          <span class="small muted grow">{{ list ? `${list.total} pesan` : 'Memuat…' }}</span>
          <button class="btn sm" :disabled="!selected.size" @click="remove(false)"><Icon name="trash" :size="16" /> Hapus terpilih</button>
          <button class="btn sm danger-text" :disabled="!list?.total" @click="remove(true)">Kosongkan</button>
        </div>
        <div v-if="list && !list.items.length" class="empty">Belum ada pesan yang cocok.</div>
        <table v-else-if="list" class="table">
          <thead>
            <tr>
              <th><input type="checkbox" aria-label="Pilih semua" :checked="allChecked" @change="toggleAll" /></th>
              <th>Waktu</th><th>Status</th><th>Jenis</th><th>Pengguna</th><th>Nomor</th><th>Session</th><th>Durasi</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="x in list.items" :key="x.id">
              <td><input type="checkbox" :aria-label="`Pilih log ${x.id}`" :checked="selected.has(x.id)" @change="toggle(x.id)" /></td>
              <td class="small nowrap">{{ friendlyStamp(x.createdAt) }}</td>
              <td>
                <span class="tag" :class="x.ok ? 'ok' : 'danger'">{{ x.ok ? 'Terkirim' : 'Gagal' }}</span>
                <div v-if="x.error" class="small err-msg">{{ x.error }}</div>
              </td>
              <td class="small">{{ kinds[x.kind] || x.kind }}<div class="muted">{{ x.chars }} karakter</div></td>
              <td class="small">{{ x.username || (x.userId ? `#${x.userId}` : 'admin') }}</td>
              <td class="small mono nowrap">{{ x.recipient }}</td>
              <td class="small mono">{{ x.session }}</td>
              <td class="small nowrap">{{ fmtMs(x.latencyMs) }}</td>
            </tr>
          </tbody>
        </table>
        <div v-if="list && pages > 1" class="row pager">
          <button class="btn sm" :disabled="page <= 1" @click="go(page - 1)">‹ Sebelumnya</button>
          <span class="small muted">Halaman {{ page }} / {{ pages }}</span>
          <button class="btn sm" :disabled="page >= pages" @click="go(page + 1)">Berikutnya ›</button>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.page.wide {
  max-width: 1100px;
}
.tabs {
  max-width: 560px;
  margin-bottom: 16px;
}
.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  word-break: break-all;
}
.nowrap {
  white-space: nowrap;
}
.kv {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 6px 16px;
  margin: 0;
}
.kv dt {
  color: var(--muted);
}
.kv dd {
  margin: 0;
}
.head {
  margin-bottom: 8px;
}
.sessions {
  display: grid;
  gap: 8px;
  margin: 12px 0;
}
.session {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  align-items: center;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: 10px;
}
.session.active {
  border-color: var(--accent);
}
.actions-row {
  gap: 6px;
}
.new-session {
  margin-top: 4px;
}
.qr {
  display: block;
  width: 240px;
  height: 240px;
  margin: 8px auto;
  image-rendering: pixelated;
  background: #fff;
  padding: 8px;
  border-radius: 8px;
}
.access-seg {
  max-width: 360px;
  margin: 12px 0;
}
.user-tools {
  margin-bottom: 4px;
}
.user-tools .grow {
  min-width: 220px; /* HP: kolom cari satu baris penuh, tombol turun ke bawahnya */
}
.user-list {
  list-style: none;
  margin: 8px 0 12px;
  padding: 0;
  max-height: 420px;
  overflow-y: auto;
  border-top: 1px solid var(--border);
}
.user-list li {
  padding: 8px 2px;
  border-bottom: 1px solid var(--border);
}
.user-list .check {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.filters select {
  width: auto;
}
.filters .grow {
  min-width: 220px;
}
.pager {
  justify-content: center;
  margin-top: 12px;
}
.bad {
  color: var(--danger);
}
.err-msg {
  color: var(--danger);
  max-width: 420px;
  word-break: break-word;
}
.danger-text {
  color: var(--danger);
}
.wa-warn {
  background: var(--warn-soft);
  color: var(--warn);
  padding: 8px 12px;
  border-radius: 8px;
}
</style>
