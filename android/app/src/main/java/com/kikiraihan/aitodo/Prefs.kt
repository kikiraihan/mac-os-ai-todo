package com.kikiraihan.aitodo

import android.content.Context
import android.content.SharedPreferences
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import org.json.JSONArray
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/**
 * Pengaturan lokal. Token perangkat disimpan terenkripsi AES-GCM dengan kunci di Android Keystore
 * (kunci tidak bisa dikeluarkan dari perangkat; data aplikasi tidak ikut backup — allowBackup=false).
 */
class Prefs(context: Context) {
    private val sp: SharedPreferences = context.getSharedPreferences("aitodo", Context.MODE_PRIVATE)

    var server: String
        get() = sp.getString("server", "") ?: ""
        set(v) = sp.edit().putString("server", v).apply()

    var token: String?
        get() = sp.getString("token", null)?.let { Secure.decrypt(it) }
        set(v) = sp.edit().apply { if (v == null) remove("token") else putString("token", Secure.encrypt(v)) }.apply()

    var username: String
        get() = sp.getString("username", "") ?: ""
        set(v) = sp.edit().putString("username", v).apply()

    /** Nomor notifikasi terakhir yang sudah ditampilkan (-1 = belum tahu; ambil nomor terakhir server dulu). */
    var lastNotification: Long
        get() = sp.getLong("last_nid", -1)
        set(v) = sp.edit().putLong("last_nid", v).apply()

    /** Pengenal Firebase dari server (JSON); kosong = server tanpa FCM → long-poll. */
    var fcmConfig: String
        get() = sp.getString("fcm_config", "") ?: ""
        set(v) = sp.edit().putString("fcm_config", v).apply()

    var fcmTokenSent: String
        get() = sp.getString("fcm_token_sent", "") ?: ""
        set(v) = sp.edit().putString("fcm_token_sent", v).apply()

    /** Mode tanpa FCM: layanan latar depan long-poll menyala. */
    var backgroundSync: Boolean
        get() = sp.getBoolean("bg_sync", true)
        set(v) = sp.edit().putBoolean("bg_sync", v).apply()

    var todoFilter: String
        get() = sp.getString("todo_filter", "today") ?: "today"
        set(v) = sp.edit().putString("todo_filter", v).apply()

    /** Pengelompokan daftar: "none" (bawaan) | "day" | "category". */
    var todoGroup: String
        get() = sp.getString("todo_group", "none") ?: "none"
        set(v) = sp.edit().putString("todo_group", v).apply()

    var reminderGroup: String
        get() = sp.getString("reminder_group", "none") ?: "none"
        set(v) = sp.edit().putString("reminder_group", v).apply()

    var noteGroup: String
        get() = sp.getString("note_group", "none") ?: "none"
        set(v) = sp.edit().putString("note_group", v).apply()

    /** Tombol ↻ di header tab Todo tampil. Bawaan: nyala. */
    var showRefresh: Boolean
        get() = sp.getBoolean("show_refresh", true)
        set(v) = sp.edit().putBoolean("show_refresh", v).apply()

    /** ↻ sekalian minta aplikasi Mac sinkron Meegle (kalau integrasinya aktif). Bawaan: nyala. */
    var refreshMeegle: Boolean
        get() = sp.getBoolean("refresh_meegle", true)
        set(v) = sp.edit().putBoolean("refresh_meegle", v).apply()

    /** Geser kiri/kanan di badan halaman = pindah tab (pager). Bawaan: nyala. */
    var swipeTabs: Boolean
        get() = sp.getBoolean("swipe_tabs", true)
        set(v) = sp.edit().putBoolean("swipe_tabs", v).apply()

    /** Jarak geser supaya tab pindah: "short" / "normal" / "long" (`SwipeReach`). Bawaan: normal. */
    var swipeReach: String
        get() = sp.getString("swipe_reach", "normal") ?: "normal"
        set(v) = sp.edit().putString("swipe_reach", v).apply()

    /** Geser baris untuk aksi (selesai/tunda/sematkan, hapus) per tab "todo" / "reminder" / "note". Bawaan: nyala. */
    fun swipeRows(tab: String): Boolean = sp.getBoolean("swipe_rows_$tab", true)
    fun setSwipeRows(tab: String, on: Boolean) = sp.edit().putBoolean("swipe_rows_$tab", on).apply()

    /** Kelompok bisa dilipat (ketuk judul kelompok = buka/tutup). Bawaan: mati. */
    var collapsibleGroups: Boolean
        get() = sp.getBoolean("collapsible_groups", false)
        set(v) = sp.edit().putBoolean("collapsible_groups", v).apply()

    /** Kelompok yang sedang dilipat, kunci "tab:judul" (mis. "todo:Kantor"). */
    var collapsedGroups: Set<String>
        get() = sp.getStringSet("collapsed_groups", emptySet())?.toSet() ?: emptySet()
        set(v) = sp.edit().putStringSet("collapsed_groups", v).apply()

    /**
     * Urutan kelompok kategori satu tab ("todo" / "reminder" / "note"): nama kategori, "" = Tanpa kategori.
     * Kategori yang belum diurutkan tetap di posisi abjadnya. Hanya di HP ini (tidak disinkronkan), sama dengan Mac.
     */
    fun groupOrder(tab: String): List<String> = runCatching {
        val a = JSONArray(sp.getString("group_order_$tab", "[]"))
        List(a.length()) { a.getString(it) }
    }.getOrDefault(emptyList())

    fun setGroupOrder(tab: String, order: List<String>) =
        sp.edit().putString("group_order_$tab", JSONArray(order).toString()).apply()

    /**
     * Urutan manual baris satu tab ("todo" / "reminder"): id, depan = lebih atas di kelompoknya. Item tanpa urutan
     * (mis. todo baru) tetap di posisi bawaannya menurut waktu. Hanya di HP ini (tidak disinkronkan), sama dengan Mac.
     */
    fun itemOrder(tab: String): List<Long> = runCatching {
        val a = JSONArray(sp.getString("item_order_$tab", "[]"))
        List(a.length()) { a.getLong(it) }
    }.getOrDefault(emptyList())

    fun setItemOrder(tab: String, order: List<Long>) =
        sp.edit().putString("item_order_$tab", JSONArray(order).toString()).apply()

    /** Gaya menu tab: "drawer" (bawaan, hamburger seperti aplikasi Claude) | "top" | "bottom". */
    var navStyle: String
        get() = sp.getString("nav_style", "drawer") ?: "drawer"
        set(v) = sp.edit().putString("nav_style", v).apply()

    /**
     * Nama tab di bawah ikon untuk gaya menu Datar & Penuh, diingat per gaya (kunci = `NavStyle.key`).
     * Bawaan: Datar pakai nama (seperti web), Penuh ikon saja.
     */
    fun navLabels(style: String): Boolean = sp.getBoolean("nav_labels_$style", style == "flat")
    fun setNavLabels(style: String, on: Boolean) = sp.edit().putBoolean("nav_labels_$style", on).apply()

    var lastTab: Int
        get() = sp.getInt("last_tab", 1) // bawaan: tab Todo
        set(v) = sp.edit().putInt("last_tab", v).apply()

    val loggedIn get() = server.isNotBlank() && token != null

    fun api() = Api(server, token)

    fun clearSession() {
        sp.edit().remove("token").remove("last_nid").remove("fcm_token_sent").remove("fcm_config").apply()
    }
}

private object Secure {
    private const val ALIAS = "aitodo-token"

    private fun key(): SecretKey {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (ks.getKey(ALIAS, null) as? SecretKey)?.let { return it }
        val gen = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
        gen.init(
            KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .build(),
        )
        return gen.generateKey()
    }

    fun encrypt(plain: String): String {
        val c = Cipher.getInstance("AES/GCM/NoPadding")
        c.init(Cipher.ENCRYPT_MODE, key())
        val out = c.iv + c.doFinal(plain.toByteArray())
        return Base64.encodeToString(out, Base64.NO_WRAP)
    }

    fun decrypt(stored: String): String? = try {
        val raw = Base64.decode(stored, Base64.NO_WRAP)
        val c = Cipher.getInstance("AES/GCM/NoPadding")
        c.init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(128, raw, 0, 12))
        String(c.doFinal(raw, 12, raw.size - 12))
    } catch (_: Exception) {
        null // kunci hilang (mis. data dipulihkan ke HP lain): harus masuk lagi
    }
}
