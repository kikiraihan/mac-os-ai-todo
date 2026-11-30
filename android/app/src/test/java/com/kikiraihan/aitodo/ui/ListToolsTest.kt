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
}
