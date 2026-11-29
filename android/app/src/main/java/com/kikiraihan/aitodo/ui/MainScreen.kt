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
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.Chat
import androidx.compose.material.icons.outlined.Add
import androidx.compose.material.icons.outlined.CheckCircle
import androidx.compose.material.icons.outlined.ContentPaste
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
import androidx.compose.animation.animateColorAsState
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
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

enum class Tab(val label: String, val icon: ImageVector) {
    Chat("Asisten", Icons.AutoMirrored.Outlined.Chat),
    Todo("Todo", Icons.Outlined.CheckCircle),
    Reminders("Pengingat", Icons.Outlined.Notifications),
    Notes("Catatan", Icons.Outlined.Description),
    Clips("Kiriman", Icons.Outlined.ContentPaste),
}

/**
 * Menu 5 tab di atas berupa segmented control (mirip popover Mac & web HP), lalu judul besar;
 * tombol utama = ikon bulat (＋).
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MainScreen(model: MainModel, openTab: Tab?, openClip: Long, onOpened: () -> Unit) {
    var tab by remember { mutableIntStateOf(model.prefs.lastTab.coerceIn(0, Tab.entries.size - 1)) }
    var settings by remember { mutableStateOf(false) }
    var adding by remember { mutableStateOf(false) }
    var focusClip by remember { mutableStateOf(0L) }
    val snack = remember { SnackbarHostState() }

    LaunchedEffect(openTab, openClip) {
        if (openTab != null) {
            tab = openTab.ordinal
            focusClip = openClip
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
            Tab.Clips -> ClipsScreen(model, m, focusClip) { focusClip = 0 }
        }
    }
}

/**
 * Segmented control gaya Apple: jalur abu-abu membulat, segmen terpilih = "tombol" terang dengan bayangan tipis.
 * Tinggi 40dp (area ketuk ≥40), label satu baris.
 */
@Composable
private fun TabSegments(current: Tab, onSelect: (Tab) -> Unit) {
    val colors = MaterialTheme.colorScheme
    Row(
        Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 8.dp)
            .height(40.dp)
            .clip(RoundedCornerShape(10.dp))
            .background(colors.surfaceVariant)
            .padding(2.dp)
            .selectableGroup(),
    ) {
        Tab.entries.forEach { t ->
            val selected = t == current
            val thumb by animateColorAsState(if (selected) colors.surface else Color.Transparent, label = "segmen")
            Box(
                Modifier
                    .weight(1f)
                    .fillMaxHeight()
                    .shadow(if (selected) 1.dp else 0.dp, RoundedCornerShape(8.dp))
                    .clip(RoundedCornerShape(8.dp))
                    .background(thumb)
                    .selectable(selected = selected, role = Role.Tab, onClick = { onSelect(t) }),
                contentAlignment = Alignment.Center,
            ) {
                Text(
                    t.label,
                    fontSize = 13.sp,
                    fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Medium,
                    color = if (selected) colors.onSurface else colors.onSurfaceVariant,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
    }
}
