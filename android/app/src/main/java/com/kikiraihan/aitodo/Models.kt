package com.kikiraihan.aitodo

import org.json.JSONArray
import org.json.JSONObject

// Model data (sama dengan JSON server Go). JSON dibaca manual dengan org.json (bawaan Android).

data class User(val id: Long, val username: String, val displayName: String) {
    val name get() = displayName.ifBlank { username }
}

data class Me(
    val user: User,
    val timezone: String,
    val hideContent: Boolean,
    val sessionId: Long,
    val version: String,
    /** Asisten AI di server (model yang boleh dipilih pengguna); null = server lama / asisten mati. */
    val ai: AIInfo? = null,
    /** Model bawaan pilihan pengguna (0 = ikuti bawaan server). */
    val defaultModelId: Long = 0,
    /** Notifikasi WhatsApp; null = server belum memasang WAHA / akun ini tidak diizinkan (WAHA_USERS). */
    val whatsapp: WhatsAppPrefs? = null,
    /** Integrasi Meegle (impor dari aplikasi Mac) & format judulnya; null = server lama. */
    val meegle: MeegleInfo? = null,
)

/**
 * Pengaturan WhatsApp (sama dengan web → Pengaturan → WhatsApp). Jam "" = pesan rutin itu mati.
 * [groups] = ID grup tujuan (hanya dari [available], grup yang dibuka admin); isi todo di grup disembunyikan kecuali [groupContent].
 */
data class WhatsAppPrefs(
    val numbers: List<String>, val morning: String, val evening: String, val reminders: Boolean,
    val groups: List<String> = emptyList(), val groupContent: Boolean = false, val available: List<WaGroup> = emptyList(),
) {
    companion object {
        const val MAX_NUMBERS = 5
        const val MAX_GROUPS = 3
    }
}

/** Grup WhatsApp yang dibuka admin sebagai tujuan (hanya ID & nama). */
data class WaGroup(val id: String, val name: String)

data class AIModel(val id: Long, val label: String, val free: Boolean)

data class AIInfo(val enabled: Boolean, val defaultModelId: Long, val defaultModelLabel: String, val models: List<AIModel>)

data class Todo(
    val id: Long,
    val title: String,
    val notes: String,
    val status: String,
    val priority: String,
    val list: String,
    val dueDate: String,
    val dueTime: String,
    val source: String,
    /** RFC3339 UTC kapan ditandai selesai (kosong = belum selesai / server lama) — urutan filter Selesai. */
    val completedAt: String = "",
) {
    val done get() = status == "done"
    /** Salin = "Judul" + baris kosong + detail (sama dengan web & Mac). */
    fun copyText(titleOnly: Boolean = false) = if (titleOnly || notes.isBlank()) title else "$title\n\n$notes"
}

data class Reminder(
    val id: Long,
    val todoId: Long?,
    val title: String,
    val message: String,
    val scheduleText: String,
    val scheduleKind: String,
    val nextFireAt: String,
    val active: Boolean,
    /** RFC3339 UTC perubahan terakhir (ikut berubah saat selesai berbunyi / dijeda) — urutan "Selesai & jeda". */
    val updatedAt: String = "",
) {
    /** Salin = "Judul" + baris kosong + pesan (format sama dengan todo & Mac). */
    fun copyText(titleOnly: Boolean = false) = if (titleOnly || message.isBlank()) title else "$title\n\n$message"
}

data class Note(
    val id: Long,
    val title: String,
    val content: String,
    val list: String,
    val pinned: Boolean,
    val updatedAt: String,
) {
    fun copyText(titleOnly: Boolean = false) = if (titleOnly || content.isBlank()) title else "$title\n\n$content"
}

/** Satu notifikasi dari kotak masuk server (GET /api/notifications). */
data class InboxItem(
    val id: Long,
    val kind: String,
    val title: String,
    val body: String,
    val tag: String,
    val todoId: Long,
    val reminderId: Long,
    val text: String,
    val textTruncated: Boolean,
)

data class Inbox(val last: Long, val items: List<InboxItem>)

data class ChatMessage(val id: Long, val role: String, val content: String, val batchId: Long)

/** Kemajuan jawaban asisten selama POST /api/chat/stream ([Api.chatStream]). */
sealed interface ChatStreamEvent {
    /** Pesan pengguna sudah tersimpan di server. */
    data class User(val message: ChatMessage) : ChatStreamEvent
    /** Potongan teks jawaban: tambahkan ke teks yang sudah tampil. */
    data class Delta(val text: String) : ChatStreamEvent
    /** Buang teks yang sudah tampil (server mencoba model lain / menulis ulang jawaban). */
    data object Reset : ChatStreamEvent
    /** Hasil akhir: pesan pengguna + jawaban asisten tersimpan, kartu aksi (bila ada). */
    data class Done(val messages: List<ChatMessage>, val batch: Batch?) : ChatStreamEvent
}

/** Pengurai Server-Sent Events baris demi baris: kembalikan (nama event, data) saat event lengkap (baris kosong). */
class SseParser {
    private var name = ""
    private val data = mutableListOf<String>()

    fun line(l: String): Pair<String, String>? {
        when {
            l.isEmpty() -> {
                val event = if (data.isEmpty()) null else name.ifEmpty { "message" } to data.joinToString("\n")
                name = ""
                data.clear()
                return event
            }
            l.startsWith(":") -> {} // komentar (ping)
            l.startsWith("event:") -> name = l.substring(6).trim()
            l.startsWith("data:") -> data += l.substring(5).removePrefix(" ")
        }
        return null
    }
}

/** [kind] & [id]: todo / pengingat / catatan yang dibuat aksi ini (tombol "Lihat" di kartu aksi); kosong untuk aksi lain. */
data class BatchItem(val op: String, val summary: String, val kind: String = "", val id: Long = 0) {
    val viewable: Boolean get() = kind in listOf("todo", "reminder", "note") && id > 0
}

data class Batch(val id: Long, val status: String, val items: List<BatchItem>, val undoable: Boolean)

data class ChatPage(val messages: List<ChatMessage>, val batches: Map<Long, Batch>)

data class FcmConfig(val projectId: String, val appId: String, val apiKey: String, val senderId: String)

data class AppRelease(val version: String, val apk: Boolean)

// --- parsing -----------------------------------------------------------------------

internal fun JSONObject.str(k: String) = if (isNull(k)) "" else optString(k, "")
internal fun JSONObject.long(k: String) = if (isNull(k)) 0L else optLong(k, 0L)

internal inline fun <T> JSONArray?.mapObjects(f: (JSONObject) -> T): List<T> {
    if (this == null) return emptyList()
    return (0 until length()).map { f(getJSONObject(it)) }
}

object Parse {
    fun user(o: JSONObject) = User(o.long("id"), o.str("username"), o.str("displayName"))

    fun me(o: JSONObject) = Me(
        user = user(o.getJSONObject("user")),
        timezone = o.str("timezone"),
        hideContent = o.optJSONObject("prefs")?.optBoolean("hideContent") ?: false,
        sessionId = o.long("sessionId"),
        version = o.str("version"),
        ai = o.optJSONObject("ai")?.let(::aiInfo),
        defaultModelId = o.optJSONObject("prefs")?.long("defaultModelId") ?: 0,
        whatsapp = o.optJSONObject("whatsapp")?.takeIf { it.optBoolean("enabled") }?.let { w ->
            whatsAppPrefs(o.optJSONObject("prefs") ?: JSONObject(), w.optJSONArray("groups").mapObjects { g -> WaGroup(g.str("id"), g.str("name")) })
        },
        meegle = o.optJSONObject("prefs")?.let(::meegle),
    )

    fun meegle(p: JSONObject) = MeegleTitle.parse(p.optJSONObject("meegleTitle"))?.let {
        MeegleInfo(p.optBoolean("meegle"), it, p.str("meegleLastSync"), p.str("meegleLastSummary"),
            MeegleInfoFormat.parse(p.optJSONObject("meegleInfo")), p.has("meegleInfo"))
    }

    fun whatsAppPrefs(p: JSONObject, available: List<WaGroup> = emptyList()) = WhatsAppPrefs(
        numbers = p.optJSONArray("waNumbers")?.let { a -> (0 until a.length()).map { a.optString(it) }.filter { it.isNotBlank() } } ?: emptyList(),
        morning = if (p.has("waMorningTime")) p.str("waMorningTime") else "09:00",
        evening = if (p.has("waEveningTime")) p.str("waEveningTime") else "21:00",
        reminders = p.optBoolean("waReminders", true),
        groups = p.optJSONArray("waGroups")?.let { a -> (0 until a.length()).map { a.optString(it) }.filter { it.isNotBlank() } } ?: emptyList(),
        groupContent = p.optBoolean("waGroupContent"),
        available = available,
    )

    fun aiInfo(o: JSONObject) = AIInfo(
        enabled = o.optBoolean("enabled"),
        defaultModelId = o.long("defaultModelId"),
        defaultModelLabel = o.str("defaultModelLabel"),
        models = o.optJSONArray("models").mapObjects { m -> AIModel(m.long("id"), m.str("label").ifBlank { m.str("modelId") }, m.optBoolean("free")) },
    )

    fun todo(o: JSONObject) = Todo(
        o.long("id"), o.str("title"), o.str("notes"), o.str("status"), o.str("priority"),
        o.str("list"), o.str("dueDate"), o.str("dueTime"), o.str("source"), o.str("completedAt"),
    )

    fun reminder(o: JSONObject) = Reminder(
        id = o.long("id"),
        todoId = if (o.isNull("todoId") || !o.has("todoId")) null else o.getLong("todoId"),
        title = o.str("title"),
        message = o.str("message"),
        scheduleText = o.str("scheduleText"),
        scheduleKind = o.optJSONObject("schedule")?.str("kind") ?: "",
        nextFireAt = o.str("nextFireAt"),
        active = o.optBoolean("active"),
        updatedAt = o.str("updatedAt"),
    )

    fun note(o: JSONObject) = Note(o.long("id"), o.str("title"), o.str("content"), o.str("list"), o.optBoolean("pinned"), o.str("updatedAt"))

    fun inboxItem(o: JSONObject) = InboxItem(
        id = o.long("id"), kind = o.str("kind"), title = o.str("title"), body = o.str("body"), tag = o.str("tag"),
        todoId = o.long("todoId"), reminderId = o.long("reminderId"),
        text = o.str("text"), textTruncated = o.optBoolean("textTruncated"),
    )

    fun inbox(o: JSONObject) = Inbox(o.long("last"), o.optJSONArray("items").mapObjects(::inboxItem))

    fun batch(o: JSONObject) = Batch(
        o.long("id"), o.str("status"),
        o.optJSONArray("items").mapObjects { BatchItem(it.str("op"), it.str("summary"), it.str("kind"), it.long("id")) },
        o.optBoolean("undoable"),
    )

    fun chatMessage(o: JSONObject) = ChatMessage(o.long("id"), o.str("role"), o.str("content"), o.long("batchId"))

    /** Balasan POST /api/chat (dan event done di /api/chat/stream): pesan pengguna + jawaban, kartu aksi. */
    fun chatReply(o: JSONObject): Pair<List<ChatMessage>, Batch?> {
        val msgs = listOfNotNull(o.optJSONObject("user")?.let(::chatMessage), o.optJSONObject("assistant")?.let(::chatMessage))
        return msgs to o.optJSONObject("batch")?.let(::batch)
    }

    fun chatPage(o: JSONObject): ChatPage {
        val bs = mutableMapOf<Long, Batch>()
        o.optJSONObject("batches")?.let { m -> m.keys().forEach { k -> m.optJSONObject(k)?.let { bs[k.toLong()] = batch(it) } } }
        return ChatPage(o.optJSONArray("messages").mapObjects(::chatMessage), bs)
    }

    fun fcm(o: JSONObject): FcmConfig? {
        val f = o.optJSONObject("fcm") ?: return null
        val c = FcmConfig(f.str("projectId"), f.str("appId"), f.str("apiKey"), f.str("senderId"))
        return if (c.projectId.isBlank() || c.appId.isBlank() || c.apiKey.isBlank() || c.senderId.isBlank()) null else c
    }
}

/** Perbandingan versi "v0.22.0" / "0.22.0". */
object Versions {
    private fun parts(v: String) = v.trim().removePrefix("v").split(".").map { it.takeWhile(Char::isDigit).toIntOrNull() ?: 0 }

    fun newer(candidate: String, current: String): Boolean {
        val a = parts(candidate)
        val b = parts(current)
        for (i in 0 until maxOf(a.size, b.size)) {
            val x = a.getOrElse(i) { 0 }
            val y = b.getOrElse(i) { 0 }
            if (x != y) return x > y
        }
        return false
    }
}
