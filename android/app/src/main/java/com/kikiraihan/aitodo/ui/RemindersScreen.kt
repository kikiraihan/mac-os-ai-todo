package com.kikiraihan.aitodo.ui

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Notifications
import androidx.compose.material.icons.outlined.NotificationsPaused
import androidx.compose.material.icons.outlined.Snooze
import androidx.compose.material3.Button
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExposedDropdownMenuBox
import androidx.compose.material3.ExposedDropdownMenuDefaults
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.MenuAnchorType
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.kikiraihan.aitodo.Notifier
import com.kikiraihan.aitodo.Reminder
import org.json.JSONObject
import java.time.Instant
import java.time.LocalDateTime

@Composable
fun RemindersScreen(model: MainModel, modifier: Modifier, adding: Boolean, onAdded: () -> Unit) {
    var showDone by remember { mutableStateOf(false) }
    var query by remember { mutableStateOf("") }
    var editing by remember { mutableStateOf<Reminder?>(null) }
    var deleting by remember { mutableStateOf<Reminder?>(null) }
    // Ketuk baris = pratinjau dulu (juga yang selesai / dijeda); ubah lewat tombol Ubah di pratinjau / tekan lama.
    var previewing by remember { mutableStateOf<Long?>(null) }
    // Mode urutkan (tekan lama → Urutkan), hanya pengingat aktif & tidak saat mencari — sama dengan tab Todo.
    var sorting by remember { mutableStateOf(false) }
    val drag = remember { DragOrder() }
    val todoTitle = model.todos.associate { it.id to it.title }
    val todoList = model.todos.associate { it.id to it.list }
    val shown = model.reminders.filter { it.active != showDone }
        .filter { r -> TextSearch.matches(listOf(r.title, r.message, r.scheduleText, r.todoId?.let(todoTitle::get).orEmpty()), query) }
        .let { list ->
            // Selesai & jeda: yang terakhir selesai/dijeda paling atas (juga di dalam tiap kelompok).
            // Aktif: yang paling terakhir dibuat paling atas, yang paling lama paling bawah (kelompok Hari tetap urut tanggal).
            if (showDone) list.sortedWith(compareByDescending<Reminder> { it.updatedAt }.thenByDescending { it.id })
            else list.sortedByDescending { it.id }
        }
    // Hari = bunyi berikutnya (zona pengguna); di Selesai & jeda = hari selesai/dijeda (terbaru dulu). Kategori = kategori todo terkait.
    val order = model.groupOrders["reminder"].orEmpty()
    val groups = if (showDone) sections(shown, model.reminderGroup, model.zone, day = { r -> Dates.localDay(r.updatedAt, model.zone) },
        category = { r -> r.todoId?.let(todoList::get).orEmpty() }, noDay = "Tanpa tanggal", newestFirst = true, order = order)
    else sections(shown, model.reminderGroup, model.zone,
        day = { r -> r.nextFireAt.takeIf { it.isNotBlank() }?.let { runCatching { Instant.parse(it).atZone(model.zone).toLocalDate().toString() }.getOrNull() }.orEmpty() },
        category = { r -> r.todoId?.let(todoList::get).orEmpty() }, noDay = "Tanpa jadwal", order = order)
        // Urutan manual di dalam tiap kelompok; pengingat tanpa urutan tetap di posisi bawaannya (bunyi berikutnya).
        .map { s -> drag.arrange(s.copy(items = GroupOrder.apply(s.items, model.itemOrders["reminder"].orEmpty()) { it.id })) { it.id } }
    val canSort = !showDone && query.isBlank()
    val sortMode = sorting && canSort
    val keep = model.reminders.map { it.id }.toSet()

    // "Lihat" dari kartu aksi chat: pilih Aktif / Selesai & jeda sesuai pengingatnya lalu buka pratinjaunya.
    LaunchedEffect(model.reveal) {
        val rv = model.reveal?.takeIf { it.kind == "reminder" } ?: return@LaunchedEffect
        model.reveal = null
        val r = model.reminders.firstOrNull { it.id == rv.id } ?: return@LaunchedEffect
        showDone = !r.active
        query = ""
        sorting = false
        previewing = r.id
    }

    Column(modifier.fillMaxSize()) {
        SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 4.dp)) {
            SegmentedButton(!showDone, { showDone = false }, SegmentedButtonDefaults.itemShape(0, 2)) { Text("Aktif") }
            SegmentedButton(showDone, { showDone = true }, SegmentedButtonDefaults.itemShape(1, 2)) { Text("Selesai & jeda") }
        }
        SearchField(query, { query = it }, "Cari pengingat")
        if (!model.loaded) return@Column Empty("Memuat…")
        if (shown.isEmpty()) return@Column Empty(if (query.isNotBlank()) "Tidak ada pengingat yang cocok dengan “${query.trim()}”." else if (showDone) "Tidak ada." else "Belum ada pengingat. Ketuk ＋, minta asisten, atau AI lain lewat MCP.")
        if (sortMode) SortBar { sorting = false }
        LazyColumn(Modifier.fillMaxSize()) {
            sectioned(groups, key = { it.id }, folding = model.folding("reminder", searching = query.isNotBlank()),
                reorder = model.groupReorder("reminder", model.reminderGroup, groups, todoList.values, searching = query.isNotBlank()),
                itemModifier = { if (sortMode) drag.modifier(it.id) else Modifier }) { r ->
                if (sortMode) {
                    val s = groups.first { g -> g.items.any { it.id == r.id } }
                    ReminderRow(model, r, r.todoId?.let(todoTitle::get), { previewing = r.id }, { editing = r }, {},
                        sort = model.rowSort("reminder", s.key, s.items.map { it.id }, r.id, keep, drag))
                    return@sectioned
                }
                SwipeRow(
                    start = if (r.active) SwipeAction("Tunda 10 mnt", Icons.Outlined.Snooze, OkGreen) {
                        model.act("Ditunda 10 menit") { it.snooze(r.id, 10) }
                    } else null,
                    end = SwipeAction("Hapus", DeleteIcon, DangerRed) { deleting = r },
                    enabled = model.swipeRowsOn("reminder"),
                ) {
                    ReminderRow(model, r, r.todoId?.let(todoTitle::get), { previewing = r.id }, { editing = r }, { deleting = r },
                        onSort = if (canSort) { { sorting = true } } else null)
                }
            }
        }
    }
    if (adding) ReminderSheet(model, null) { onAdded() }
    editing?.let { r -> ReminderSheet(model, r) { editing = null } }
    previewing?.let { id -> model.reminders.firstOrNull { it.id == id } }?.let { r ->
        ReminderPreview(model, r, r.todoId?.let(todoTitle::get), onClose = { previewing = null }, onEdit = { previewing = null; editing = r })
    }
    deleting?.let { r -> ConfirmDelete("pengingat “${r.title}”", { deleting = null }) { model.act("Pengingat dihapus") { it.deleteReminder(r.id) } } }
}

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun ReminderRow(
    model: MainModel, r: Reminder, todoTitle: String?, onOpen: () -> Unit, onEdit: () -> Unit, onDelete: () -> Unit,
    onSort: (() -> Unit)? = null, sort: RowSort? = null,
) {
    var menu by remember { mutableStateOf(false) }
    Row(
        Modifier.fillMaxWidth().combinedClickable(onClick = onOpen, onLongClick = { menu = true })
            .padding(start = if (sort != null) 0.dp else 16.dp, end = 16.dp, top = 10.dp, bottom = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(if (sort != null) 0.dp else 12.dp),
    ) {
        // Mode urutkan: ikon lonceng diganti pegangan ≡ (seret di dalam kelompoknya).
        if (sort != null) DragHandle(r.title, sort)
        else Icon(if (r.active) Icons.Outlined.Notifications else Icons.Outlined.NotificationsPaused, null,
            tint = if (r.active) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant)
        Column(Modifier.weight(1f)) {
            Text(r.title)
            val next = if (r.nextFireAt.isNotBlank()) Dates.stamp(r.nextFireAt, model.zone) else ""
            Text(listOf(r.scheduleText, next.ifBlank { null }?.let { "berikutnya $it" }).filterNotNull().filter { it.isNotBlank() }.joinToString(" · "),
                style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            todoTitle?.let { Text("Todo: $it", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant) }
        }
        Box {
            DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
                // Mode urutkan: tekan lama = jalan lain selain seret ≡.
                if (sort != null) return@DropdownMenu SortMenuItems(sort) { menu = false }
                if (r.active) DropdownMenuItem(text = { Text("Tunda 10 mnt") }, onClick = { menu = false; model.act("Ditunda") { it.snooze(r.id, 10) } })
                DropdownMenuItem(text = { Text(if (r.active) "Jeda" else "Lanjutkan") }, onClick = {
                    menu = false
                    model.act(if (r.active) "Dijeda" else "Dilanjutkan") { it.updateReminder(r.id, JSONObject().put("active", !r.active)) }
                })
                DropdownMenuItem(text = { Text("Ubah…") }, onClick = { menu = false; onEdit() })
                onSort?.let { DropdownMenuItem(text = { Text("Urutkan") }, onClick = { menu = false; it() }) }
                DropdownMenuItem(text = { Text("Hapus…", color = MaterialTheme.colorScheme.error) }, onClick = { menu = false; onDelete() })
            }
        }
    }
}

/** Pratinjau pengingat: judul, jadwal · berikutnya, todo terkait, pesan lengkap + Salin / Jeda (Lanjutkan) / Ubah. */
@Composable
private fun ReminderPreview(model: MainModel, r: Reminder, todoTitle: String?, onClose: () -> Unit, onEdit: () -> Unit) {
    val ctx = LocalContext.current
    val next = if (r.active && r.nextFireAt.isNotBlank()) Dates.stamp(r.nextFireAt, model.zone) else ""
    val meta = listOfNotNull(
        if (r.active) null else "Selesai / dijeda",
        r.scheduleText.ifBlank { null },
        next.ifBlank { null }?.let { "berikutnya $it" },
        todoTitle?.let { "Todo: $it" },
    ).joinToString(" · ")
    PreviewSheet(r.title, meta, r.message, onClose, done = !r.active) {
        TextButton(onClick = {
            Notifier.copy(ctx, r.copyText())
            model.say(if (r.message.isBlank()) "Judul disalin" else "Judul & pesan disalin")
        }) { Text("Salin") }
        Box(Modifier.weight(1f))
        OutlinedButton(onClick = {
            model.act(if (r.active) "Dijeda" else "Dilanjutkan") { it.updateReminder(r.id, JSONObject().put("active", !r.active)) }
            onClose()
        }) { Text(if (r.active) "Jeda" else "Lanjutkan") }
        Button(onClick = onEdit) { Text("Ubah") }
    }
}

/** Tambah / ubah pengingat: Kapan (Hari ini / Besok / Lusa / Tiap hari / tanggal) + jam lewat picker; Todo terkait opsional. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ReminderSheet(model: MainModel, r: Reminder?, onClose: () -> Unit) {
    val zone = model.zone
    val today = Dates.today(zone)
    val next = r?.nextFireAt?.takeIf { it.isNotBlank() }?.let { runCatching { Instant.parse(it).atZone(zone).toLocalDateTime() }.getOrNull() }
    val start = next ?: LocalDateTime.now(zone).plusHours(1).withMinute(0)
    var title by remember { mutableStateOf(r?.title ?: "") }
    var message by remember { mutableStateOf(r?.message ?: "") }
    var daily by remember { mutableStateOf(r?.scheduleKind == "daily") }
    var date by remember { mutableStateOf(start.toLocalDate().toString()) }
    var time by remember { mutableStateOf("%02d:%02d".format(start.hour, start.minute)) }
    var todoId by remember { mutableStateOf(r?.todoId ?: 0L) }
    // Jadwal berulang lain (mingguan, dsb. dari asisten) tidak diubah kecuali pengguna memilih waktu baru.
    var scheduleTouched by remember { mutableStateOf(r == null || r.scheduleKind == "once" || r.scheduleKind == "daily") }
    var pickDate by remember { mutableStateOf(false) }
    var pickTime by remember { mutableStateOf(false) }
    var todoMenu by remember { mutableStateOf(false) }
    val openTodos = model.todos.filter { it.status == "open" || it.id == todoId }

    ModalBottomSheet(onDismissRequest = onClose, sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)) {
        Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text(if (r == null) "Pengingat baru" else "Ubah pengingat", style = MaterialTheme.typography.titleLarge)
            OutlinedTextField(title, { title = it }, Modifier.fillMaxWidth(), label = { Text("Judul") }, singleLine = true,
                placeholder = { Text(openTodos.firstOrNull { it.id == todoId }?.title ?: "") })
            OutlinedTextField(message, { message = it }, Modifier.fillMaxWidth(), label = { Text("Pesan (opsional)") }, maxLines = 3)
            if (!scheduleTouched && r != null) {
                Text("Jadwal: ${r.scheduleText}", color = MaterialTheme.colorScheme.onSurfaceVariant)
                TextButton(onClick = { scheduleTouched = true }) { Text("Ganti jadwal") }
            } else {
                Text("Kapan", style = MaterialTheme.typography.labelLarge)
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    listOf(today to "Hari ini", today.plusDays(1) to "Besok", today.plusDays(2) to "Lusa").forEach { (d, l) ->
                        FilterChip(selected = !daily && date == d.toString(), onClick = { daily = false; date = d.toString() }, label = { Text(l) })
                    }
                    FilterChip(selected = daily, onClick = { daily = true }, label = { Text("Tiap hari") })
                }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    if (!daily) OutlinedButton(onClick = { pickDate = true }) { Text(Dates.friendlyDate(date, zone)) }
                    OutlinedButton(onClick = { pickTime = true }) { Text(time) }
                }
            }
            ExposedDropdownMenuBox(expanded = todoMenu, onExpandedChange = { todoMenu = it }) {
                OutlinedTextField(
                    value = openTodos.firstOrNull { it.id == todoId }?.title ?: "Tidak ada",
                    onValueChange = {}, readOnly = true, label = { Text("Todo terkait") },
                    trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(todoMenu) },
                    modifier = Modifier.fillMaxWidth().menuAnchor(MenuAnchorType.PrimaryNotEditable),
                )
                ExposedDropdownMenu(expanded = todoMenu, onDismissRequest = { todoMenu = false }) {
                    DropdownMenuItem(text = { Text("Tidak ada") }, onClick = { todoId = 0; todoMenu = false })
                    openTodos.forEach { t ->
                        DropdownMenuItem(text = { Text(t.title) }, onClick = {
                            todoId = t.id
                            todoMenu = false
                            // Todo berjam: kapan & jam menyesuaikan todo itu (seperti di Mac).
                            if (r == null && t.dueDate.isNotBlank()) {
                                date = t.dueDate
                                if (t.dueTime.isNotBlank()) time = t.dueTime
                                daily = false
                            }
                        })
                    }
                }
            }
            Row(Modifier.fillMaxWidth().padding(bottom = 24.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Box(Modifier.weight(1f))
                TextButton(onClick = onClose) { Text("Batal") }
                val effectiveTitle = title.trim().ifBlank { openTodos.firstOrNull { it.id == todoId }?.title ?: "" }
                Button(enabled = effectiveTitle.isNotBlank(), onClick = {
                    val body = JSONObject().put("title", effectiveTitle).put("message", message.trim()).put("todoId", todoId)
                    if (scheduleTouched) {
                        body.put("schedule", if (daily) JSONObject().put("kind", "daily").put("time", time)
                        else JSONObject().put("kind", "once").put("at", "${date}T$time"))
                    }
                    if (r == null) model.act("Pengingat dibuat") { it.createReminder(body) }
                    else model.act("Pengingat disimpan") { it.updateReminder(r.id, body) }
                    onClose()
                }) { Text("Simpan") }
            }
        }
    }
    if (pickDate) DateDialog(date, { pickDate = false }) { date = it }
    if (pickTime) TimeDialog(time, { pickTime = false }) { time = it }
}
