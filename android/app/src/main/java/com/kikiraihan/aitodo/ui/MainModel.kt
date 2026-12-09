package com.kikiraihan.aitodo.ui

import android.app.Application
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.kikiraihan.aitodo.Api
import com.kikiraihan.aitodo.ApiException
import com.kikiraihan.aitodo.Batch
import com.kikiraihan.aitodo.ChatMessage
import com.kikiraihan.aitodo.ChatStreamEvent
import com.kikiraihan.aitodo.InboxSync
import com.kikiraihan.aitodo.Me
import com.kikiraihan.aitodo.Note
import com.kikiraihan.aitodo.Prefs
import com.kikiraihan.aitodo.Push
import com.kikiraihan.aitodo.Reminder
import com.kikiraihan.aitodo.SyncService
import com.kikiraihan.aitodo.Todo
import com.kikiraihan.aitodo.MeegleInfoFormat
import com.kikiraihan.aitodo.MeegleTitle
import com.kikiraihan.aitodo.WaGroup
import com.kikiraihan.aitodo.WhatsAppPrefs
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import org.json.JSONObject
import java.time.ZoneId

/**
 * Keadaan aplikasi: data dari server + sinkron. Selama aplikasi terbuka, long-poll /api/changes
 * membuat daftar langsung ikut berubah saat data diubah dari Mac / web / AI lain.
 */
class MainModel(app: Application) : AndroidViewModel(app) {
    val prefs = Prefs(app)

    var loggedIn by mutableStateOf(prefs.loggedIn)
        private set
    var me by mutableStateOf<Me?>(null)
        private set
    var todos by mutableStateOf<List<Todo>>(emptyList())
        private set
    var reminders by mutableStateOf<List<Reminder>>(emptyList())
        private set
    var notes by mutableStateOf<List<Note>>(emptyList())
        private set
    var chat by mutableStateOf<List<ChatMessage>>(emptyList())
        private set
    val batches = mutableStateMapOf<Long, Batch>()
    var loaded by mutableStateOf(false)
        private set
    var online by mutableStateOf(true)
        private set
    var chatBusy by mutableStateOf(false)
        private set
    /**
     * Jawaban asisten yang sedang mengalir kata per kata (pola tiara-monolith). Kosong = belum ada teks sama sekali
     * → layar menampilkan titik "mengetik"; berisi → teks tampil langsung dengan kursor berkedip.
     */
    var chatLive by mutableStateOf("")
        private set
    /** Isi kotak pesan chat (dikembalikan ke sini kalau kirim gagal, supaya tidak perlu diketik ulang). */
    var chatDraft by mutableStateOf("")
    /** Pengelompokan daftar per tab (Pengaturan → Tampilan); bawaan tanpa kelompok. */
    var todoGroup by mutableStateOf(Grouping.of(prefs.todoGroup))
        private set
    var reminderGroup by mutableStateOf(Grouping.of(prefs.reminderGroup))
        private set
    var noteGroup by mutableStateOf(Grouping.of(prefs.noteGroup))
        private set

    /** Gaya menu tab (Pengaturan → Tampilan). */
    var navStyle by mutableStateOf(NavStyle.of(prefs.navStyle))
        private set
    fun chooseNavStyle(s: NavStyle) { navStyle = s; prefs.navStyle = s.key; navLabels = prefs.navLabels(s.key) }

    /** Gaya Datar & Penuh: ikon + nama tab (true) atau ikon saja (false); diingat per gaya. */
    var navLabels by mutableStateOf(prefs.navLabels(prefs.navStyle))
        private set
    fun chooseNavLabels(on: Boolean) { navLabels = on; prefs.setNavLabels(navStyle.key, on) }

    fun chooseTodoGroup(g: Grouping) { todoGroup = g; prefs.todoGroup = g.key }
    fun chooseReminderGroup(g: Grouping) { reminderGroup = g; prefs.reminderGroup = g.key }
    fun chooseNoteGroup(g: Grouping) { noteGroup = g; prefs.noteGroup = g.key }

    /** Kelompok bisa dilipat (Pengaturan → Tampilan); bawaan mati = semua kelompok selalu terbuka. */
    var collapsibleGroups by mutableStateOf(prefs.collapsibleGroups)
        private set
    /** Kelompok yang dilipat, kunci "tab:judul" (disimpan supaya diingat). */
    var collapsedGroups by mutableStateOf(prefs.collapsedGroups)
        private set
    fun chooseCollapsibleGroups(on: Boolean) { collapsibleGroups = on; prefs.collapsibleGroups = on }

    /** Geser kiri/kanan untuk pindah tab & jarak gesernya (Pengaturan → Tampilan), disimpan lokal per perangkat. */
    var swipeTabs by mutableStateOf(prefs.swipeTabs)
        private set
    var swipeReach by mutableStateOf(SwipeReach.of(prefs.swipeReach))
        private set
    fun chooseSwipeTabs(on: Boolean) { swipeTabs = on; prefs.swipeTabs = on }
    fun chooseSwipeReach(r: SwipeReach) { swipeReach = r; prefs.swipeReach = r.key }

    /** Geser baris untuk aksi per tab ("todo" / "reminder" / "note", Pengaturan → Tampilan); mati = aksi lewat ketuk / tekan lama saja. */
    var swipeRows by mutableStateOf(listOf("todo", "reminder", "note").associateWith { prefs.swipeRows(it) })
        private set
    fun swipeRowsOn(tab: String): Boolean = swipeRows[tab] ?: true
    fun chooseSwipeRows(tab: String, on: Boolean) { swipeRows = swipeRows + (tab to on); prefs.setSwipeRows(tab, on) }

    /** Tombol ↻ di tab Todo (Pengaturan → Tampilan) & apakah ↻ sekalian minta sinkron Meegle (Pengaturan → Integrasi Meegle). */
    var showRefresh by mutableStateOf(prefs.showRefresh)
        private set
    var refreshMeegle by mutableStateOf(prefs.refreshMeegle)
        private set
    fun chooseShowRefresh(on: Boolean) { showRefresh = on; prefs.showRefresh = on }
    fun chooseRefreshMeegle(on: Boolean) { refreshMeegle = on; prefs.refreshMeegle = on }
    fun toggleGroup(key: String) {
        collapsedGroups = if (key in collapsedGroups) collapsedGroups - key else collapsedGroups + key
        prefs.collapsedGroups = collapsedGroups
    }

    /**
     * Status lipat untuk `sectioned` di satu tab; null = fitur mati (tidak ada buka/tutup).
     * Saat mencari ([searching]) semua kelompok terbuka supaya hasil pencarian langsung terlihat; kelompok yang
     * dilipat tetap diingat dan kembali terlipat setelah kolom cari dikosongkan.
     */
    fun folding(tab: String, searching: Boolean = false): Folding? = if (!collapsibleGroups || searching) null else Folding(
        collapsed = collapsedGroups.filter { it.startsWith("$tab:") }.map { it.removePrefix("$tab:") }.toSet(),
        toggle = { toggleGroup("$tab:$it") },
    )

    /** Urutan kelompok kategori per tab (tekan lama judul kelompok → Naikkan / Turunkan / …), disimpan di HP ini. */
    var groupOrders by mutableStateOf(listOf("todo", "reminder", "note").associateWith { prefs.groupOrder(it) })
        private set

    /**
     * Urutan kelompok untuk `sectioned` di satu tab; null = tidak bisa diurutkan (bukan menurut Kategori, atau sedang
     * mencari: hanya sebagian kelompok yang tampil). [known] = semua kategori yang masih dipakai di tab itu — kategori
     * lain dibuang dari urutan tersimpan.
     */
    fun groupReorder(tab: String, grouping: Grouping, groups: List<Section<*>>, known: Collection<String>, searching: Boolean): GroupReorder? {
        if (grouping != Grouping.Category || searching) return null
        val keys = groups.map { it.key }
        val saved = groupOrders[tab].orEmpty()
        val custom = keys.any { it in saved }
        if (keys.size < 2 && !custom) return null
        return GroupReorder(keys, custom) { key, move ->
            val next = if (move == GroupMove.Reset) GroupOrder.reset(keys, saved)
            else GroupOrder.place(GroupOrder.move(keys, key, move), saved, keep = known.map { it.trim() }.toSet() + "")
            groupOrders = groupOrders + (tab to next)
            prefs.setGroupOrder(tab, next)
            say(if (move == GroupMove.Reset) "Urutan kelompok kembali menurut abjad" else "Urutan kelompok disimpan")
        }
    }

    /** Urutan manual baris per tab (mode urutkan: seret ≡, atau tekan lama → Naikkan / Turunkan / …), disimpan di HP ini. */
    var itemOrders by mutableStateOf(listOf("todo", "reminder").associateWith { prefs.itemOrder(it) })
        private set

    private fun setItemOrder(tab: String, order: List<Long>) {
        itemOrders = itemOrders + (tab to order)
        prefs.setItemOrder(tab, order)
    }

    /**
     * Kendali urutan satu baris di mode urutkan. [ids] = baris kelompoknya (urutan yang tampil), [keep] = id yang masih
     * ada di tab itu (sisanya dibuang dari urutan tersimpan), [drag] = status seret daftar itu.
     */
    fun rowSort(tab: String, section: String, ids: List<Long>, id: Long, keep: Set<Long>, drag: DragOrder): RowSort {
        val saved = itemOrders[tab].orEmpty()
        return RowSort(
            index = ids.indexOf(id), count = ids.size, custom = ids.any { it in saved },
            move = { m ->
                if (m == GroupMove.Reset) {
                    setItemOrder(tab, GroupOrder.reset(ids, saved))
                    say("Urutan kembali menurut waktu")
                } else {
                    setItemOrder(tab, GroupOrder.place(GroupOrder.move(ids, id, m), saved, keep))
                    say("Urutan disimpan")
                }
            },
            onDragStart = { drag.start(section, ids, id) },
            onDrag = { drag.drag(it) },
            onDragEnd = {
                drag.end()?.let { (before, after) ->
                    if (after != before) {
                        setItemOrder(tab, GroupOrder.place(after, itemOrders[tab].orEmpty(), keep))
                        say("Urutan disimpan")
                    }
                }
            },
        )
    }

    /** Pesan singkat (snackbar). */
    var message by mutableStateOf<String?>(null)

    /**
     * "Lihat" dari kartu aksi chat: item yang harus dibuka di tabnya (MainScreen pindah tab, layar tab memilih filter
     * yang memuatnya lalu membuka pratinjau dan mengosongkan ini lagi).
     */
    var reveal by mutableStateOf<Reveal?>(null)

    val zone: ZoneId
        get() = try {
            ZoneId.of(me?.timezone?.ifBlank { null } ?: ZoneId.systemDefault().id)
        } catch (_: Exception) {
            ZoneId.systemDefault()
        }

    private val api: Api get() = prefs.api()
    private var rev = 0L
    private var pollJob: Job? = null

    fun say(text: String) {
        message = text
    }

    private fun fail(e: Exception) {
        if (e is ApiException && e.unauthorized) {
            signedOut()
            say("Sesi berakhir — masuk lagi")
            return
        }
        say(e.message ?: "Terjadi kesalahan")
    }

    /** Jalankan aksi ke server; gagal → pesan. Setelah berhasil, data dimuat ulang. */
    fun act(done: String? = null, reload: Boolean = true, f: suspend (Api) -> Unit) {
        viewModelScope.launch {
            try {
                f(api)
                done?.let(::say)
                if (reload) refresh()
            } catch (e: Exception) {
                fail(e)
            }
        }
    }

    suspend fun login(server: String, username: String, password: String, device: String) {
        val l = Api(server, null).loginDevice(username, password, device)
        prefs.server = server
        prefs.username = username
        prefs.token = l.token
        prefs.lastNotification = -1
        loggedIn = true
        start()
    }

    fun start() {
        if (!loggedIn) return
        viewModelScope.launch {
            try {
                InboxSync.pull(getApplication())
            } catch (_: Exception) {
            }
            Push.setup(getApplication())
        }
        refresh()
        poll()
    }

    fun stopPolling() {
        pollJob?.cancel()
        pollJob = null
    }

    fun poll() {
        if (pollJob?.isActive == true || !loggedIn) return
        pollJob = viewModelScope.launch {
            var failures = 0
            while (isActive && loggedIn) {
                try {
                    val next = api.changes(rev, wait = rev != 0L)
                    online = true
                    failures = 0
                    if (next != rev) {
                        rev = next
                        refresh()
                    }
                } catch (e: ApiException) {
                    if (e.unauthorized) return@launch signedOut()
                    online = false
                    failures++
                    delay(minOf(30_000L, 1_000L shl minOf(failures, 5)))
                }
            }
        }
    }

    fun refresh() {
        viewModelScope.launch {
            try {
                val a = api
                me = a.me()
                todos = a.todos("all")
                reminders = a.reminders()
                notes = a.notes()
                loaded = true
                online = true
            } catch (e: Exception) {
                if (e is ApiException && e.status == 0) online = false else fail(e)
            }
        }
    }

    /** Tombol "Lihat" di kartu aksi: baru dibuat & belum termuat → muat sekali dulu; sudah tidak ada → pesan singkat. */
    fun openCreated(kind: String, id: Long) {
        fun present() = when (kind) {
            "todo" -> todos.any { it.id == id }
            "reminder" -> reminders.any { it.id == id }
            "note" -> notes.any { it.id == id }
            else -> false
        }
        viewModelScope.launch {
            if (!present()) try {
                val a = api
                todos = a.todos("all")
                reminders = a.reminders()
                notes = a.notes()
            } catch (_: Exception) {
            }
            if (present()) reveal = Reveal(kind, id)
            else say(when (kind) { "todo" -> "Todo itu sudah dihapus"; "reminder" -> "Pengingat itu sudah dihapus"; else -> "Catatan itu sudah dihapus" })
        }
    }

    fun loadChat() {
        if (!prefs.loggedIn) return
        viewModelScope.launch {
            try {
                val p = api.chat()
                chat = p.messages
                batches.putAll(p.batches)
            } catch (e: Exception) {
                fail(e)
            }
        }
    }

    /**
     * Kirim pesan ke asisten. Pesan pengguna langsung tampil (sementara, id negatif) sambil menunggu
     * jawaban; jawaban mengalir kata per kata ke [chatLive] (titik "mengetik" hanya sampai teks pertama datang).
     * Setelah server selesai, semuanya diganti pesan asli dari server. Gagal = pesan sementara dibuang
     * dan teksnya kembali ke kotak pesan.
     */
    fun sendChat(text: String) {
        if (text.isBlank() || chatBusy) return
        // Perintah /clear = hapus semua pesan (dikonfirmasi dulu di MainScreen), tidak dikirim ke asisten.
        if (isClearCommand(text)) {
            confirmClearChat = true
            return
        }
        chatBusy = true
        chatLive = ""
        val pending = ChatMessage(-System.nanoTime(), "user", text, 0)
        chat = chat + pending
        viewModelScope.launch {
            var saved = false
            try {
                api.chatStream(text).collect { e ->
                    when (e) {
                        is ChatStreamEvent.User -> saved = true
                        is ChatStreamEvent.Delta -> chatLive += e.text
                        ChatStreamEvent.Reset -> chatLive = ""
                        is ChatStreamEvent.Done -> {
                            chatLive = ""
                            chat = chat.filter { it.id != pending.id } + e.messages
                            e.batch?.let { batches[it.id] = it }
                            refresh()
                        }
                    }
                }
            } catch (e: Exception) {
                chatLive = ""
                if (saved) {
                    loadChat() // pesan pengguna sudah tersimpan di server: ambil riwayat asli
                } else {
                    chat = chat.filter { it.id != pending.id }
                    if (chatDraft.isBlank()) chatDraft = text
                }
                fail(e)
            } finally {
                chatBusy = false
            }
        }
    }

    /** Dialog konfirmasi hapus riwayat chat (tombol di header atau perintah /clear). */
    var confirmClearChat by mutableStateOf(false)

    /** Hapus riwayat chat (sama dengan Mac → Hapus riwayat chat; dikonfirmasi di layar). */
    fun clearChat() = act("Riwayat chat dihapus", reload = false) { a ->
        a.clearChat()
        chat = emptyList()
        batches.clear()
    }

    /** Model AI bawaan untuk chat (0 = ikuti bawaan server). */
    fun setDefaultModel(id: Long) = act("Model AI disimpan") { a -> a.setDefaultModel(id) }

    /** Pengaturan WhatsApp (nomor & grup tujuan, pesan rutin pagi & malam, pengingat) — disimpan di server. */
    fun saveWhatsApp(w: WhatsAppPrefs) = act("Pengaturan WhatsApp disimpan") { a -> a.saveWhatsApp(w) }

    /** Tambah grup WhatsApp lewat tautan undangan (nomor pengirim bergabung); hapus = berhenti mengirim ke grup itu. */
    fun joinWhatsAppGroup(link: String) = act { a -> say("Grup “${a.joinWhatsAppGroup(link).ifBlank { "tanpa nama" }}” ditambahkan") }
    fun removeWhatsAppGroup(saved: WhatsAppPrefs, g: WaGroup) =
        act("Grup dihapus dari tujuan") { a -> a.removeWhatsAppGroup(saved.groups.filter { it.id != g.id }) }

    /** Integrasi Meegle (sinkron dari aplikasi Mac) & format judul todo Meegle — disimpan di server. */
    fun setMeegle(on: Boolean) = act(if (on) "Integrasi Meegle aktif" else "Integrasi Meegle dimatikan") { a -> a.setMeegle(on) }

    fun saveMeegleTitle(f: MeegleTitle) = act("Format judul disimpan") { a -> a.saveMeegleTitle(f) }
    fun saveMeegleInfo(f: MeegleInfoFormat) = act("Format info disimpan") { a -> a.saveMeegleInfo(f) }

    /** Sedang memuat ulang lewat tombol ↻ (ikon diputar / dimatikan sementara). */
    var syncing by mutableStateOf(false)
        private set

    /**
     * Tombol ↻ di tab Todo: muat ulang semua data dari server, sekaligus minta aplikasi Mac menjalankan sinkron Meegle
     * (kalau integrasinya aktif) — todo Meegle baru masuk lewat long-poll begitu Mac selesai.
     */
    fun resync() {
        if (syncing) return
        syncing = true
        viewModelScope.launch {
            try {
                val a = api
                val meegle = refreshMeegle && me?.meegle?.let { it.enabled && it.infoSupported } == true
                if (meegle) runCatching { a.requestMeegleSync() }
                me = a.me()
                todos = a.todos("all")
                reminders = a.reminders()
                notes = a.notes()
                loaded = true
                online = true
                say(if (meegle) "Disinkronkan · sinkron Meegle diminta ke Mac" else "Disinkronkan")
            } catch (e: Exception) {
                if (e is ApiException && e.status == 0) online = false else fail(e)
            } finally {
                syncing = false
            }
        }
    }

    fun testWhatsApp() = act(reload = false) { a -> say("Tes terkirim ke ${a.testWhatsApp()} tujuan WhatsApp") }

    fun batchAction(id: Long, action: String) = act(reload = true) { a -> batches[id] = a.batchAction(id, action) }

    fun saveTodo(id: Long?, fields: JSONObject) = act(if (id == null) "Todo ditambahkan" else "Todo disimpan") { a ->
        if (id == null) a.createTodo(fields) else a.updateTodo(id, fields)
    }

    fun toggleTodo(t: Todo) = act(if (t.done) "Dibuka lagi" else "Selesai") { a ->
        if (t.done) a.reopenTodo(t.id) else a.completeTodo(t.id)
    }

    fun saveNote(id: Long?, body: JSONObject) = act("Catatan disimpan") { a -> if (id == null) a.createNote(body) else a.updateNote(id, body) }

    fun signedOut() {
        stopPolling()
        SyncService.stop(getApplication())
        prefs.clearSession()
        loggedIn = false
        me = null
        todos = emptyList(); reminders = emptyList(); notes = emptyList(); chat = emptyList()
        batches.clear()
        loaded = false
        rev = 0
    }

    /** Data contoh untuk tes tampilan (Robolectric) — tidak dipakai aplikasi. */
    internal fun demo(me: Me, todos: List<Todo>, reminders: List<Reminder>, notes: List<Note>, chat: List<ChatMessage>, batches: List<Batch>) {
        this.me = me
        this.todos = todos
        this.reminders = reminders
        this.notes = notes
        this.chat = chat
        batches.forEach { this.batches[it.id] = it }
        loggedIn = true
        loaded = true
    }

    /** Untuk tes tampilan: jawaban yang sedang mengalir ("" = baru titik mengetik). */
    internal fun demoLive(text: String) {
        chatBusy = true
        chatLive = text
    }

    fun logout() {
        viewModelScope.launch {
            try {
                api.logout()
            } catch (_: Exception) {
            }
            signedOut()
        }
    }
}

/** Perintah `/clear` di kotak pesan chat (sama dengan Mac `ChatCommand.isClear` & web). */
fun isClearCommand(text: String): Boolean = text.trim().lowercase() == "/clear"

/** Item yang dibuka lewat "Lihat" di kartu aksi chat: [kind] = todo | reminder | note. */
data class Reveal(val kind: String, val id: Long)
