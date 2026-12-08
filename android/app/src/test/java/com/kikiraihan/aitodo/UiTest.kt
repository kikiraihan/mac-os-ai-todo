package com.kikiraihan.aitodo

import android.app.Application
import android.app.NotificationManager
import android.content.ClipboardManager
import android.content.Intent
import android.graphics.Bitmap
import android.graphics.Canvas
import androidx.activity.ComponentActivity
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.assertHasNoClickAction
import androidx.compose.ui.test.assertIsNotEnabled
import androidx.compose.ui.test.longClick
import androidx.compose.ui.test.assertHeightIsEqualTo
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.unit.dp
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.test.swipe
import androidx.compose.ui.test.swipeDown
import androidx.compose.ui.test.swipeLeft
import androidx.compose.ui.test.swipeUp
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performTextClearance
import androidx.compose.ui.test.performTextInput
import androidx.test.core.app.ApplicationProvider
import com.kikiraihan.aitodo.ui.AITodoTheme
import com.kikiraihan.aitodo.ui.Grouping
import com.kikiraihan.aitodo.ui.MainModel
import com.kikiraihan.aitodo.ui.MainScreen
import com.kikiraihan.aitodo.ui.NavStyle
import com.kikiraihan.aitodo.ui.SettingsScreen
import com.kikiraihan.aitodo.ui.Tab
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import java.io.File
import java.time.LocalDate

/**
 * Tes tampilan & notifikasi tanpa emulator (Robolectric). Screenshot setiap tab disimpan di
 * app/build/screenshots/ supaya bisa dilihat tanpa HP.
 */
@RunWith(RobolectricTestRunner::class)
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@Config(sdk = [34], qualifiers = "w400dp-h860dp-xhdpi", application = UiTest.TestApp::class)
class UiTest {
    /** Tanpa Firebase/Keystore (tidak tersedia di Robolectric). */
    class TestApp : Application() {
        override fun onCreate() {
            super.onCreate()
            Notifier.channels(this)
        }
    }

    @get:Rule val compose = createAndroidComposeRule<ComponentActivity>()
    private val app: Application = ApplicationProvider.getApplicationContext()

    private fun model(): MainModel {
        val today = LocalDate.now()
        return MainModel(app).apply {
            demo(
                me = Me(User(1, "budi", "Budi"), "Asia/Jakarta", false, 5, "0.22.0"),
                todos = listOf(
                    Todo(1, "Bayar listrik", "token PLN 20 digit", "open", "high", "Rumah", today.toString(), "09:00", "manual"),
                    Todo(2, "Kirim laporan mingguan", "", "open", "normal", "Kantor", today.minusDays(1).toString(), "", "mcp"),
                    Todo(3, "Beli galon", "", "open", "normal", "", today.toString(), "", "chat"),
                    Todo(4, "Servis motor", "", "open", "low", "", today.plusDays(3).toString(), "", "manual"),
                    // Selesai: id & tenggat sengaja berlawanan dengan waktu selesai (urutan harus menurut completedAt)
                    Todo(5, "Cuci mobil", "", "done", "normal", "", today.minusDays(5).toString(), "", "manual", "2026-12-01T02:00:00Z"),
                    Todo(6, "Bayar internet", "", "done", "normal", "", today.minusDays(9).toString(), "", "manual", "2026-12-03T02:00:00Z"),
                    Todo(7, "Kirim paket", "", "done", "normal", "", today.minusDays(1).toString(), "", "manual", "2026-11-20T02:00:00Z"),
                ),
                reminders = listOf(
                    Reminder(1, 1, "Bayar listrik", "", "Sekali, hari ini 08.30", "once", "2099-01-01T01:30:00Z", true),
                    Reminder(2, null, "Minum air", "", "Tiap hari 10.00", "daily", "2099-01-01T03:00:00Z", true),
                ),
                notes = listOf(
                    Note(1, "Resep sambal", "https://contoh.id/resep\n- cabai\n- bawang", "Dapur", true, "2026-11-27T03:00:00Z"),
                    Note(2, "Wifi kantor", "SSID: Lantai3", "", false, "2026-11-26T03:00:00Z"),
                ),
                chat = listOf(
                    ChatMessage(1, "user", "ingatkan bayar listrik besok jam 9", 0),
                    ChatMessage(2, "assistant", "Siap, aku buatkan pengingatnya:", 7),
                ),
                batches = listOf(Batch(7, "pending", listOf(BatchItem("reminder.create", "Pengingat “Bayar listrik” besok 09.00")), false)),
            )
        }
    }

    private fun shot(name: String) {
        compose.waitForIdle()
        // captureToImage menunggu redraw yang tidak pernah datang di Robolectric → gambar view jendela langsung.
        val v = compose.activity.window.decorView
        val bmp = Bitmap.createBitmap(v.width, v.height, Bitmap.Config.ARGB_8888)
        compose.runOnUiThread { v.draw(Canvas(bmp)) }
        val dir = File("build/screenshots").apply { mkdirs() }
        File(dir, "$name.png").outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun screens() {
        val m = model()
        val tab = androidx.compose.runtime.mutableStateOf<Tab?>(Tab.Todo)
        compose.setContent { AITodoTheme { MainScreen(m, tab.value) {} } }
        compose.onNodeWithText("Bayar listrik").assertExists()
        compose.onNodeWithText("Kirim laporan mingguan").assertExists() // terlambat ikut tampil di "Hari ini"
        shot("1-todo")
        for ((t, name) in listOf(Tab.Reminders to "2-pengingat", Tab.Notes to "3-catatan", Tab.Chat to "4-asisten")) {
            compose.runOnIdle { tab.value = t }
            shot(name)
        }
        compose.onNodeWithText("Ya, lakukan").assertExists()

        // Jawaban mengalir: titik "mengetik" hanya selama belum ada teks; setelah itu teks + kursor.
        compose.runOnIdle { m.demoLive("") }
        compose.onNodeWithContentDescription("Asisten sedang mengetik").assertExists()
        compose.runOnIdle { m.demoLive("Siap, aku catat bayar") }
        compose.onNodeWithContentDescription("Asisten sedang mengetik").assertDoesNotExist()
        compose.onNodeWithContentDescription("Asisten sedang menjawab: Siap, aku catat bayar").assertExists()
        shot("4b-asisten-mengalir")

        // Menu hamburger (bawaan): drawer gaya Claude, pilih tab dari sana.
        compose.runOnIdle { tab.value = Tab.Todo }
        compose.onNodeWithContentDescription("Buka menu").performClick()
        compose.mainClock.advanceTimeBy(1000)
        shot("5-menu")
        compose.onNodeWithText("Catatan").performClick()
        compose.mainClock.advanceTimeBy(1000)
        compose.onNodeWithText("Resep sambal").assertExists()

        // Gaya menu lain dari Pengaturan → Tampilan.
        compose.runOnIdle { m.chooseNavStyle(NavStyle.Top); tab.value = Tab.Todo }
        shot("6-menu-atas")
        // Datar (gaya web): ikon + nama tab, Pengaturan di ujung kanan.
        compose.runOnIdle { m.chooseNavStyle(NavStyle.Flat) }
        compose.onNodeWithText("Pengaturan").assertExists()
        shot("6b-menu-datar")
        compose.onNodeWithText("Pengingat").performClick()
        compose.onNodeWithText("Minum air").assertExists()
        compose.runOnIdle { tab.value = Tab.Todo }
        // Penuh: bar datar tanpa margin, selebar layar.
        compose.runOnIdle { m.chooseNavStyle(NavStyle.FlatFull) }
        compose.onNodeWithText("Pengaturan").assertDoesNotExist() // ikon saja
        compose.onNodeWithContentDescription("Pengaturan").assertExists()
        shot("6c-menu-penuh")
        // Tanpa header: ↻ di samping filter Todo, hapus riwayat di samping kotak pesan.
        compose.runOnIdle { tab.value = Tab.Chat }
        compose.onNodeWithContentDescription("Hapus riwayat chat").assertExists()
        shot("6e-menu-penuh-asisten")
        compose.runOnIdle { tab.value = Tab.Todo }
        compose.onNodeWithContentDescription("Sinkronkan sekarang").assertExists()
        shot("6f-menu-penuh-todo")
        // Penuh + nama tab (Pengaturan → Tampilan → Nama tab di menu), diingat per gaya.
        compose.runOnIdle { m.chooseNavLabels(true) }
        compose.onNodeWithText("Pengaturan").assertExists()
        shot("6d-menu-penuh-nama")
        compose.runOnIdle { m.chooseNavLabels(false); m.chooseNavStyle(NavStyle.Flat) }
        assertEquals(true, m.navLabels) // Datar tetap dengan nama
        compose.runOnIdle { m.chooseNavStyle(NavStyle.Bottom) }
        shot("7-menu-bawah")
        compose.runOnIdle { m.chooseNavStyle(NavStyle.Drawer) }
    }

    /** Geser kiri/kanan di badan halaman = pindah tab; geser di baris tetap milik baris (tab tidak pindah). */
    @Test fun swipeBetweenTabs() {
        val m = model()
        compose.setContent { AITodoTheme { MainScreen(m, Tab.Chat) {} } }
        val page = compose.onNodeWithTag(com.kikiraihan.aitodo.ui.TAB_SWIPE_TAG)
        // Jari ke kiri di area chat → tab berikutnya (Todo).
        page.performTouchInput { swipeLeft(right - 20f, left + width * 0.4f, 300) }
        compose.mainClock.advanceTimeBy(1000)
        compose.onNodeWithText("Bayar listrik").assertExists()
        assertEquals(Tab.Todo.ordinal, compose.runOnIdle { m.prefs.lastTab })
        // Geser 300px di baris todo (cukup untuk pindah tab, belum 55% untuk aksi baris) → milik baris, tetap di tab Todo.
        compose.onNodeWithText("Bayar listrik").performTouchInput { swipeLeft(centerX + 150f, centerX - 150f, 300) }
        compose.mainClock.advanceTimeBy(1000)
        assertEquals(Tab.Todo.ordinal, compose.runOnIdle { m.prefs.lastTab })
        // Latar kosong di bawah daftar (bukan di tombol ＋): jari ke kiri → Pengingat, jari ke kanan → kembali ke Todo.
        page.performTouchInput { swipe(Offset(left + width * 0.65f, bottom - 40f), Offset(left + width * 0.25f, bottom - 40f), 300) }
        compose.mainClock.advanceTimeBy(1000)
        assertEquals(Tab.Reminders.ordinal, compose.runOnIdle { m.prefs.lastTab })
        page.performTouchInput { swipe(Offset(left + 20f, bottom - 40f), Offset(left + width * 0.6f, bottom - 40f), 300) }
        compose.mainClock.advanceTimeBy(1000)
        assertEquals(Tab.Todo.ordinal, compose.runOnIdle { m.prefs.lastTab })
        // Selama jari masih menempel, halaman ikut bergeser: Todo & Pengingat tampil berdampingan (screenshot 8).
        page.performTouchInput { down(Offset(left + width * 0.7f, bottom - 40f)); moveBy(Offset(-width * 0.35f, 0f)) }
        compose.onNodeWithText("Beli galon").assertExists()
        compose.onNodeWithText("Minum air").assertExists()
        shot("8-geser-tab")
        page.performTouchInput { up() }
        compose.mainClock.advanceTimeBy(1000)
        assertEquals(Tab.Reminders.ordinal, compose.runOnIdle { m.prefs.lastTab })
        // Pengaturan → Tampilan → "Geser untuk pindah tab" mati: geser di latar tidak memindah tab.
        compose.runOnIdle { m.chooseSwipeTabs(false) }
        page.performTouchInput { swipe(Offset(left + width * 0.7f, bottom - 40f), Offset(left + width * 0.1f, bottom - 40f), 300) }
        compose.mainClock.advanceTimeBy(1000)
        assertEquals(Tab.Reminders.ordinal, compose.runOnIdle { m.prefs.lastTab })
        // Nyala lagi dengan jarak Jauh (40%): geser 30% belum cukup, halaman kembali.
        compose.runOnIdle { m.chooseSwipeTabs(true); m.chooseSwipeReach(com.kikiraihan.aitodo.ui.SwipeReach.Long) }
        page.performTouchInput { swipe(Offset(left + width * 0.7f, bottom - 40f), Offset(left + width * 0.4f, bottom - 40f), 2000) }
        compose.mainClock.advanceTimeBy(1000)
        assertEquals(Tab.Reminders.ordinal, compose.runOnIdle { m.prefs.lastTab })
        assertEquals("long", m.prefs.swipeReach)
    }

    /** Ketuk baris = pratinjau dulu (judul + detail + Salin/Ubah), bukan langsung form ubah — juga todo selesai. */
    @Test fun tapOpensPreview() {
        val m = model()
        val tab = androidx.compose.runtime.mutableStateOf<Tab?>(Tab.Todo)
        compose.setContent { AITodoTheme { MainScreen(m, tab.value) {} } }
        compose.onNodeWithText("Bayar listrik").performClick()
        compose.mainClock.advanceTimeBy(1000)
        compose.onAllNodesWithText("token PLN 20 digit").assertCountEquals(2) // baris + detail lengkap di pratinjau
        compose.onNodeWithText("Salin").assertExists()
        compose.onNodeWithText("Ubah todo").assertDoesNotExist() // belum masuk form ubah
        // Isi sedikit pun lembar tetap 70% tinggi layar (qualifier h860dp → 602dp)
        compose.onNodeWithTag(com.kikiraihan.aitodo.ui.PREVIEW_TAG).assertHeightIsEqualTo((860 * 0.7f).dp)
        shot("9-pratinjau-todo")
        compose.onNodeWithText("Ubah").performClick()
        compose.mainClock.advanceTimeBy(1000)
        compose.onNodeWithText("Ubah todo").assertExists()
    }

    /** Pegangan lembar: tarik ke atas = menempel ke ujung atas layar; tarik ke bawah lagi = tutup. */
    @Test fun previewHandleDrag() {
        val m = model()
        compose.setContent { AITodoTheme { MainScreen(m, Tab.Todo) {} } }
        compose.onNodeWithText("Bayar listrik").performClick()
        compose.mainClock.advanceTimeBy(1000)
        val sheet = compose.onNodeWithTag(com.kikiraihan.aitodo.ui.PREVIEW_TAG)
        val base = sheet.fetchSemanticsNode().size.height
        compose.onNodeWithTag(com.kikiraihan.aitodo.ui.PREVIEW_HANDLE_TAG).performTouchInput { swipeUp(centerY, centerY - 300f, 400) }
        compose.mainClock.advanceTimeBy(2000)
        val expanded = sheet.fetchSemanticsNode().size.height
        assertTrue("lembar harus membesar ($base → $expanded)", expanded > base * 1.3)
        compose.onNodeWithTag(com.kikiraihan.aitodo.ui.PREVIEW_HANDLE_TAG).performTouchInput { swipeDown(centerY, centerY + 400f, 400) }
        compose.mainClock.advanceTimeBy(2000)
        compose.waitForIdle()
        compose.onNodeWithTag(com.kikiraihan.aitodo.ui.PREVIEW_TAG).assertDoesNotExist()
    }

    /** Filter Selesai: yang terakhir diselesaikan paling atas, bukan menurut tenggat / id. */
    @Test fun doneSortedByCompletion() {
        val m = model()
        compose.setContent { AITodoTheme { MainScreen(m, Tab.Todo) {} } }
        compose.onNodeWithText("Selesai").performClick()
        fun top(t: String) = compose.onNodeWithText(t, substring = false).fetchSemanticsNode().boundsInRoot.top
        assertTrue(top("Bayar internet") < top("Cuci mobil"))
        assertTrue(top("Cuci mobil") < top("Kirim paket"))
    }

    @Test fun refreshButtonConfigurable() {
        val m = model()
        compose.setContent { AITodoTheme { MainScreen(m, Tab.Todo) {} } }
        compose.onNodeWithContentDescription("Sinkronkan sekarang").assertExists() // bawaan tampil
        compose.runOnIdle { m.chooseShowRefresh(false) }
        compose.onNodeWithContentDescription("Sinkronkan sekarang").assertDoesNotExist()
        assertFalse(m.prefs.showRefresh)
        compose.runOnIdle { m.chooseShowRefresh(true); m.chooseRefreshMeegle(false) }
        assertFalse(m.prefs.refreshMeegle)
    }

    @Test fun collapsibleGroups() {
        val m = model()
        m.chooseTodoGroup(Grouping.Category)
        compose.setContent { AITodoTheme { MainScreen(m, Tab.Todo) {} } }
        // Bawaan mati: judul kelompok bukan tombol, semua baris tampil.
        compose.onNodeWithText("Rumah").assertExists()
        compose.onNodeWithText("Rumah").assertHasNoClickAction()
        compose.onNodeWithText("Bayar listrik").assertExists()

        compose.runOnIdle { m.chooseCollapsibleGroups(true) }
        compose.onNodeWithText("Rumah").performClick()
        compose.onNodeWithText("Bayar listrik").assertDoesNotExist()
        compose.onNodeWithText("Kirim laporan mingguan").assertExists() // kelompok lain tetap terbuka
        assertTrue("todo:Rumah" in m.prefs.collapsedGroups) // diingat
        shot("8-kelompok-dilipat")
        // Sedang mencari: kelompok yang dilipat ikut terbuka supaya hasilnya terlihat; dikosongkan → terlipat lagi.
        compose.onNodeWithContentDescription("Cari todo").performTextInput("listrik")
        compose.onNodeWithText("Bayar listrik").assertExists()
        compose.onNodeWithText("Rumah").assertHasNoClickAction()
        compose.onNodeWithContentDescription("Cari todo").performTextClearance()
        compose.onNodeWithText("Bayar listrik").assertDoesNotExist()
        assertTrue("todo:Rumah" in m.prefs.collapsedGroups)
        compose.onNodeWithText("Rumah").performClick()
        compose.onNodeWithText("Bayar listrik").assertExists()

        // Dimatikan lagi: kelompok yang dilipat ikut terbuka.
        compose.runOnIdle { m.toggleGroup("todo:Rumah"); m.chooseCollapsibleGroups(false) }
        compose.onNodeWithText("Bayar listrik").assertExists()
        compose.runOnIdle { m.toggleGroup("todo:Rumah"); m.chooseTodoGroup(Grouping.None) }
    }

    @Test fun reorderGroups() {
        val m = model()
        m.chooseTodoGroup(Grouping.Category)
        m.prefs.todoFilter = "all"
        compose.setContent { AITodoTheme { MainScreen(m, Tab.Todo) {} } }
        // Bawaan abjad: Kantor, Rumah, Tanpa kategori. Tekan lama judul → menu urutkan.
        compose.onNodeWithText("Rumah").assertHasNoClickAction() // ketuk tetap bukan tombol (lipat mati)
        compose.onNodeWithText("Rumah").performTouchInput { longClick() }
        compose.onNodeWithText("Urutan bawaan (abjad)").assertIsNotEnabled()
        compose.onNodeWithText("Paling atas").performClick()
        assertEquals(listOf("Rumah", "Kantor", ""), m.groupOrders["todo"])
        assertEquals(listOf("Rumah", "Kantor", ""), m.prefs.groupOrder("todo")) // diingat
        shot("9-urutan-kelompok")
        // Kembali ke abjad
        compose.onNodeWithText("Kantor").performTouchInput { longClick() }
        compose.onNodeWithText("Urutan bawaan (abjad)").performClick()
        assertEquals(emptyList<String>(), m.prefs.groupOrder("todo"))
        compose.runOnIdle { m.chooseTodoGroup(Grouping.None) }
    }

    @Test fun sortTodos() {
        val m = model()
        m.prefs.todoFilter = "all"
        compose.setContent { AITodoTheme { MainScreen(m, Tab.Todo) {} } }
        // Tekan lama → Urutkan: mode urutkan (○ jadi ≡, bar "Seret ≡ untuk mengurutkan").
        compose.onNodeWithText("Bayar listrik").performTouchInput { longClick() }
        compose.onNodeWithText("Urutkan").performClick()
        compose.onNodeWithText("Seret ≡ untuk mengurutkan").assertExists()
        compose.onNodeWithContentDescription("Pindahkan “Bayar listrik”").assertExists()
        compose.onNodeWithContentDescription("Tandai selesai").assertDoesNotExist()
        // Tekan lama di mode urutkan = menu pindah.
        compose.onNodeWithText("Bayar listrik").performTouchInput { longClick() }
        compose.onNodeWithText("Paling atas").performClick()
        val ids = m.itemOrders["todo"].orEmpty()
        assertEquals(1L, ids.first()) // bawaan terbaru dibuat dulu: Bayar listrik (#1) paling bawah
        assertEquals(ids, m.prefs.itemOrder("todo")) // diingat
        shot("10-urutkan-todo")
        compose.onNodeWithText("Tutup").performClick()
        compose.onNodeWithText("Seret ≡ untuk mengurutkan").assertDoesNotExist()
        // Kembali ke urutan bawaan
        compose.onNodeWithText("Bayar listrik").performTouchInput { longClick() }
        compose.onNodeWithText("Urutkan").performClick()
        compose.onNodeWithText("Bayar listrik").performTouchInput { longClick() }
        compose.onNodeWithText("Urutan bawaan (menurut waktu)").performClick()
        assertEquals(emptyList<Long>(), m.prefs.itemOrder("todo"))
    }

    @Test fun viewFromChat() {
        val m = model()
        // Kartu aksi yang sudah dijalankan: item todo.create membawa kind + id → tombol Lihat.
        m.batches[7] = Batch(7, "applied", listOf(BatchItem("todo.create", "Ditambahkan: Beli galon", "todo", 3)), true)
        compose.setContent { AITodoTheme { MainScreen(m, Tab.Chat) {} } }
        compose.onNodeWithText("↶ Batalkan").assertExists()
        compose.onNodeWithText("Lihat").performClick()
        compose.waitForIdle()
        // Pindah ke tab Todo, filter Hari ini (tenggat hari ini), pratinjau langsung terbuka.
        assertEquals(Tab.Todo.ordinal, compose.runOnIdle { m.prefs.lastTab })
        assertEquals(null, m.reveal)
        compose.onNodeWithText("Ubah").assertExists()
        shot("11-lihat-dari-chat")
    }

    @Test fun dragTodoHandle() {
        val m = model()
        m.prefs.todoFilter = "all"
        compose.setContent { AITodoTheme { MainScreen(m, Tab.Todo) {} } }
        compose.onNodeWithText("Kirim laporan mingguan").performTouchInput { longClick() }
        compose.onNodeWithText("Urutkan").performClick()
        // Urutan bawaan (terbaru dibuat dulu): Servis motor (#4), Beli galon, Kirim laporan, Bayar listrik. Seret ≡ ke bawah.
        compose.onNodeWithContentDescription("Pindahkan “Kirim laporan mingguan”", useUnmergedTree = true).performTouchInput {
            down(center); repeat(20) { moveBy(androidx.compose.ui.geometry.Offset(0f, 25f)) }; up()
        }
        compose.waitForIdle()
        val ids = m.prefs.itemOrder("todo")
        assertEquals(listOf(4L, 3L, 1L, 2L), ids) // diseret ke paling bawah
    }

    /** Pengaturan → Tampilan → Geser untuk pindah tab: switch (bawaan nyala) + Jarak geser (hanya saat nyala). */
    @Test fun swipeTabsSetting() {
        val m = model()
        compose.setContent { AITodoTheme { SettingsScreen(m) {} } }
        compose.onNodeWithText("Jauh").performScrollTo().performClick()
        assertEquals("long", m.prefs.swipeReach)
        shot("13-pengaturan-geser-tab")
        compose.runOnIdle { m.chooseSwipeTabs(false) }
        compose.onNodeWithText("Jarak geser").assertDoesNotExist()
        assertEquals(false, m.prefs.swipeTabs)
    }

    /** Pengaturan → Tampilan → Geser baris untuk aksi (per tab, bawaan nyala): mati = geser di baris jatuh ke geser pindah tab. */
    @Test fun swipeRowsSetting() {
        val m = model()
        assertEquals(true, m.swipeRowsOn("todo"))
        compose.runOnIdle { m.chooseSwipeRows("todo", false) }
        assertEquals(false, m.prefs.swipeRows("todo"))
        assertEquals(true, m.prefs.swipeRows("note"))
        compose.setContent { AITodoTheme { MainScreen(m, Tab.Todo) {} } }
        // Geser 300px di baris todo: baris tidak bisa digeser lagi, jadi halaman pindah ke Pengingat.
        compose.onNodeWithText("Bayar listrik").performTouchInput { swipeLeft(centerX + 150f, centerX - 150f, 300) }
        compose.mainClock.advanceTimeBy(1000)
        assertEquals(Tab.Reminders.ordinal, compose.runOnIdle { m.prefs.lastTab })
        assertEquals(false, m.todos.first { it.id == 1L }.done)
    }

    /** Pengaturan → Tampilan → Menu: 4 gaya, Datar = gaya web (diingat). */
    @Test fun navStylePicker() {
        val m = model()
        compose.setContent { AITodoTheme { SettingsScreen(m) {} } }
        compose.onNodeWithText("Datar").performScrollTo().performClick()
        assertEquals(NavStyle.Flat, m.navStyle)
        assertEquals("flat", m.prefs.navStyle)
        compose.onNodeWithText("Nama tab di menu").assertExists()
        compose.onNodeWithText("Penuh").performClick()
        assertEquals("flatFull", m.prefs.navStyle)
        assertEquals(false, m.navLabels) // bawaan Penuh: ikon saja
        compose.runOnIdle { m.chooseNavLabels(true) }
        assertEquals(true, m.prefs.navLabels("flatFull"))
        compose.runOnIdle { m.chooseNavLabels(false) }
        shot("12-pengaturan-menu")
        compose.runOnIdle { m.chooseNavStyle(NavStyle.Drawer) }
    }

    @Test fun whatsAppSettings() {
        val m = model()
        m.demo(
            me = Me(User(1, "budi", "Budi"), "Asia/Jakarta", false, 5, "0.26.0",
                whatsapp = WhatsAppPrefs(listOf("6281234567890"), "09:00", "", true)),
            todos = emptyList(), reminders = emptyList(), notes = emptyList(), chat = emptyList(), batches = emptyList(),
        )
        compose.setContent { AITodoTheme { SettingsScreen(m) {} } }
        compose.onNodeWithText("WhatsApp").assertExists()
        compose.onNodeWithText("+6281234567890").assertExists()
        compose.onNodeWithText("09:00").assertExists()
        compose.onNodeWithText("Mati").assertExists() // pesan malam dimatikan
        compose.onNodeWithText("＋ Tambah nomor").performClick()
        compose.onNodeWithText("Nomor WhatsApp 2").assertExists()
        shot("9-pengaturan-whatsapp")
    }

    @Test fun meegleSettings() {
        val m = model()
        m.demo(
            me = Me(User(1, "budi", "Budi"), "Asia/Jakarta", false, 5, "0.34.0",
                meegle = MeegleInfo(true, MeegleTitle.STANDARD, "2026-12-02T03:00:00Z", "2 baru", MeegleInfoFormat.STANDARD, true)),
            todos = emptyList(), reminders = emptyList(), notes = emptyList(), chat = emptyList(), batches = emptyList(),
        )
        compose.setContent { AITodoTheme { SettingsScreen(m) {} } }
        compose.onNodeWithText("Format judul todo").performScrollTo()
        compose.onNodeWithText("Contoh: [p0][Backend Development][Budi Santoso] Payment link feature").assertExists()
        compose.onNodeWithText("ID tiket").assertExists()
        compose.onNodeWithText("Inisial").assertExists()
        compose.onNodeWithText("↻ sekalian sinkron Meegle").assertExists()
        compose.onNodeWithText("Sembunyikan owner kalau itu saya").performScrollTo()
        shot("10-pengaturan-meegle")
        compose.onNodeWithText("Lama berjalan (on going)").performScrollTo()
        compose.onNodeWithText("Info di detail todo").assertExists()
        shot("11-pengaturan-meegle-info")
    }

    @Test fun notificationActionsAndCopy() {
        shadowOf(app).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
        val due = InboxItem(43, "due", "Bayar listrik", "Tenggat 10 menit lagi", "todo-1", 1, 0, "Bayar listrik\n\ntoken", false)
        Notifier.show(app, due)
        val nm = shadowOf(app.getSystemService(NotificationManager::class.java))
        val n = nm.allNotifications.single()
        assertEquals(Notifier.CH_DUE, n.channelId)
        assertEquals(listOf("Salin", "Selesai"), n.actions.map { it.title.toString() })

        val rem = InboxItem(44, "reminder", "Minum air", "", "reminder-2", 0, 2, "Minum air", false)
        Notifier.show(app, rem)
        assertEquals(listOf("Salin", "Tunda 10 mnt"), nm.allNotifications.first { it.channelId == Notifier.CH_REMINDER }.actions.map { it.title.toString() })

        // Tombol Salin: teks langsung masuk clipboard tanpa membuka aplikasi.
        val pi = n.actions[0].actionIntent
        val sent: Intent = shadowOf(pi).savedIntent
        ActionReceiver().onReceive(app, sent)
        org.robolectric.shadows.ShadowLooper.idleMainLooper()
        Thread.sleep(300)
        org.robolectric.shadows.ShadowLooper.idleMainLooper()
        val clip = app.getSystemService(ClipboardManager::class.java).primaryClip
        assertNotNull(clip)
        assertEquals("Bayar listrik\n\ntoken", clip!!.getItemAt(0).text.toString())
    }
}
