package com.kikiraihan.aitodo.ui

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.outlined.Menu
import androidx.compose.material3.CenterAlignedTopAppBar
import androidx.compose.material3.DrawerState
import androidx.compose.material3.DrawerValue
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.IconButton
import androidx.compose.material3.ModalDrawerSheet
import androidx.compose.material3.ModalNavigationDrawer
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationBarItemDefaults
import androidx.compose.material3.NavigationDrawerItem
import androidx.compose.material3.NavigationDrawerItemDefaults
import androidx.compose.material3.rememberDrawerState
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import kotlinx.coroutines.launch
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.Chat
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Description
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.outlined.DeleteSweep
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.TextButton
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.material.icons.automirrored.outlined.Chat
import androidx.compose.material.icons.outlined.Add
import androidx.compose.material.icons.outlined.CheckCircle
import androidx.compose.material.icons.outlined.Description
import androidx.compose.material.icons.outlined.Notifications
import androidx.compose.material.icons.outlined.Refresh
import androidx.compose.material.icons.outlined.Settings
import androidx.compose.material.icons.outlined.CloudOff
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.awaitHorizontalTouchSlopOrCancellation
import androidx.compose.foundation.gestures.horizontalDrag
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.positionChange
import androidx.compose.ui.input.pointer.util.VelocityTracker
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.platform.testTag
import kotlin.math.abs
import kotlin.math.sign

/** icon = tidak terpilih (garis), selectedIcon = terpilih (terisi, aksen). */
enum class Tab(val label: String, val icon: ImageVector, val selectedIcon: ImageVector) {
    Chat("Asisten", Icons.AutoMirrored.Outlined.Chat, Icons.AutoMirrored.Filled.Chat),
    Todo("Todo", Icons.Outlined.CheckCircle, Icons.Filled.CheckCircle),
    Reminders("Pengingat", Icons.Outlined.Notifications, Icons.Filled.Notifications),
    Notes("Catatan", Icons.Outlined.Description, Icons.Filled.Description),
}

/**
 * Gaya menu tab, dipilih di Pengaturan → Tampilan. Bawaan: hamburger (drawer dari kiri, seperti aplikasi Claude di Android).
 * Atas = segmented control ikon (gaya popover Mac), Bawah = NavigationBar Material.
 */
enum class NavStyle(val key: String, val label: String) {
    Drawer("drawer", "Hamburger"),
    Top("top", "Atas"),
    /** Datar = bar tab gaya web HP: ikon + label di bawahnya (Asisten … Pengaturan), kotak terpilih putih, tanpa pil. */
    Flat("flat", "Datar"),
    /** Penuh = Datar tanpa margin: bar selebar layar, tanpa sudut membulat, latarnya menyambung sampai status bar. */
    FlatFull("flatFull", "Penuh"),
    Bottom("bottom", "Bawah"),
    ;

    companion object {
        fun of(key: String) = entries.firstOrNull { it.key == key } ?: Drawer
    }
}

/**
 * Menu 4 tab di atas berupa segmented control ikon saja (mirip popover Mac & web HP), lalu judul besar
 * (nama tab); tombol utama = ikon bulat (＋). Tab Asisten: tombol hapus riwayat chat di header.
 * Gaya menu bisa diganti (`NavStyle`): hamburger (bawaan) = bar ringkas ≡ + judul di tengah, menu & ⚙ di drawer;
 * bawah = judul besar + ⚙ di header, tab di NavigationBar.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MainScreen(model: MainModel, openTab: Tab?, onOpened: () -> Unit) {
    var tab by remember { mutableIntStateOf(model.prefs.lastTab.coerceIn(0, Tab.entries.size - 1)) }
    var settings by remember { mutableStateOf(false) }
    var adding by remember { mutableStateOf(false) }
    val snack = remember { SnackbarHostState() }

    LaunchedEffect(openTab) {
        if (openTab != null) {
            tab = openTab.ordinal
            onOpened()
        }
    }
    LaunchedEffect(tab) { model.prefs.lastTab = tab }
    // "Lihat" dari kartu aksi chat → pindah ke tab item itu (tabnya sendiri yang membuka pratinjau).
    LaunchedEffect(model.reveal) {
        val r = model.reveal ?: return@LaunchedEffect
        tab = when (r.kind) { "todo" -> Tab.Todo; "reminder" -> Tab.Reminders; else -> Tab.Notes }.ordinal
    }
    LaunchedEffect(model.message) {
        model.message?.let {
            snack.showSnackbar(it)
            model.message = null
        }
    }

    if (settings) return SettingsScreen(model) { settings = false }

    val current = Tab.entries[tab]
    val style = model.navStyle
    val drawer = rememberDrawerState(DrawerValue.Closed)
    val scope = rememberCoroutineScope()
    BackHandler(enabled = drawer.isOpen) { scope.launch { drawer.close() } }

    // Ikon status & aksi tab di header, sama untuk semua gaya menu.
    val headerActions: @Composable () -> Unit = {
        if (!model.online) Icon(Icons.Outlined.CloudOff, "Offline", Modifier.padding(horizontal = 8.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
        // ↻ di tab Todo: muat ulang dari server + minta Mac sinkron Meegle (kalau aktif).
        if (current == Tab.Todo && model.showRefresh) {
            if (style == NavStyle.Drawer) {
                IconButton(onClick = model::resync, enabled = !model.syncing) { Icon(Icons.Outlined.Refresh, "Sinkronkan sekarang") }
            } else {
                RoundIconButton(Icons.Outlined.Refresh, "Sinkronkan sekarang") { model.resync() }
            }
        }
        if (current == Tab.Chat && model.chat.isNotEmpty()) {
            if (style == NavStyle.Drawer) {
                IconButton(onClick = { model.confirmClearChat = true }) { Icon(Icons.Outlined.DeleteSweep, "Hapus riwayat chat") }
            } else {
                RoundIconButton(Icons.Outlined.DeleteSweep, "Hapus riwayat chat") { model.confirmClearChat = true }
            }
        }
    }

    val content: @Composable () -> Unit = {
        val scroll = if (style == NavStyle.Drawer) TopAppBarDefaults.pinnedScrollBehavior() else TopAppBarDefaults.exitUntilCollapsedScrollBehavior()
        Scaffold(
            modifier = Modifier.nestedScroll(scroll.nestedScrollConnection),
            topBar = {
                when (style) {
                    // Gaya Claude: ≡ di kiri, nama tab di tengah, aksi tab di kanan. Satu baris, tanpa judul besar.
                    // Tanpa judul halaman (keputusan pemilik): ≡ di kiri, aksi tab di kanan saja.
                    NavStyle.Drawer -> CenterAlignedTopAppBar(
                        navigationIcon = {
                            IconButton(onClick = { scope.launch { drawer.open() } }) { Icon(Icons.Outlined.Menu, "Buka menu") }
                        },
                        title = {},
                        actions = { headerActions() },
                        colors = TopAppBarDefaults.centerAlignedTopAppBarColors(
                            containerColor = MaterialTheme.colorScheme.background,
                            scrolledContainerColor = MaterialTheme.colorScheme.background,
                        ),
                        scrollBehavior = scroll,
                    )
                    // Baris atas seperti header popover Mac: menu tab (ikon) + ⚙ bulat (gaya Muse). Judul besar di bawahnya.
                    NavStyle.Top -> Surface(color = MaterialTheme.colorScheme.background) {
                        Column(Modifier.windowInsetsPadding(TopAppBarDefaults.windowInsets)) {
                            // Tanpa judul besar: aksi tab (↻ / hapus chat) ikut di baris ini, konten langsung di bawahnya.
                            Row(Modifier.fillMaxWidth().padding(start = 16.dp, end = 12.dp, top = 8.dp, bottom = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                                TabSegments(current, Modifier.weight(1f)) { tab = it.ordinal }
                                headerActions()
                                RoundIconButton(Icons.Outlined.Settings, "Pengaturan") { settings = true }
                            }
                        }
                    }
                    // Gaya web HP: bar tab datar (ikon + label, termasuk Pengaturan) lalu judul besar di bawahnya.
                    NavStyle.Flat -> Surface(color = MaterialTheme.colorScheme.background) {
                        Column(Modifier.windowInsetsPadding(TopAppBarDefaults.windowInsets)) {
                            FlatTabs(current, Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 4.dp), labels = model.navLabels,
                                onSettings = { settings = true }) { tab = it.ordinal }
                            // Tanpa judul besar; ↻ & hapus chat ada di layar tabnya (`inlineActions`).
                            if (!model.online) OfflineStrip()
                        }
                    }
                    // Datar tanpa margin: bar menempel ke tepi layar (kiri, kanan, atas sampai status bar).
                    NavStyle.FlatFull -> Column {
                        Surface(color = MaterialTheme.colorScheme.surfaceContainerHighest) {
                            FlatTabs(current, Modifier.fillMaxWidth().windowInsetsPadding(TopAppBarDefaults.windowInsets), full = true, labels = model.navLabels,
                                onSettings = { settings = true }) { tab = it.ordinal }
                        }
                        if (!model.online) OfflineStrip()
                    }
                    // Menu di bawah: tanpa judul, hanya baris ringkas aksi tab + ⚙ bulat rata kanan.
                    NavStyle.Bottom -> Surface(color = MaterialTheme.colorScheme.background) {
                        Row(Modifier.fillMaxWidth().windowInsetsPadding(TopAppBarDefaults.windowInsets)
                            .padding(start = 16.dp, end = 12.dp, top = 8.dp, bottom = 4.dp),
                            horizontalArrangement = Arrangement.End, verticalAlignment = Alignment.CenterVertically) {
                            headerActions()
                            RoundIconButton(Icons.Outlined.Settings, "Pengaturan") { settings = true }
                        }
                    }
                }
            },
            bottomBar = {
                if (style == NavStyle.Bottom) TabBar(current) { tab = it.ordinal }
            },
            floatingActionButton = {
                if (current == Tab.Todo || current == Tab.Reminders || current == Tab.Notes) {
                    FloatingActionButton(onClick = { adding = true }) { Icon(Icons.Outlined.Add, "Tambah") }
                }
            },
            snackbarHost = { SnackbarHost(snack) },
        ) { pad ->
            // Geser kiri/kanan di badan halaman = pindah tab (seperti pager). Baris yang bisa digeser (SwipeRow), carousel
            // chip & daftar yang digulir menangani geserannya sendiri lebih dulu, jadi tab hanya pindah kalau geseran itu
            // tidak dipakai anak (latar kosong, judul kelompok, area chat, dst.).
            val m = Modifier.padding(pad).fillMaxSize().testTag(TAB_SWIPE_TAG).swipeTabs(current) { tab = it.ordinal }
            AnimatedContent(
                current, m,
                transitionSpec = {
                    // Tab di kanan masuk dari kanan, tab di kiri masuk dari kiri — sama dengan arah jari.
                    val dir = if (targetState.ordinal > initialState.ordinal) 1 else -1
                    (slideInHorizontally(tween(TAB_ANIM_MS)) { w -> dir * w / 4 } + fadeIn(tween(TAB_ANIM_MS)))
                        .togetherWith(slideOutHorizontally(tween(TAB_ANIM_MS)) { w -> -dir * w / 4 } + fadeOut(tween(TAB_ANIM_MS / 2)))
                },
                label = "tab",
            ) { t ->
                when (t) {
                    Tab.Chat -> ChatScreen(model, Modifier)
                    Tab.Todo -> TodoScreen(model, Modifier, adding) { adding = false }
                    Tab.Reminders -> RemindersScreen(model, Modifier, adding) { adding = false }
                    Tab.Notes -> NotesScreen(model, Modifier, adding) { adding = false }
                }
            }
        }
    }

    if (style == NavStyle.Drawer) {
        // Geser untuk membuka dimatikan supaya tidak bentrok dengan gestur geser baris (kanan = aksi utama);
        // saat terbuka, geser ke kiri / ketuk luar / tombol kembali menutup.
        ModalNavigationDrawer(
            drawerState = drawer,
            gesturesEnabled = drawer.isOpen,
            drawerContent = {
                AppDrawer(
                    model, drawer, current,
                    onSelect = { t -> tab = t.ordinal; scope.launch { drawer.close() } },
                    onSettings = { scope.launch { drawer.snapTo(DrawerValue.Closed) }; settings = true },
                )
            },
            content = content,
        )
    } else {
        content()
    }
    if (model.confirmClearChat) {
        // Sama dengan Mac: semua pesan dihapus; kartu aksi yang menunggu ikut batal, yang sudah jalan tidak bisa di-undo lagi.
        AlertDialog(
            onDismissRequest = { model.confirmClearChat = false },
            title = { Text("Hapus riwayat chat?") },
            text = { Text("Semua pesan dengan asisten dihapus. Kartu aksi yang belum dikonfirmasi ikut batal, dan aksi yang sudah jalan tidak bisa di-undo lagi.") },
            confirmButton = { TextButton(onClick = { model.confirmClearChat = false; model.clearChat() }) { Text("Hapus", color = MaterialTheme.colorScheme.error) } },
            dismissButton = { TextButton(onClick = { model.confirmClearChat = false }) { Text("Batal") } },
        )
    }
}

/** Tag badan halaman yang bisa digeser untuk pindah tab (dipakai tes). */
const val TAB_SWIPE_TAG = "tab-swipe"

/** Lama animasi geser saat pindah tab (ketuk menu maupun geser). */
private const val TAB_ANIM_MS = 220

/** Geser minimal (bagian lebar layar) supaya tab pindah; kibasan cepat cukup TAB_SWIPE_MIN_DP. */
private const val TAB_SWIPE_DISTANCE = 0.25f
private const val TAB_SWIPE_MIN_DP = 48
private const val TAB_SWIPE_VELOCITY_DP = 900

/**
 * Geser kiri/kanan untuk pindah tab: jari ke kiri = tab berikutnya (Asisten → Todo → Pengingat → Catatan), jari ke kanan
 * = tab sebelumnya; tidak memutar di ujung. Pindah kalau digeser ≥25% lebar layar atau dikibas cepat, dengan tik getar.
 * Berjalan di lintasan pointer biasa (Main), jadi anak yang memakai geseran horizontal lebih dulu (SwipeRow, carousel
 * chip, kolom teks) menang — gestur ini batal kalau geserannya sudah dipakai anak, begitu juga kalau digulir vertikal.
 */
@Composable
private fun Modifier.swipeTabs(current: Tab, onSelect: (Tab) -> Unit): Modifier {
    val haptic = LocalHapticFeedback.current
    val tab by rememberUpdatedState(current)
    val select by rememberUpdatedState(onSelect)
    return pointerInput(Unit) {
        awaitEachGesture {
            val down = awaitFirstDown(requireUnconsumed = false)
            val velocity = VelocityTracker()
            velocity.addPosition(down.uptimeMillis, down.position)
            var total = 0f
            val start = awaitHorizontalTouchSlopOrCancellation(down.id) { change, over ->
                change.consume()
                total += over
            } ?: return@awaitEachGesture
            velocity.addPosition(start.uptimeMillis, start.position)
            val ended = horizontalDrag(start.id) { change ->
                total += change.positionChange().x
                velocity.addPosition(change.uptimeMillis, change.position)
                change.consume()
            }
            if (!ended) return@awaitEachGesture
            val v = velocity.calculateVelocity().x
            val far = abs(total) >= size.width * TAB_SWIPE_DISTANCE
            val flung = abs(total) >= TAB_SWIPE_MIN_DP.dp.toPx() && abs(v) >= TAB_SWIPE_VELOCITY_DP.dp.toPx() && sign(v) == sign(total)
            if (!far && !flung) return@awaitEachGesture
            val next = Tab.entries.getOrNull(tab.ordinal + if (total < 0f) 1 else -1) ?: return@awaitEachGesture
            haptic.performHapticFeedback(HapticFeedbackType.SegmentTick)
            select(next)
        }
    }
}

/**
 * Segmented control gaya Apple, ikon saja, berbentuk pil (gaya Muse): jalur abu-abu membulat, "tombol" terang dengan bayangan tipis
 * yang bergeser ke tab terpilih (satu-satunya animasi, menjawab ketukan). Ikon terpilih terisi & beraksen,
 * lainnya garis abu. Nama tab = label aksesibilitas (dan judul besar di bawahnya). Tinggi 44dp (area ketuk ≥40).
 */
@Composable
private fun TabSegments(current: Tab, modifier: Modifier, onSelect: (Tab) -> Unit) {
    val colors = MaterialTheme.colorScheme
    val n = Tab.entries.size
    val pos by animateFloatAsState(current.ordinal.toFloat(), spring(dampingRatio = 0.8f, stiffness = Spring.StiffnessMediumLow), label = "segmen")
    BoxWithConstraints(
        modifier
            .height(44.dp)
            .clip(RoundedCornerShape(22.dp))
            .background(colors.surfaceContainerHighest)
            .padding(3.dp),
    ) {
        val seg = maxWidth / n
        Box(
            Modifier
                .offset(x = seg * pos)
                .width(seg)
                .fillMaxHeight()
                .shadow(1.dp, RoundedCornerShape(19.dp))
                .clip(RoundedCornerShape(19.dp))
                .background(colors.surfaceContainerLowest),
        )
        Row(Modifier.fillMaxSize().selectableGroup()) {
            Tab.entries.forEach { t ->
                val selected = t == current
                Box(
                    Modifier
                        .weight(1f)
                        .fillMaxHeight()
                        .clip(RoundedCornerShape(19.dp))
                        .selectable(selected = selected, role = Role.Tab, onClick = { onSelect(t) })
                        .semantics { contentDescription = t.label },
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(
                        if (selected) t.selectedIcon else t.icon, null, Modifier.size(22.dp),
                        tint = if (selected) colors.primary else colors.onSurfaceVariant,
                    )
                }
            }
        }
    }
}

/**
 * Bar tab datar gaya web HP (`web/src/App.vue`): jalur abu-abu bersudut membulat (bukan pil), tiap item ikon + label kecil
 * di bawahnya; yang terpilih = kotak terang dengan bayangan tipis, ikon & label beraksen. Item terakhir Pengaturan
 * (membuka halaman Pengaturan, bukan tab). Tinggi 56dp (area ketuk ≥40).
 * full = gaya Penuh: bar tanpa margin & tanpa sudut membulat (selebar layar), tiap ikon berjarak (padding) & bar diberi
 * jarak tipis atas-bawah; item terpilih tetap kotak membulat dengan bayangan tipis seperti Datar.
 * labels = nama tab di bawah ikon (Pengaturan → Tampilan → "Nama tab di menu"); mati = **ikon saja** (nama = label
 * aksesibilitas), bar 48dp (item 40dp, area ketuk ≥40).
 */
@Composable
private fun FlatTabs(current: Tab, modifier: Modifier, full: Boolean = false, labels: Boolean = true, onSettings: () -> Unit, onSelect: (Tab) -> Unit) {
    val colors = MaterialTheme.colorScheme
    val itemShape = RoundedCornerShape(9.dp)
    Row(
        modifier
            .height(if (labels) (if (full) 60.dp else 56.dp) else 48.dp)
            .then(if (full) Modifier else Modifier.clip(RoundedCornerShape(12.dp)))
            .background(colors.surfaceContainerHighest)
            .padding(if (full) PaddingValues(horizontal = 8.dp, vertical = 4.dp) else PaddingValues(3.dp))
            .selectableGroup(),
        horizontalArrangement = Arrangement.spacedBy(if (full) 6.dp else 0.dp),
    ) {
        @Composable
        fun Item(label: String, icon: ImageVector, selected: Boolean, role: Role, onClick: () -> Unit) {
            val tint = if (selected) colors.primary else colors.onSurfaceVariant
            Column(
                Modifier
                    .weight(1f)
                    .fillMaxHeight()
                    .then(if (selected) Modifier.shadow(1.dp, itemShape) else Modifier)
                    .clip(itemShape)
                    .background(if (selected) colors.surfaceContainerLowest else Color.Transparent)
                    .selectable(selected = selected, role = role, onClick = onClick)
                    .then(if (!labels) Modifier.semantics { contentDescription = label } else Modifier),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.Center,
            ) {
                if (!labels) {
                    // Ikon saja, nama tab dibacakan lewat label aksesibilitas
                    Icon(icon, null, Modifier.size(22.dp), tint = tint)
                } else {
                    Icon(icon, null, Modifier.size(20.dp), tint = tint)
                    Text(label, style = MaterialTheme.typography.labelSmall, color = tint, maxLines = 1, softWrap = false,
                        fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal)
                }
            }
        }
        Tab.entries.forEach { t ->
            val selected = t == current
            Item(t.label, if (selected) t.selectedIcon else t.icon, selected, Role.Tab) { onSelect(t) }
        }
        Item("Pengaturan", Icons.Outlined.Settings, false, Role.Button, onSettings)
    }
}

/** Gaya Datar & Penuh tidak punya header: penanda offline tipis di bawah bar tab (hanya saat offline). */
@Composable
private fun OfflineStrip() {
    Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 4.dp), verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        Icon(Icons.Outlined.CloudOff, null, Modifier.size(16.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
        Text("Offline", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

/** Gaya Datar & Penuh: tanpa header, jadi ↻ (tab Todo) & hapus riwayat chat ditaruh di layar tabnya sendiri. */
val MainModel.inlineActions: Boolean get() = navStyle == NavStyle.Flat || navStyle == NavStyle.FlatFull

/**
 * Drawer gaya aplikasi Claude di Android: nama aplikasi di atas, daftar menu berbentuk pil (terpilih = latar aksen lembut,
 * ikon terisi), profil + ⚙ di bagian paling bawah. Latar sama dengan latar aplikasi, sudut kanan membulat.
 */
@Composable
private fun AppDrawer(model: MainModel, state: DrawerState, current: Tab, onSelect: (Tab) -> Unit, onSettings: () -> Unit) {
    val colors = MaterialTheme.colorScheme
    ModalDrawerSheet(
        drawerState = state,
        modifier = Modifier.width(304.dp),
        drawerShape = RoundedCornerShape(topEnd = 24.dp, bottomEnd = 24.dp),
        drawerContainerColor = colors.background,
    ) {
        Column(Modifier.fillMaxHeight()) {
            Text(
                "AI Todo",
                Modifier.padding(start = 28.dp, end = 16.dp, top = 20.dp, bottom = 20.dp),
                style = MaterialTheme.typography.headlineSmall,
                fontFamily = FontFamily.Serif,
                fontWeight = FontWeight.SemiBold,
            )
            Column(Modifier.padding(horizontal = 12.dp).selectableGroup()) {
                Tab.entries.forEach { t ->
                    val selected = t == current
                    NavigationDrawerItem(
                        label = { Text(t.label, fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal) },
                        icon = { Icon(if (selected) t.selectedIcon else t.icon, null) },
                        selected = selected,
                        onClick = { onSelect(t) },
                        shape = RoundedCornerShape(16.dp),
                        colors = NavigationDrawerItemDefaults.colors(
                            selectedContainerColor = colors.primaryContainer,
                            selectedIconColor = colors.primary,
                            selectedTextColor = colors.onPrimaryContainer,
                            unselectedContainerColor = androidx.compose.ui.graphics.Color.Transparent,
                            unselectedIconColor = colors.onSurfaceVariant,
                            unselectedTextColor = colors.onSurface,
                        ),
                    )
                }
            }
            Spacer(Modifier.weight(1f))
            HorizontalDivider(Modifier.padding(horizontal = 16.dp), color = colors.outlineVariant.copy(alpha = 0.5f))
            // Profil seperti kaki drawer Claude: avatar inisial + nama + server; ketuk (atau ⚙) = Pengaturan.
            val name = model.me?.user?.name?.takeIf { it.isNotBlank() } ?: model.prefs.username
            Row(
                Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 12.dp, vertical = 8.dp)
                    .clip(RoundedCornerShape(16.dp))
                    .clickable(onClickLabel = "Buka pengaturan", onClick = onSettings)
                    .padding(start = 12.dp, top = 8.dp, bottom = 8.dp, end = 4.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box(
                    Modifier.size(40.dp).clip(CircleShape).background(colors.primary),
                    contentAlignment = Alignment.Center,
                ) {
                    Text(
                        name.trim().firstOrNull()?.uppercase() ?: "?",
                        color = colors.onPrimary, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold,
                    )
                }
                Column(Modifier.weight(1f).padding(horizontal = 12.dp)) {
                    Text(name.ifBlank { "Akun" }, style = MaterialTheme.typography.bodyLarge, fontWeight = FontWeight.Medium,
                        maxLines = 1, overflow = TextOverflow.Ellipsis)
                    Text(model.prefs.server.removePrefix("https://"), style = MaterialTheme.typography.bodySmall,
                        color = colors.onSurfaceVariant, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
                Icon(Icons.Outlined.Settings, "Pengaturan", Modifier.padding(end = 8.dp), tint = colors.onSurfaceVariant)
            }
        }
    }
}

/** Menu di bawah (gaya menu "Bawah"): NavigationBar Material dengan ikon + label, terpilih = aksen. */
@Composable
private fun TabBar(current: Tab, onSelect: (Tab) -> Unit) {
    val colors = MaterialTheme.colorScheme
    NavigationBar(containerColor = colors.surfaceContainerLowest) {
        Tab.entries.forEach { t ->
            val selected = t == current
            NavigationBarItem(
                selected = selected,
                onClick = { onSelect(t) },
                icon = { Icon(if (selected) t.selectedIcon else t.icon, null) },
                label = { Text(t.label) },
                colors = NavigationBarItemDefaults.colors(
                    selectedIconColor = colors.primary,
                    selectedTextColor = colors.onSurface,
                    indicatorColor = colors.primaryContainer,
                    unselectedIconColor = colors.onSurfaceVariant,
                    unselectedTextColor = colors.onSurfaceVariant,
                ),
            )
        }
    }
}
