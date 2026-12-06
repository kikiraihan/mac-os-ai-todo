package com.kikiraihan.aitodo.ui

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.LocalDate
import java.time.ZoneId

/** Cari (sama dengan TextSearch di Mac) & pengelompokan daftar. */
class ListToolsTest {
    @Test fun searchAllWordsCaseAndAccentInsensitive() {
        val fields = listOf("Bayar listrik", "token PLN", "Rumah")
        assertTrue(TextSearch.matches(fields, ""))
        assertTrue(TextSearch.matches(fields, "  LISTRIK  pln "))
        assertTrue(TextSearch.matches(listOf("Café Kopi"), "cafe"))
        assertFalse(TextSearch.matches(fields, "listrik air"))
    }

    private data class Item(val id: Int, val day: String, val cat: String)

    @Test fun groupNoneDayCategory() {
        val zone = ZoneId.of("Asia/Jakarta")
        val today = LocalDate.now(zone)
        val items = listOf(
            Item(1, today.plusDays(1).toString(), "Kantor"),
            Item(2, "", ""),
            Item(3, today.toString(), "rumah"),
            Item(4, today.toString(), "Kantor"),
        )
        val none = sections(items, Grouping.None, zone, { it.day }, { it.cat }, noDay = "Tanpa tenggat")
        assertEquals(listOf(""), none.map { it.title })
        assertEquals(listOf(1, 2, 3, 4), none.single().items.map { it.id })

        val byDay = sections(items, Grouping.Day, zone, { it.day }, { it.cat }, noDay = "Tanpa tenggat")
        assertEquals(listOf("Hari ini", "Besok", "Tanpa tenggat"), byDay.map { it.title })
        assertEquals(listOf(3, 4), byDay[0].items.map { it.id }) // urutan di dalam kelompok tetap

        val newest = sections(items, Grouping.Day, zone, { it.day }, { it.cat }, noDay = "-", newestFirst = true)
        assertEquals(listOf("Besok", "Hari ini", "-"), newest.map { it.title })

        val byCat = sections(items, Grouping.Category, zone, { it.day }, { it.cat }, noDay = "-")
        assertEquals(listOf("Kantor", "rumah", "Tanpa kategori"), byCat.map { it.title })
        assertEquals(listOf(1, 4), byCat[0].items.map { it.id })
    }

    @Test fun groupingFromPrefs() {
        assertEquals(Grouping.None, Grouping.of("xyz"))
        assertEquals(Grouping.Category, Grouping.of("category"))
    }
    @Test fun groupOrderManual() {
        val keys = listOf("Kerja", "Lok", "Pribadi", "")
        assertEquals(keys, GroupOrder.apply(keys, emptyList()))
        // kategori yang belum diurutkan ("Lok") tetap di posisi abjadnya
        assertEquals(listOf("Pribadi", "Lok", "", "Kerja"), GroupOrder.apply(keys, listOf("Pribadi", "", "Kerja")))
        assertEquals(listOf("Pribadi", "Kerja", "Lok", ""), GroupOrder.move(keys, "Pribadi", GroupMove.Top))
        assertEquals(listOf("Lok", "Kerja", "Pribadi", ""), GroupOrder.move(keys, "Kerja", GroupMove.Down))
        assertEquals(listOf("Kerja", "Pribadi", "Lok", ""), GroupOrder.move(keys, "Pribadi", GroupMove.Up))
        assertEquals(listOf("Lok", "Pribadi", "", "Kerja"), GroupOrder.move(keys, "Kerja", GroupMove.Bottom))
        // simpan: kategori lama yang sudah tidak dipakai dibuang
        assertEquals(listOf("Pribadi", "Lok", "Kerja"), GroupOrder.place(listOf("Lok", "Kerja"), listOf("Kerja", "Pribadi", "Lama"), setOf("Kerja", "Lok", "Pribadi")))
        assertEquals(listOf("Lama"), GroupOrder.reset(listOf("Kerja", "Pribadi"), listOf("Kerja", "Lama", "Pribadi")))

        val zone = ZoneId.of("Asia/Jakarta")
        val items = listOf(Item(1, "", "Kantor"), Item(2, "", ""), Item(3, "", "rumah"))
        val byCat = sections(items, Grouping.Category, zone, { it.day }, { it.cat }, noDay = "-", order = listOf("", "rumah"))
        assertEquals(listOf("Kantor", "Tanpa kategori", "rumah"), byCat.map { it.title })
        assertEquals(listOf("Kantor", "", "rumah"), byCat.map { it.key })
    }
    @Test fun itemOrderAndDrag() {
        // urutan manual baris: id tanpa urutan (todo baru) tetap di posisi bawaannya
        val items = listOf(Item(1, "", ""), Item(5, "", ""), Item(2, "", ""), Item(3, "", ""))
        assertEquals(listOf(3, 5, 1, 2), GroupOrder.apply(items, listOf(3L, 1L, 2L)) { it.id.toLong() }.map { it.id })

        val d = DragOrder()
        val section = Section("", items, key = "")
        d.start("", listOf(1L, 5L, 2L, 3L), 1L)
        // tinggi belum terukur → tidak bertukar
        assertFalse(d.drag(100f))
        assertEquals(null, d.end()?.takeIf { it.first != it.second })
        assertEquals(section, d.arrange(section) { it.id.toLong() }) // tidak menyeret → apa adanya
    }

}
