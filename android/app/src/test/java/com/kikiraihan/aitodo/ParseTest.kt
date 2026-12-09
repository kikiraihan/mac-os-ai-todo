package com.kikiraihan.aitodo

import com.kikiraihan.aitodo.ui.isClearCommand
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ParseTest {
    @Test fun whatsAppFromMe() {
        val base = """"user":{"id":1,"username":"budi","displayName":"Budi"},"timezone":"Asia/Jakarta","sessionId":5,"version":"0.26.0""""
        assertNull(Parse.me(JSONObject("""{$base,"prefs":{"waNumbers":["6281"]},"whatsapp":{"enabled":false}}""")).whatsapp)
        assertNull(Parse.me(JSONObject("""{$base,"prefs":{}}""")).whatsapp) // server lama
        val w = Parse.me(JSONObject("""{$base,"prefs":{"waNumbers":["6281234567890",""],"waMorningTime":"08:30","waEveningTime":"",
            "waReminders":false},"whatsapp":{"enabled":true}}""")).whatsapp!!
        assertEquals(WhatsAppPrefs(listOf("6281234567890"), "08:30", "", false), w)
        assertEquals(WhatsAppPrefs(emptyList(), "09:00", "21:00", true), Parse.whatsAppPrefs(JSONObject("{}")))
        // Grup tujuan: hanya dari daftar yang dibuka admin; isi di grup bawaannya disembunyikan.
        val g = Parse.me(JSONObject("""{$base,"prefs":{"waGroups":["120363000000000001@g.us"],"waGroupContent":true},
            "whatsapp":{"enabled":true,"groups":[{"id":"120363000000000001@g.us","name":"Tim Kantor"}]}}""")).whatsapp!!
        assertEquals(listOf("120363000000000001@g.us"), g.groups)
        assertTrue(g.groupContent)
        assertEquals(listOf(WaGroup("120363000000000001@g.us", "Tim Kantor")), g.available)
        assertFalse(Parse.whatsAppPrefs(JSONObject("{}")).groupContent)
    }

    @Test fun meegleTitleFromMe() {
        val base = """"user":{"id":1,"username":"budi","displayName":"Budi"},"timezone":"Asia/Jakarta","sessionId":5,"version":"0.34.0""""
        assertNull(Parse.me(JSONObject("""{$base,"prefs":{"meegle":true}}""")).meegle) // server lama
        val m = Parse.me(JSONObject("""{$base,"prefs":{"meegle":true,"meegleLastSync":"2026-12-02T03:00:00Z","meegleLastSummary":"2 baru",
            "meegleTitle":{"owner":"first","hideSelf":true,"parts":[{"part":"state","show":true},{"part":"bogus","show":true},
            {"part":"priority","show":true}]}}}""")).meegle!!
        assertTrue(m.enabled)
        assertEquals("2 baru", m.lastSummary)
        assertEquals(listOf("state", "priority", "owner", "id", "type", "project"), m.title.parts.map { it.part })
        assertEquals("[Backend Development][p0] Payment link feature", m.title.preview())
        val moved = m.title.copy(parts = m.title.parts.map { it.copy(show = it.part == "owner" || it.show) }).moved(2, 0)
        assertEquals("[Budi][Backend Development][p0] Payment link feature", moved.preview())
        assertEquals("[p0][Backend Development][Budi Santoso] Payment link feature", MeegleTitle.STANDARD.preview())
        assertEquals("first", JSONObject(moved.toJson().toString()).getString("owner"))
        // Server lama tanpa format info: bawaan, tombol minta sinkron tidak dipakai.
        assertFalse(m.infoSupported)
        assertEquals(MeegleInfoFormat.STANDARD, m.info)
    }

    @Test fun meegleOwnerAndInfoFormat() {
        assertEquals("MZK", MeegleTitle.ownerName(" Mohammad  Zulkifli Katili", "initials"))
        assertEquals("Katili", MeegleTitle.ownerName("Mohammad Zulkifli Katili", "last"))
        assertEquals("Mohammad", MeegleTitle.ownerName("Mohammad Zulkifli Katili", "first"))
        assertEquals("[p0][Backend Development][BS] Payment link feature", MeegleTitle.STANDARD.copy(owner = "initials").preview())
        assertEquals("full", MeegleTitle.STANDARD.copy(owner = "nick").normalized().owner)
        val base = """"user":{"id":1,"username":"budi","displayName":"Budi"},"timezone":"Asia/Jakarta","sessionId":5,"version":"0.35.0""""
        val m = Parse.me(JSONObject("""{$base,"prefs":{"meegle":true,"meegleTitle":{"owner":"last","parts":[]},
            "meegleInfo":{"parts":[{"part":"ongoing","show":true},{"part":"link","show":false}]},"meegleSyncRequest":""}}""")).meegle!!
        assertTrue(m.infoSupported)
        assertEquals("last", m.title.owner)
        assertEquals(listOf("ongoing", "link", "priority", "state", "owner", "due", "created"), m.info.parts.map { it.part })
        assertEquals("on going: 1 bulan 2 hari", m.info.preview())
        assertEquals("link", m.info.moved(1, 0).parts.first().part)
        assertEquals(7, MeegleInfoFormat.STANDARD.preview().lines().size)
    }

    @Test fun sseParser() {
        val p = SseParser()
        val raw = listOf(": ping", "", "event: delta", "data: {\"text\":\"Ha\"}", "", "event: done", "data: {\"a\":1}", "data: x", "", "")
        val events = raw.mapNotNull(p::line)
        assertEquals(listOf("delta" to "{\"text\":\"Ha\"}", "done" to "{\"a\":1}\nx"), events)
        val (msgs, batch) = Parse.chatReply(JSONObject("""{"user":{"id":1,"role":"user","content":"hai"},
            "assistant":{"id":2,"role":"assistant","content":"Halo","batchId":5},"batch":{"id":5,"status":"applied","items":[],"undoable":true}}"""))
        assertEquals(listOf(1L, 2L), msgs.map { it.id })
        assertEquals(5L, batch?.id)
    }

    @Test fun inboxDue() {
        val box = Parse.inbox(JSONObject("""{"last":12,"items":[{"id":12,"kind":"due","title":"Bayar listrik","body":"Tenggat 09.00",
            "url":"/","tag":"todo-3","todoId":3,"text":"Bayar listrik\n\ntoken","createdAt":"2026-11-27T10:00:00Z"}],"rev":5}"""))
        assertEquals(12, box.last)
        val c = box.items.single()
        assertEquals("due", c.kind)
        assertEquals(3, c.todoId)
        assertEquals("Bayar listrik\n\ntoken", c.text)
        assertFalse(c.textTruncated)
        assertEquals(0, c.reminderId)
    }

    @Test fun inboxTruncatedAndReminder() {
        val box = Parse.inbox(JSONObject("""{"last":3,"items":[{"id":3,"kind":"reminder","title":"Telepon","body":"","tag":"reminder-1",
            "reminderId":1,"todoId":9,"textTruncated":true}]}"""))
        val r = box.items.single()
        assertTrue(r.textTruncated)
        assertEquals("", r.text)
        assertEquals(9, r.todoId)
        assertEquals(1, r.reminderId)
    }

    @Test fun reminderNullTodo() {
        val r = Parse.reminder(JSONObject("""{"id":1,"todoId":null,"title":"x","message":"","schedule":{"kind":"daily","time":"08:00"},
            "nextFireAt":"2026-11-28T01:00:00Z","active":true,"scheduleText":"Tiap hari 08.00"}"""))
        assertNull(r.todoId)
        assertEquals("daily", r.scheduleKind)
    }

    @Test fun fcmConfig() {
        assertNull(Parse.fcm(JSONObject("""{"fcm":null,"version":"0.22.0"}""")))
        val c = Parse.fcm(JSONObject("""{"fcm":{"projectId":"p-123","appId":"1:2:android:3","apiKey":"AIza","senderId":"2"}}"""))
        assertEquals("p-123", c?.projectId)
        assertNull(Parse.fcm(JSONObject("""{"fcm":{"projectId":"p","appId":"","apiKey":"a","senderId":"2"}}""")))
    }

    @Test fun chatPage() {
        val p = Parse.chatPage(JSONObject("""{"messages":[{"id":1,"role":"user","content":"hai"},{"id":2,"role":"assistant","content":"ok","batchId":7}],
            "batches":{"7":{"id":7,"status":"pending","items":[{"op":"todo.create","summary":"Tambah todo"}],"undoable":false}}}"""))
        assertEquals(2, p.messages.size)
        assertEquals("pending", p.batches[7]?.status)
    }

    @Test fun copyText() {
        val t = Todo(1, "Bayar listrik", "token PLN", "open", "normal", "", "", "", "manual")
        assertEquals("Bayar listrik\n\ntoken PLN", t.copyText())
        assertEquals("Bayar listrik", t.copyText(titleOnly = true))
    }

    @Test fun serverUrl() {
        assertEquals("https://todo.contoh.id", ServerUrl.normalize(" todo.contoh.id/ "))
        assertEquals("https://todo.contoh.id", ServerUrl.normalize("https://todo.contoh.id/api"))
        assertNull(ServerUrl.normalize("http://todo.contoh.id"))
        assertEquals("http://10.0.2.2:8080", ServerUrl.normalize("http://10.0.2.2:8080"))
        assertNull(ServerUrl.normalize(""))
    }

    @Test fun versions() {
        assertTrue(Versions.newer("v0.22.1", "0.22.0"))
        assertFalse(Versions.newer("v0.22.0", "0.22.0"))
        assertFalse(Versions.newer("0.9.9", "0.22.0"))
        assertTrue(Versions.newer("1.0.0", "0.99.99"))
    }

    @Test fun clearCommand() {
        assertTrue(isClearCommand(" /Clear\n"))
        assertFalse(isClearCommand("/clear semua"))
        assertFalse(isClearCommand("clear"))
    }
}
