package com.kikiraihan.aitodo

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject
import java.io.File
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URI
import java.net.URL
import java.net.URLEncoder

/** Kesalahan dari server (pesan sudah berbahasa Indonesia) atau jaringan (status 0). */
class ApiException(val status: Int, message: String) : Exception(message) {
    val unauthorized get() = status == 401
}

object ServerUrl {
    /** "todo.contoh.id" → "https://todo.contoh.id"; buang "/" & "/api" di ujung. null = tidak valid. */
    fun normalize(raw: String): String? {
        var s = raw.trim().trimEnd('/')
        if (s.isEmpty()) return null
        if (!s.contains("://")) s = "https://$s"
        s = s.removeSuffix("/api").trimEnd('/')
        return try {
            val u = URI(s)
            val scheme = u.scheme?.lowercase()
            val host = u.host ?: return null
            val local = host == "localhost" || host == "10.0.2.2" || host == "127.0.0.1"
            if (scheme != "https" && !(scheme == "http" && local)) null else s
        } catch (_: Exception) {
            null
        }
    }
}

/**
 * Klien HTTP ke server AI Todo. Semua request membawa X-AITodo: 1 (wajib server) dan token perangkat
 * (Authorization: Bearer). Fungsi suspend — dijalankan di Dispatchers.IO.
 */
class Api(val base: String, private val token: String?) {

    private fun conn(method: String, path: String, timeoutMs: Int): HttpURLConnection {
        val c = URL("$base/api$path").openConnection() as HttpURLConnection
        c.requestMethod = method
        c.connectTimeout = 15_000
        c.readTimeout = timeoutMs
        c.instanceFollowRedirects = false
        c.setRequestProperty("X-AITodo", "1")
        c.setRequestProperty("Accept", "application/json")
        token?.let { c.setRequestProperty("Authorization", "Bearer $it") }
        return c
    }

    suspend fun request(method: String, path: String, body: JSONObject? = null, timeoutMs: Int = 30_000): JSONObject =
        withContext(Dispatchers.IO) {
            val c = conn(method, path, timeoutMs)
            try {
                if (body != null) {
                    c.doOutput = true
                    c.setRequestProperty("Content-Type", "application/json")
                    c.outputStream.use { it.write(body.toString().toByteArray()) }
                }
                val code = c.responseCode
                val text = (if (code < 400) c.inputStream else c.errorStream)?.bufferedReader()?.use { it.readText() } ?: ""
                val json = try {
                    if (text.isBlank()) JSONObject() else JSONObject(text)
                } catch (_: Exception) {
                    JSONObject()
                }
                if (code !in 200..299) throw ApiException(code, json.str("error").ifBlank { "HTTP $code" })
                json
            } catch (e: IOException) {
                throw ApiException(0, "Tidak bisa terhubung ke server. Periksa koneksi internet.")
            } finally {
                c.disconnect()
            }
        }

    suspend fun get(path: String, timeoutMs: Int = 30_000) = request("GET", path, timeoutMs = timeoutMs)
    suspend fun post(path: String, body: JSONObject = JSONObject()) = request("POST", path, body)
    suspend fun put(path: String, body: JSONObject) = request("PUT", path, body)
    suspend fun delete(path: String) = request("DELETE", path)

    // --- akun ---------------------------------------------------------------------

    data class Login(val token: String, val user: User)

    suspend fun loginDevice(username: String, password: String, device: String): Login {
        val o = post("/login/device", JSONObject().put("username", username).put("password", password).put("device", device))
        return Login(o.str("token"), Parse.user(o.getJSONObject("user")))
    }

    suspend fun me() = Parse.me(get("/me"))
    suspend fun logout() = post("/logout")
    suspend fun androidConfig() = Parse.fcm(get("/app/android/config"))
    suspend fun registerFcm(token: String) = post("/push/fcm", JSONObject().put("token", token))
    suspend fun changes(since: Long, wait: Boolean) =
        get("/changes?since=$since" + if (wait) "&wait=1" else "", timeoutMs = 45_000).long("rev")

    // --- kotak masuk -----------------------------------------------------------------

    suspend fun inbox(after: Long?) = Parse.inbox(get(if (after == null) "/notifications" else "/notifications?after=$after"))

    // --- todo -----------------------------------------------------------------------

    suspend fun todos(status: String = "all") = get("/todos?status=$status").optJSONArray("todos").mapObjects(Parse::todo)
    suspend fun createTodo(fields: JSONObject) = Parse.todo(post("/todos", fields).getJSONObject("todo"))
    suspend fun updateTodo(id: Long, fields: JSONObject) = Parse.todo(put("/todos/$id", fields).getJSONObject("todo"))
    suspend fun completeTodo(id: Long) = post("/todos/$id/complete")
    suspend fun reopenTodo(id: Long) = post("/todos/$id/reopen")
    suspend fun deleteTodo(id: Long) = delete("/todos/$id")

    // --- pengingat -------------------------------------------------------------------

    suspend fun reminders() = get("/reminders").optJSONArray("reminders").mapObjects(Parse::reminder)
    suspend fun createReminder(body: JSONObject) = post("/reminders", body)
    suspend fun updateReminder(id: Long, body: JSONObject) = put("/reminders/$id", body)
    suspend fun deleteReminder(id: Long) = delete("/reminders/$id")
    suspend fun snooze(id: Long, minutes: Int = 10) = post("/reminders/$id/snooze", JSONObject().put("minutes", minutes))

    // --- catatan ---------------------------------------------------------------------

    suspend fun notes() = get("/notes").optJSONArray("notes").mapObjects(Parse::note)
    suspend fun createNote(body: JSONObject) = Parse.note(post("/notes", body).getJSONObject("note"))
    suspend fun updateNote(id: Long, body: JSONObject) = Parse.note(put("/notes/$id", body).getJSONObject("note"))
    suspend fun deleteNote(id: Long) = delete("/notes/$id")

    // --- chat ------------------------------------------------------------------------

    suspend fun chat() = Parse.chatPage(get("/chat"))
    suspend fun sendChat(message: String): Pair<List<ChatMessage>, Batch?> =
        Parse.chatReply(request("POST", "/chat", JSONObject().put("message", message), timeoutMs = 95_000))

    /**
     * Pesan ke asisten dengan jawaban mengalir (POST /api/chat/stream, Server-Sent Events — pola tiara-monolith):
     * pesan pengguna tersimpan → potongan teks jawaban kata per kata (Delta) / Reset → Done (hasil akhir, sama
     * dengan [sendChat]). Server lama tanpa endpoint stream → otomatis lewat [sendChat]. Gagal = [ApiException].
     */
    fun chatStream(message: String): Flow<ChatStreamEvent> = flow {
        val c = conn("POST", "/chat/stream", 100_000) // batas jeda antar-potongan; server kirim ping tiap 10 detik
        c.setRequestProperty("Accept", "text/event-stream")
        var fallback = false
        try {
            c.doOutput = true
            c.setRequestProperty("Content-Type", "application/json")
            c.outputStream.use { it.write(JSONObject().put("message", message).toString().toByteArray()) }
            val code = c.responseCode
            if (code == 404 || code == 405) {
                fallback = true
            } else if (code !in 200..299 || c.contentType?.contains("text/event-stream") != true) {
                val text = (if (code < 400) c.inputStream else c.errorStream)?.bufferedReader()?.use { it.readText() } ?: ""
                val err = try { JSONObject(text).str("error") } catch (_: Exception) { "" }
                throw ApiException(code, err.ifBlank { "HTTP $code" })
            } else {
                val parser = SseParser()
                var done = false
                val reader = c.inputStream.bufferedReader()
                while (!done) {
                    val line = reader.readLine() ?: break
                    val (event, data) = parser.line(line) ?: continue
                    when (event) {
                        "user" -> emit(ChatStreamEvent.User(Parse.chatMessage(JSONObject(data))))
                        "delta" -> JSONObject(data).str("text").takeIf { it.isNotEmpty() }?.let { emit(ChatStreamEvent.Delta(it)) }
                        "reset" -> emit(ChatStreamEvent.Reset)
                        "done" -> {
                            val (msgs, batch) = Parse.chatReply(JSONObject(data))
                            emit(ChatStreamEvent.Done(msgs, batch))
                            done = true
                        }
                        "error" -> throw ApiException(500, JSONObject(data).str("error").ifBlank { "Terjadi kesalahan di server." })
                    }
                }
                if (!done) throw ApiException(0, "Koneksi terputus sebelum jawaban selesai.")
            }
        } catch (e: IOException) {
            throw ApiException(0, "Tidak bisa terhubung ke server. Periksa koneksi internet.")
        } finally {
            c.disconnect()
        }
        if (fallback) {
            val (msgs, batch) = sendChat(message)
            emit(ChatStreamEvent.Done(msgs, batch))
        }
    }.flowOn(Dispatchers.IO)
    /** Hapus seluruh riwayat chat (kartu aksi yang menunggu ikut batal; yang sudah jalan tidak bisa di-undo lagi). */
    suspend fun clearChat() = delete("/chat")
    /** Model AI bawaan pilihan pengguna (0 = ikuti bawaan server); sama dengan Mac & web. */
    suspend fun setDefaultModel(id: Long) = put("/me/prefs", JSONObject().put("defaultModelId", id))
    /** Simpan pengaturan WhatsApp (nomor dirapikan server: 0812… → 62812…); kembalikan versi tersimpan. */
    suspend fun saveWhatsApp(w: WhatsAppPrefs) = Parse.whatsAppPrefs(
        put("/me/prefs", JSONObject().put("waNumbers", JSONArray(w.numbers.filter { it.isNotBlank() })).put("waMorningTime", w.morning)
            .put("waEveningTime", w.evening).put("waReminders", w.reminders)
            .put("waGroupContent", w.groupContent)).getJSONObject("prefs"),
        w.groupsEnabled,
    )
    /** Tambah grup tujuan lewat tautan undangan (nomor pengirim AI Todo bergabung ke grup); kembalikan nama grup. */
    suspend fun joinWhatsAppGroup(link: String) = post("/whatsapp/groups", JSONObject().put("link", link)).getJSONObject("group").str("name")
    /** Hapus grup dari tujuan (nomor pengirim tetap di grup sampai dikeluarkan admin grup). */
    suspend fun removeWhatsAppGroup(keep: List<WaGroup>) = put("/me/prefs", JSONObject().put("waGroups", JSONArray(keep.map { it.id })))
    /** Integrasi Meegle: aktif/mati & format judul todo (server langsung menyusun ulang judul todo Meegle). */
    suspend fun setMeegle(on: Boolean) = put("/me/prefs", JSONObject().put("meegle", on))
    suspend fun saveMeegleTitle(f: MeegleTitle) = put("/me/prefs", JSONObject().put("meegleTitle", f.toJson()))
    /** Format blok info di detail todo Meegle (server langsung menyusun ulang detail todo Meegle). */
    suspend fun saveMeegleInfo(f: MeegleInfoFormat) = put("/me/prefs", JSONObject().put("meegleInfo", f.toJson()))
    /** Minta aplikasi Mac (yang menyala) menjalankan sinkron Meegle sekarang — HP tidak bisa menjalankan meegle-cli. */
    suspend fun requestMeegleSync() = post("/integrations/meegle/request-sync")
    /** Kirim pesan tes ke semua nomor & grup WhatsApp yang tersimpan; kembalikan jumlah tujuan yang terkirim. */
    suspend fun testWhatsApp() = post("/whatsapp/test").optInt("sent")
    suspend fun batchAction(id: Long, action: String) = Parse.batch(post("/chat/batches/$id/$action").getJSONObject("batch"))

    // --- pembaruan aplikasi ------------------------------------------------------------

    suspend fun latestRelease(): AppRelease {
        val o = get("/app/android/latest", timeoutMs = 20_000)
        return AppRelease(o.str("version"), o.optBoolean("apk"))
    }

    /** Unduh AITodo.apk lewat server (repo GitHub boleh private). */
    suspend fun downloadApk(dest: File) = withContext(Dispatchers.IO) {
        val c = conn("GET", "/app/android/download/AITodo.apk", 600_000)
        try {
            if (c.responseCode != 200) throw ApiException(c.responseCode, "Unduhan gagal (HTTP ${c.responseCode})")
            dest.parentFile?.mkdirs()
            c.inputStream.use { input -> dest.outputStream().use { input.copyTo(it) } }
        } catch (e: IOException) {
            throw ApiException(0, "Unduhan terputus. Coba lagi.")
        } finally {
            c.disconnect()
        }
    }

    companion object {
        fun q(s: String): String = URLEncoder.encode(s, "UTF-8")
    }
}

internal fun jsonOf(vararg pairs: Pair<String, Any?>): JSONObject {
    val o = JSONObject()
    for ((k, v) in pairs) o.put(k, v ?: JSONObject.NULL)
    return o
}

internal fun JSONArray.ints(vararg v: Int) = apply { v.forEach { put(it) } }
