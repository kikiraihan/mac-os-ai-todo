package com.kikiraihan.aitodo.ui

import android.Manifest
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.PowerManager
import android.provider.Settings
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.material3.FilterChip
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material.icons.outlined.Close
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.IconButton
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.material3.Button
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExposedDropdownMenuBox
import androidx.compose.material3.ExposedDropdownMenuDefaults
import androidx.compose.material3.MenuAnchorType
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.CenterAlignedTopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.kikiraihan.aitodo.BuildConfig
import com.kikiraihan.aitodo.Notifier
import com.kikiraihan.aitodo.Push
import com.kikiraihan.aitodo.SyncService
import com.kikiraihan.aitodo.Updater
import com.kikiraihan.aitodo.WaGroup
import com.kikiraihan.aitodo.WhatsAppPrefs
import kotlinx.coroutines.launch

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SettingsScreen(model: MainModel, onBack: () -> Unit) {
    BackHandler(onBack = onBack)
    val ctx = LocalContext.current
    val scope = rememberCoroutineScope()
    var refreshTick by remember { mutableIntStateOf(0) }
    var bg by remember { mutableStateOf(model.prefs.backgroundSync) }
    var updateText by remember { mutableStateOf<String?>(null) }
    var updating by remember { mutableStateOf(false) }
    val askNotif = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) {
        refreshTick++
        scope.launch { Push.setup(ctx.applicationContext) }
    }
    refreshTick.let { } // dibaca supaya status izin dihitung ulang setelah dialog izin
    val notifOk = Notifier.allowed(ctx)
    val fcm = Push.usingFcm(ctx)
    val pm = ctx.getSystemService(PowerManager::class.java)
    val batteryFree = pm.isIgnoringBatteryOptimizations(ctx.packageName)

    // Gaya Muse: tombol kembali bulat, judul di tengah, tiap bagian = judul kecil abu + kartu putih.
    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        topBar = {
            CenterAlignedTopAppBar(
                title = { Text("Pengaturan", style = MaterialTheme.typography.titleMedium) },
                navigationIcon = { RoundIconButton(Icons.AutoMirrored.Outlined.ArrowBack, "Kembali", onBack) },
                colors = TopAppBarDefaults.centerAlignedTopAppBarColors(containerColor = MaterialTheme.colorScheme.background),
            )
        },
    ) { pad ->
        Column(Modifier.padding(pad).fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(20.dp)) {
            GroupCard("Akun") {
                Text(model.me?.user?.name ?: model.prefs.username, style = MaterialTheme.typography.bodyLarge)
                Text(model.prefs.server.removePrefix("https://"), color = MaterialTheme.colorScheme.onSurfaceVariant)
            }

            GroupCard("Notifikasi") {
                if (!notifOk) {
                    Text("Notifikasi belum diizinkan — pengingat & tenggat tidak akan muncul.", color = MaterialTheme.colorScheme.error)
                    Button(onClick = { if (Build.VERSION.SDK_INT >= 33) askNotif.launch(Manifest.permission.POST_NOTIFICATIONS) }) { Text("Izinkan notifikasi") }
                } else {
                    Text(
                        if (fcm) "Lewat Firebase Cloud Messaging (hemat baterai). Isi notifikasi diambil langsung dari server kamu, tidak lewat Google."
                        else "Lewat koneksi langsung ke server (server belum memasang FCM, atau HP tanpa Google Play). Ada notifikasi tetap “Terhubung ke server”.",
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    if (!fcm) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Text("Koneksi latar", Modifier.weight(1f))
                            Switch(bg, {
                                bg = it
                                model.prefs.backgroundSync = it
                                if (it) SyncService.start(ctx) else SyncService.stop(ctx)
                            })
                        }
                        if (!batteryFree) {
                            Text("Supaya koneksi tidak diputus Android saat HP diam, izinkan AI Todo berjalan tanpa pembatasan baterai.",
                                style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            OutlinedButton(onClick = {
                                ctx.startActivity(Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, Uri.parse("package:${ctx.packageName}")))
                            }) { Text("Izinkan berjalan di latar") }
                        }
                    }
                    OutlinedButton(onClick = {
                        ctx.startActivity(Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE, ctx.packageName))
                    }) { Text("Atur jenis notifikasi…") }
                }
                Text("Jam ringkasan pagi, tenggat, dan sembunyikan isi notifikasi diatur di web → Pengaturan (berlaku untuk semua perangkat).",
                    style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }

            model.me?.whatsapp?.let { w -> GroupCard("WhatsApp") { WhatsAppSettings(model, w) } }

            model.me?.meegle?.let { m -> GroupCard("Integrasi Meegle") { MeegleSettings(model, m) } }

            GroupCard("Tampilan") {
                NavStylePicker(model.navStyle, model::chooseNavStyle)
                if (model.navStyle == NavStyle.Flat || model.navStyle == NavStyle.FlatFull) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Column(Modifier.weight(1f)) {
                            Text("Nama tab di menu")
                            Text("Mati = ikon saja. Diingat per gaya (Datar / Penuh).",
                                style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                        Switch(model.navLabels, model::chooseNavLabels)
                    }
                }
                Text("Kelompokkan daftar menurut hari atau kategori. Bawaan: tanpa kelompok.",
                    style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                GroupingPicker("Todo", model.todoGroup, model::chooseTodoGroup)
                GroupingPicker("Pengingat", model.reminderGroup, model::chooseReminderGroup)
                GroupingPicker("Catatan", model.noteGroup, model::chooseNoteGroup)
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Column(Modifier.weight(1f)) {
                        Text("Kelompok bisa dilipat")
                        Text("Ketuk judul kelompok untuk buka/tutup (Todo, Pengingat, Catatan).",
                            style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    Switch(model.collapsibleGroups, model::chooseCollapsibleGroups)
                }
                // Geser baris untuk aksi, per tab. Mati = aksi lewat ketuk (pratinjau) / tekan lama saja.
                Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Text("Geser baris untuk aksi", style = MaterialTheme.typography.labelLarge)
                    Text("Kanan = selesai / tunda / sematkan, kiri = hapus. Mati = aksi lewat ketuk atau tekan lama saja.",
                        style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    listOf("todo" to "Todo", "reminder" to "Pengingat", "note" to "Catatan").forEach { (tab, label) ->
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Text(label, Modifier.weight(1f))
                            Switch(model.swipeRowsOn(tab), { model.chooseSwipeRows(tab, it) })
                        }
                    }
                }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Column(Modifier.weight(1f)) {
                        Text("Geser untuk pindah tab")
                        Text("Geser kiri/kanan di latar halaman untuk pindah tab. Geser di baris tetap untuk aksi baris.",
                            style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    Switch(model.swipeTabs, model::chooseSwipeTabs)
                }
                if (model.swipeTabs) {
                    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Text("Jarak geser", style = MaterialTheme.typography.labelLarge)
                        SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
                            SwipeReach.entries.forEachIndexed { i, r ->
                                SegmentedButton(model.swipeReach == r, { model.chooseSwipeReach(r) },
                                    SegmentedButtonDefaults.itemShape(i, SwipeReach.entries.size), icon = {}) { Text(r.label) }
                            }
                        }
                        Text("Seberapa jauh halaman digeser sebelum pindah tab (kibasan cepat selalu cukup).",
                            style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Column(Modifier.weight(1f)) {
                        Text("Tombol ↻ di tab Todo")
                        Text("Muat ulang semua data dari server sekarang.",
                            style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    Switch(model.showRefresh, model::chooseShowRefresh)
                }
            }

            GroupCard("Asisten") { ModelPicker(model) }

            GroupCard("Pembaruan aplikasi") {
                Text("Versi ${BuildConfig.VERSION_NAME}", color = MaterialTheme.colorScheme.onSurfaceVariant)
                updateText?.let { Text(it) }
                OutlinedButton(enabled = !updating, onClick = {
                    updating = true
                    scope.launch {
                        updateText = Updater.checkAndInstall(ctx, model.prefs.api()) { updateText = it }
                        updating = false
                    }
                }) { Text(if (updating) "Memeriksa…" else "Periksa pembaruan") }
            }

            GroupCard(null) {
                TextButton(onClick = { model.logout(); onBack() }, Modifier.fillMaxWidth()) { Text("Keluar", color = MaterialTheme.colorScheme.error) }
            }
        }
    }
}

/**
 * Gaya menu tab: Hamburger (bawaan, seperti aplikasi Claude) | Atas | Datar (gaya web) | Bawah.
 * 4 pilihan tidak muat di segmented control (label "Hamburger" terpotong) → chip selebar labelnya, turun baris bila sempit.
 */
@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun NavStylePicker(value: NavStyle, onPick: (NavStyle) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text("Menu", style = MaterialTheme.typography.labelLarge)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            NavStyle.entries.forEach { s ->
                FilterChip(selected = value == s, onClick = { onPick(s) }, label = { Text(s.label) })
            }
        }
        Text("Hamburger: menu & pengaturan di laci samping (≡). Atas: ikon tab di atas. Datar: bar tab di atas seperti " +
            "web. Penuh: bar yang sama selebar layar tanpa margin. Bawah: tab di bawah layar.",
            style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

/** Pilihan 3 opsi = segmented control (Tanpa | Hari | Kategori). */
@Composable
private fun GroupingPicker(label: String, value: Grouping, onPick: (Grouping) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(label, style = MaterialTheme.typography.labelLarge)
        SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
            val opts = listOf(Grouping.None to "Tanpa", Grouping.Day to "Hari", Grouping.Category to "Kategori")
            opts.forEachIndexed { i, (g, l) ->
                SegmentedButton(value == g, { onPick(g) }, SegmentedButtonDefaults.itemShape(i, opts.size), icon = {}) { Text(l) }
            }
        }
    }
}

/** Model AI bawaan untuk chat (disimpan di server, sama dengan Mac & web). 0 = ikuti bawaan server. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun ModelPicker(model: MainModel) {
    val ai = model.me?.ai
    if (ai == null || !ai.enabled || ai.models.isEmpty()) {
        Text("Asisten belum diatur di server.", color = MaterialTheme.colorScheme.onSurfaceVariant)
        return
    }
    val chosen = model.me?.defaultModelId ?: 0
    val serverDefault = "Bawaan server" + if (ai.defaultModelLabel.isNotBlank()) " (${ai.defaultModelLabel})" else ""
    var open by remember { mutableStateOf(false) }
    ExposedDropdownMenuBox(expanded = open, onExpandedChange = { open = it }) {
        OutlinedTextField(
            value = ai.models.firstOrNull { it.id == chosen }?.label ?: serverDefault,
            onValueChange = {}, readOnly = true, label = { Text("Model AI untuk chat") },
            trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(open) },
            modifier = Modifier.fillMaxWidth().menuAnchor(MenuAnchorType.PrimaryNotEditable),
        )
        ExposedDropdownMenu(expanded = open, onDismissRequest = { open = false }) {
            DropdownMenuItem(text = { Text(serverDefault) }, onClick = { open = false; if (chosen != 0L) model.setDefaultModel(0) })
            ai.models.forEach { m ->
                DropdownMenuItem(text = { Text(m.label + if (m.free) " · gratis" else "") }, onClick = {
                    open = false
                    if (m.id != chosen) model.setDefaultModel(m.id)
                })
            }
        }
    }
}

/**
 * Pengaturan WhatsApp (sama dengan web → Pengaturan → WhatsApp): beberapa nomor tujuan, jam pesan rutin pagi
 * (todo belum selesai) & malam (review), pengingat ikut dikirim. Jam lewat [TimeDialog]; "Mati" = kosong.
 * Grup tujuan (maks. [WhatsAppPrefs.MAX_GROUPS]) ditambah dengan menempel tautan undangan grup — nomor pengirim AI Todo
 * ikut bergabung; ada panduan singkat "Cara menambah grup". Isi todo di grup bawaannya disembunyikan.
 */
@Composable
private fun WhatsAppSettings(model: MainModel, saved: WhatsAppPrefs) {
    val c = MaterialTheme.colorScheme
    // Kunci = versi tersimpan: setelah Simpan, isian diisi ulang dari server (nomor sudah dirapikan).
    var numbers by remember(saved) { mutableStateOf(saved.numbers.map { "+$it" }.ifEmpty { listOf("") }) }
    var morning by remember(saved) { mutableStateOf(saved.morning) }
    var evening by remember(saved) { mutableStateOf(saved.evening) }
    var reminders by remember(saved) { mutableStateOf(saved.reminders) }
    var groupContent by remember(saved) { mutableStateOf(saved.groupContent) }
    var link by remember(saved) { mutableStateOf("") }
    var guide by remember { mutableStateOf(false) }
    var removing by remember { mutableStateOf<WaGroup?>(null) }
    val hasTarget = saved.numbers.isNotEmpty() || (saved.groupsEnabled && saved.groups.isNotEmpty())
    var picking by remember { mutableStateOf<String?>(null) } // "pagi" | "malam"

    Text("Pesan rutin & pengingat dikirim ke nomor di bawah, berisi judul todo & tautan ke AI Todo.",
        style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant)
    numbers.forEachIndexed { i, n ->
        Row(verticalAlignment = Alignment.CenterVertically) {
            OutlinedTextField(n, { v -> numbers = numbers.toMutableList().also { it[i] = v } }, Modifier.weight(1f),
                label = { Text("Nomor WhatsApp ${i + 1}") }, placeholder = { Text("0812 3456 7890") }, singleLine = true,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone))
            if (numbers.size > 1 || n.isNotEmpty()) {
                IconButton(onClick = { numbers = if (numbers.size > 1) numbers.filterIndexed { j, _ -> j != i } else listOf("") }) {
                    Icon(Icons.Outlined.Close, "Hapus nomor ${i + 1}")
                }
            }
        }
    }
    if (numbers.size < WhatsAppPrefs.MAX_NUMBERS) {
        TextButton(onClick = { numbers = numbers + "" }) { Text("＋ Tambah nomor") }
    }
    if (saved.groupsEnabled) {
        Text("Grup (opsional, maks. ${WhatsAppPrefs.MAX_GROUPS})", style = MaterialTheme.typography.titleSmall)
        saved.groups.forEach { g ->
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(g.name.ifBlank { "Grup tanpa nama" }, Modifier.weight(1f))
                IconButton(onClick = { removing = g }) { Icon(Icons.Outlined.Close, "Hapus grup ${g.name}") }
            }
        }
        if (saved.groups.size < WhatsAppPrefs.MAX_GROUPS) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(link, { link = it }, Modifier.weight(1f), label = { Text("Tautan undangan grup") },
                    placeholder = { Text("https://chat.whatsapp.com/…") }, singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri))
                OutlinedButton(onClick = { model.joinWhatsAppGroup(link.trim()) }, enabled = link.isNotBlank()) { Text("Tambah") }
            }
        }
        TextButton(onClick = { guide = !guide }) { Text(if (guide) "Tutup panduan" else "Cara menambah grup") }
        if (guide) {
            Text(
                "1. Buka grupnya di WhatsApp → ketuk nama grup → Undang lewat tautan → Salin tautan. Biasanya hanya admin grup yang bisa.\n" +
                    "2. Tempel tautannya di atas lalu ketuk Tambah. Nomor pengirim AI Todo otomatis bergabung ke grup (anggota melihat " +
                    "pemberitahuan \"bergabung menggunakan tautan undangan\").\n" +
                    "3. Ketuk Kirim tes untuk mencoba.\n\n" +
                    "Berhenti: ketuk × di grup. Nomor pengirim tetap di grup sampai dikeluarkan admin grup (info grup → nomor itu → Keluarkan).",
                style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant,
            )
        }
        if (saved.groups.isNotEmpty()) {
            Text("Pesan ke grup terbaca semua anggota grup. Bawaannya hanya jumlah todo & tautan, tanpa judul.",
                style = MaterialTheme.typography.bodySmall, color = c.error)
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text("Tampilkan judul todo & pengingat di grup", Modifier.weight(1f))
                Switch(groupContent, { groupContent = it })
            }
        }
    }
    WaTimeRow("Pesan pagi", "todo belum selesai", morning, onPick = { picking = "pagi" }, onOff = { morning = "" })
    WaTimeRow("Pesan malam", "review hari ini", evening, onPick = { picking = "malam" }, onOff = { evening = "" })
    Row(verticalAlignment = Alignment.CenterVertically) {
        Text("Kirim juga setiap pengingat", Modifier.weight(1f))
        Switch(reminders, { reminders = it })
    }
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        OutlinedButton(onClick = model::testWhatsApp, enabled = hasTarget) { Text("Kirim tes") }
        Button(onClick = {
            model.saveWhatsApp(WhatsAppPrefs(numbers.map { it.trim() }.filter { it.isNotEmpty() }, morning, evening, reminders,
                saved.groups, groupContent, saved.groupsEnabled))
        }) {
            Text("Simpan")
        }
    }
    removing?.let { g -> ConfirmDelete("grup “${g.name.ifBlank { "tanpa nama" }}” dari tujuan", { removing = null }) { model.removeWhatsAppGroup(saved, g) } }
    picking?.let { which ->
        TimeDialog(if (which == "pagi") morning.ifBlank { "09:00" } else evening.ifBlank { "21:00" }, { picking = null }) {
            if (which == "pagi") morning = it else evening = it
        }
    }
}

/** Satu baris jam pesan rutin: label + tombol jam (membuka picker) + "Matikan". */
@Composable
private fun WaTimeRow(label: String, hint: String, time: String, onPick: () -> Unit, onOff: () -> Unit) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Column(Modifier.weight(1f)) {
            Text(label)
            Text(hint, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        if (time.isNotBlank()) TextButton(onClick = onOff) { Text("Matikan") }
        OutlinedButton(onClick = onPick) { Text(time.ifBlank { "Mati" }) }
    }
}
