package com.kikiraihan.aitodo.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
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
import androidx.compose.material.icons.outlined.Settings
import androidx.compose.material.icons.outlined.CloudOff
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LargeTopAppBar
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
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp

/** icon = tidak terpilih (garis), selectedIcon = terpilih (terisi, aksen). */
enum class Tab(val label: String, val icon: ImageVector, val selectedIcon: ImageVector) {
    Chat("Asisten", Icons.AutoMirrored.Outlined.Chat, Icons.AutoMirrored.Filled.Chat),
    Todo("Todo", Icons.Outlined.CheckCircle, Icons.Filled.CheckCircle),
    Reminders("Pengingat", Icons.Outlined.Notifications, Icons.Filled.Notifications),
    Notes("Catatan", Icons.Outlined.Description, Icons.Filled.Description),
}

/**
 * Menu 4 tab di atas berupa segmented control ikon saja (mirip popover Mac & web HP), lalu judul besar
 * (nama tab); tombol utama = ikon bulat (＋). Tab Asisten: tombol hapus riwayat chat di header.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MainScreen(model: MainModel, openTab: Tab?, onOpened: () -> Unit) {
    var tab by remember { mutableIntStateOf(model.prefs.lastTab.coerceIn(0, Tab.entries.size - 1)) }
    var settings by remember { mutableStateOf(false) }
    var adding by remember { mutableStateOf(false) }
    var clearingChat by remember { mutableStateOf(false) }
    val snack = remember { SnackbarHostState() }

    LaunchedEffect(openTab) {
        if (openTab != null) {
            tab = openTab.ordinal
            onOpened()
        }
    }
    LaunchedEffect(tab) { model.prefs.lastTab = tab }
    LaunchedEffect(model.message) {
        model.message?.let {
            snack.showSnackbar(it)
            model.message = null
        }
    }

    if (settings) return SettingsScreen(model) { settings = false }

    val current = Tab.entries[tab]
    val scroll = TopAppBarDefaults.exitUntilCollapsedScrollBehavior()
    Scaffold(
        modifier = Modifier.nestedScroll(scroll.nestedScrollConnection),
        topBar = {
            // Menu tab di paling atas (gaya NSSegmentedControl di popover Mac), judul besar di bawahnya.
            Surface(color = MaterialTheme.colorScheme.surface) {
                Column(Modifier.windowInsetsPadding(TopAppBarDefaults.windowInsets)) {
                    TabSegments(current) { tab = it.ordinal }
                    LargeTopAppBar(
                        title = { Text(current.label) },
                        actions = {
                            if (!model.online) Icon(Icons.Outlined.CloudOff, "Offline")
                            if (current == Tab.Chat && model.chat.isNotEmpty()) {
                                IconButton(onClick = { clearingChat = true }) { Icon(Icons.Outlined.DeleteSweep, "Hapus riwayat chat") }
                            }
                            IconButton(onClick = { settings = true }) { Icon(Icons.Outlined.Settings, "Pengaturan") }
                        },
                        windowInsets = WindowInsets(0),
                        scrollBehavior = scroll,
                    )
                }
            }
        },
        floatingActionButton = {
            if (current == Tab.Todo || current == Tab.Reminders || current == Tab.Notes) {
                FloatingActionButton(onClick = { adding = true }) { Icon(Icons.Outlined.Add, "Tambah") }
            }
        },
        snackbarHost = { SnackbarHost(snack) },
    ) { pad ->
        val m = Modifier.padding(pad)
        when (current) {
            Tab.Chat -> ChatScreen(model, m)
            Tab.Todo -> TodoScreen(model, m, adding) { adding = false }
            Tab.Reminders -> RemindersScreen(model, m, adding) { adding = false }
            Tab.Notes -> NotesScreen(model, m, adding) { adding = false }
        }
    }
    if (clearingChat) {
        // Sama dengan Mac: semua pesan dihapus; kartu aksi yang menunggu ikut batal, yang sudah jalan tidak bisa di-undo lagi.
        AlertDialog(
            onDismissRequest = { clearingChat = false },
            title = { Text("Hapus riwayat chat?") },
            text = { Text("Semua pesan dengan asisten dihapus. Kartu aksi yang belum dikonfirmasi ikut batal, dan aksi yang sudah jalan tidak bisa di-undo lagi.") },
            confirmButton = { TextButton(onClick = { clearingChat = false; model.clearChat() }) { Text("Hapus", color = MaterialTheme.colorScheme.error) } },
            dismissButton = { TextButton(onClick = { clearingChat = false }) { Text("Batal") } },
        )
    }
}

/**
 * Segmented control gaya Apple, ikon saja: jalur abu-abu membulat, "tombol" terang dengan bayangan tipis
 * yang bergeser ke tab terpilih (satu-satunya animasi, menjawab ketukan). Ikon terpilih terisi & beraksen,
 * lainnya garis abu. Nama tab = label aksesibilitas (dan judul besar di bawahnya). Tinggi 44dp (area ketuk ≥40).
 */
@Composable
private fun TabSegments(current: Tab, onSelect: (Tab) -> Unit) {
    val colors = MaterialTheme.colorScheme
    val n = Tab.entries.size
    val pos by animateFloatAsState(current.ordinal.toFloat(), spring(dampingRatio = 0.8f, stiffness = Spring.StiffnessMediumLow), label = "segmen")
    BoxWithConstraints(
        Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 8.dp)
            .height(44.dp)
            .clip(RoundedCornerShape(12.dp))
            .background(colors.surfaceContainerHighest)
            .padding(3.dp),
    ) {
        val seg = maxWidth / n
        Box(
            Modifier
                .offset(x = seg * pos)
                .width(seg)
                .fillMaxHeight()
                .shadow(1.dp, RoundedCornerShape(9.dp))
                .clip(RoundedCornerShape(9.dp))
                .background(colors.surface),
        )
        Row(Modifier.fillMaxSize().selectableGroup()) {
            Tab.entries.forEach { t ->
                val selected = t == current
                Box(
                    Modifier
                        .weight(1f)
                        .fillMaxHeight()
                        .clip(RoundedCornerShape(9.dp))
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
