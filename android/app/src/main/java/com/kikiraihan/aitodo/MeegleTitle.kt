package com.kikiraihan.aitodo

import org.json.JSONArray
import org.json.JSONObject

/**
 * Format judul todo Meegle (pref "meegleTitle", sama dengan web & Mac): bagian yang tampil di depan nama item &
 * urutannya. Judul disusun server (core.RenderTitle); di sini hanya label, bawaan & pratinjau.
 */
data class MeegleTitle(val parts: List<Part>, val owner: String = "full", val hideSelf: Boolean = false) {
    data class Part(val part: String, val show: Boolean)

    /** Bagian tidak dikenal / ganda dibuang, yang belum ada ditambahkan di akhir (tersembunyi); kosong = bawaan. */
    fun normalized(): MeegleTitle {
        val seen = mutableSetOf<String>()
        val out = parts.filter { p -> LABELS.any { it.first == p.part } && seen.add(p.part) }.toMutableList()
        val o = if (OWNER_FORMATS.any { it.first == owner }) owner else "full"
        if (out.isEmpty()) return STANDARD.copy(owner = o, hideSelf = hideSelf)
        LABELS.filter { it.first !in seen }.forEach { out += Part(it.first, false) }
        return MeegleTitle(out, o, hideSelf)
    }

    /** Pindahkan bagian dari posisi [from] ke posisi [to] (indeks akhir). */
    fun moved(from: Int, to: Int): MeegleTitle {
        if (from !in parts.indices || to !in parts.indices || from == to) return this
        val l = parts.toMutableList()
        l.add(to, l.removeAt(from))
        return copy(parts = l)
    }

    /** Pratinjau dengan contoh tetap (sama dengan web & Mac). */
    fun preview(): String {
        val tags = parts.filter { it.show }.mapNotNull { p ->
            var v = SAMPLE[p.part] ?: return@mapNotNull null
            if (p.part == "priority") v = v.lowercase()
            if (p.part == "owner") v = ownerName(v, owner)
            "[$v]"
        }
        return (if (tags.isEmpty()) "" else tags.joinToString("") + " ") + "Payment link feature"
    }

    fun toJson(): JSONObject = JSONObject()
        .put("parts", JSONArray(parts.map { JSONObject().put("part", it.part).put("show", it.show) }))
        .put("owner", owner).put("hideSelf", hideSelf)

    companion object {
        val LABELS = listOf(
            "priority" to "Prioritas", "state" to "State / node", "owner" to "Node owner",
            "id" to "ID tiket", "type" to "Jenis", "project" to "Proyek",
        )
        val STANDARD = MeegleTitle(LABELS.mapIndexed { i, l -> Part(l.first, i < 3) })
        private val SAMPLE = mapOf(
            "priority" to "P0", "state" to "Backend Development", "owner" to "Budi Santoso", "id" to "#23487115",
            "type" to "Features", "project" to "Singapay APP",
        )

        fun label(id: String) = LABELS.firstOrNull { it.first == id }?.second ?: id

        /** Format nama owner di judul (sama dengan core.OwnerName di server). */
        val OWNER_FORMATS = listOf("full" to "Lengkap", "first" to "Depan", "last" to "Belakang", "initials" to "Inisial")

        /** Nama owner sesuai format, mis. "Mohammad Zulkifli Katili" → "MZK" (inisial). */
        fun ownerName(n: String, format: String): String {
            val w = n.trim().split(Regex("\\s+")).filter { it.isNotEmpty() }
            if (w.isEmpty()) return ""
            return when (format) {
                "first" -> w.first()
                "last" -> w.last()
                "initials" -> w.mapNotNull { x -> x.firstOrNull { it.isLetterOrDigit() }?.uppercase() }.joinToString("")
                    .ifEmpty { w.joinToString(" ") }
                else -> w.joinToString(" ")
            }
        }

        fun parse(o: JSONObject?): MeegleTitle? {
            o ?: return null
            val a = o.optJSONArray("parts") ?: JSONArray()
            val parts = (0 until a.length()).mapNotNull { a.optJSONObject(it) }.map { Part(it.optString("part"), it.optBoolean("show")) }
            return MeegleTitle(parts, o.optString("owner", "full"), o.optBoolean("hideSelf")).normalized()
        }
    }
}

/**
 * Format blok info di detail todo Meegle (pref "meegleInfo", sama dengan web & Mac): baris yang ditulis di antara
 * "----- sync from meegle -----" dan "----- end sync -----" & urutannya. Disusun server (core.RenderInfo).
 */
data class MeegleInfoFormat(val parts: List<MeegleTitle.Part>) {
    fun normalized(): MeegleInfoFormat {
        val seen = mutableSetOf<String>()
        val out = parts.filter { p -> LABELS.any { it.first == p.part } && seen.add(p.part) }.toMutableList()
        if (out.isEmpty()) return STANDARD
        LABELS.filter { it.first !in seen }.forEach { out += MeegleTitle.Part(it.first, false) }
        return MeegleInfoFormat(out)
    }

    fun moved(from: Int, to: Int): MeegleInfoFormat {
        if (from !in parts.indices || to !in parts.indices || from == to) return this
        val l = parts.toMutableList()
        l.add(to, l.removeAt(from))
        return copy(parts = l)
    }

    /** Pratinjau dengan contoh tetap (sama dengan web & Mac). */
    fun preview(): String = parts.filter { it.show }.mapNotNull { SAMPLE[it.part] }.joinToString("\n")

    fun toJson(): JSONObject = JSONObject()
        .put("parts", JSONArray(parts.map { JSONObject().put("part", it.part).put("show", it.show) }))

    companion object {
        val LABELS = listOf(
            "link" to "Tautan tiket", "priority" to "Prioritas", "state" to "State / node", "owner" to "Node owner",
            "due" to "Tanggal tenggat (kalau ada)", "created" to "Tanggal dibuat", "ongoing" to "Lama berjalan (on going)",
        )
        val STANDARD = MeegleInfoFormat(LABELS.map { MeegleTitle.Part(it.first, true) })
        private val SAMPLE = mapOf(
            "link" to "https://project.larksuite.com/app/story/detail/23487115", "priority" to "priority: p0",
            "state" to "state: Backend Development", "owner" to "node owner: Budi Santoso", "due" to "due: 2026-06-01",
            "created" to "created: 2026-05-13", "ongoing" to "on going: 1 bulan 2 hari",
        )

        fun label(id: String) = LABELS.firstOrNull { it.first == id }?.second ?: id

        /** null (server lama tanpa format info) = bawaan. */
        fun parse(o: JSONObject?): MeegleInfoFormat {
            o ?: return STANDARD
            val a = o.optJSONArray("parts") ?: JSONArray()
            return MeegleInfoFormat((0 until a.length()).mapNotNull { a.optJSONObject(it) }
                .map { MeegleTitle.Part(it.optString("part"), it.optBoolean("show")) }).normalized()
        }
    }
}

/**
 * Integrasi Meegle akun ini (null = server lama tanpa format judul). Sinkron sendiri berjalan dari aplikasi Mac.
 * info = format blok info di detail; infoSupported = server sudah punya pref "meegleInfo" (& minta sinkron).
 */
data class MeegleInfo(
    val enabled: Boolean, val title: MeegleTitle, val lastSync: String = "", val lastSummary: String = "",
    val info: MeegleInfoFormat = MeegleInfoFormat.STANDARD, val infoSupported: Boolean = false,
)
