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
        val o = if (owner == "first") "first" else "full"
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
            if (p.part == "owner" && owner == "first") v = v.split(" ").first()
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

        fun parse(o: JSONObject?): MeegleTitle? {
            o ?: return null
            val a = o.optJSONArray("parts") ?: JSONArray()
            val parts = (0 until a.length()).mapNotNull { a.optJSONObject(it) }.map { Part(it.optString("part"), it.optBoolean("show")) }
            return MeegleTitle(parts, o.optString("owner", "full"), o.optBoolean("hideSelf")).normalized()
        }
    }
}

/** Integrasi Meegle akun ini (null = server lama tanpa format judul). Sinkron sendiri berjalan dari aplikasi Mac. */
data class MeegleInfo(val enabled: Boolean, val title: MeegleTitle, val lastSync: String = "", val lastSummary: String = "")
