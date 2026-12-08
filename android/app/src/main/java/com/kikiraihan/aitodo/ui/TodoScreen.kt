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
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Refresh
import androidx.compose.material.icons.outlined.CheckCircle
import androidx.compose.material.icons.outlined.DragHandle
import androidx.compose.material.icons.outlined.Edit
import androidx.compose.material.icons.outlined.Notifications
import androidx.compose.material.icons.outlined.RadioButtonUnchecked
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.Button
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
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.kikiraihan.aitodo.Notifier
import com.kikiraihan.aitodo.Todo
import org.json.JSONObject

@Composable
fun TodoScreen(model: MainModel, modifier: Modifier, adding: Boolean, onAdded: () -> Unit) {
    var filter by remember { mutableStateOf(model.prefs.todoFilter) }
    var query by remember { mutableStateOf("") }
    var editing by remember { mutableStateOf<Todo?>(null) }
    var deleting by remember { mutableStateOf<Todo?>(null) }
    // Ketuk baris = pratinjau dulu (juga todo selesai); ubah lewat tombol Ubah di pratinjau / tekan lama.
    var previewing by remember { mutableStateOf<Long?>(null) }
    // Mode urutkan (tekan lama → Urutkan): ○ jadi pegangan ≡, geser dimatikan. Tidak di filter Selesai / saat mencari.
    var sorting by remember { mutableStateOf(false) }
    val drag = remember { DragOrder() }
    val ctx = LocalContext.current
    val today = Dates.today(model.zone).toString()
    val withReminder = model.reminders.filter { it.active && it.todoId != null }.mapNotNull { it.todoId }.toSet()

    val showingDone = filter == "done"
    val matched = when (filter) {
        "today" -> model.todos.filter { !it.done && it.status == "open" && it.dueDate.isNotBlank() && it.dueDate <= today }
        "done" -> model.todos.filter { it.done }
        else -> model.todos.filter { it.status == "open" }
    }.filter { TextSearch.matches(listOf(it.title, it.notes, it.list), query) }
    // Selesai: yang terakhir diselesaikan paling atas (juga di dalam tiap kelompok); lainnya menurut tenggat.
    // Lainnya sekarang: yang paling terakhir dibuat paling atas, yang paling lama paling bawah (kelompok Hari tetap urut tanggal).
    val shown = if (showingDone) matched.sortedWith(compareByDescending<Todo> { it.completedAt }.thenByDescending { it.id })
    else matched.sortedByDescending { it.id }
    // Kelompok Hari di filter Selesai = hari diselesaikan (terbaru dulu), bukan tenggat.
    // Urutan kelompok kategori buatan pengguna (tekan lama judul kelompok), sama untuk semua filter.
    val order = model.groupOrders["todo"].orEmpty()
    val groups = if (showingDone) sections(shown, model.todoGroup, model.zone, day = { Dates.localDay(it.completedAt, model.zone) },
        category = { it.list }, noDay = "Tanpa tanggal", newestFirst = true, order = order)
    else sections(shown, model.todoGroup, model.zone, day = { it.dueDate }, category = { it.list }, noDay = "Tanpa tenggat", order = order)
        // Urutan manual di dalam tiap kelompok; todo tanpa urutan tetap di posisi bawaannya (menurut waktu).
        .map { s -> drag.arrange(s.copy(items = GroupOrder.apply(s.items, model.itemOrders["todo"].orEmpty()) { it.id })) { it.id } }
    val canSort = !showingDone && query.isBlank()
    val sortMode = sorting && canSort
    val keep = model.todos.map { it.id }.toSet()

    // "Lihat" dari kartu aksi chat: pilih filter yang memuat todo itu (tanpa mengubah pilihan tersimpan) & buka pratinjaunya.
    LaunchedEffect(model.reveal) {
        val r = model.reveal?.takeIf { it.kind == "todo" } ?: return@LaunchedEffect
        model.reveal = null
        val t = model.todos.firstOrNull { it.id == r.id } ?: return@LaunchedEffect
        filter = if (t.done) "done" else if (t.status == "open" && t.dueDate.isNotBlank() && t.dueDate <= today) "today" else "all"
        query = ""
        sorting = false
        previewing = t.id
    }

    Column(modifier.fillMaxSize()) {
        Row(Modifier.fillMaxWidth().padding(start = 16.dp, end = if (model.inlineActions && model.showRefresh) 4.dp else 16.dp, top = 4.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically) {
            SingleChoiceSegmentedButtonRow(Modifier.weight(1f)) {
                val opts = listOf("today" to "Hari ini", "all" to "Semua", "done" to "Selesai")
                opts.forEachIndexed { i, (k, label) ->
                    SegmentedButton(selected = filter == k, onClick = { filter = k; model.prefs.todoFilter = k },
                        shape = SegmentedButtonDefaults.itemShape(i, opts.size)) { Text(label) }
                }
            }
            // Gaya menu Datar & Penuh tanpa header: ↻ di samping filter.
            if (model.inlineActions && model.showRefresh) {
                IconButton(onClick = model::resync, enabled = !model.syncing) { Icon(Icons.Outlined.Refresh, "Sinkronkan sekarang") }
            }
        }
        SearchField(query, { query = it }, "Cari todo")
        if (!model.loaded) return@Column Empty("Memuat…")
        if (shown.isEmpty()) return@Column Empty(
            if (query.isNotBlank()) "Tidak ada todo yang cocok dengan “${query.trim()}”." else when (filter) {
                "today" -> "Tidak ada todo untuk hari ini 🎉"
                "done" -> "Belum ada yang selesai."
                else -> "Belum ada todo. Ketuk ＋ atau minta asisten."
            },
        )
        if (sortMode) SortBar { sorting = false }
        LazyColumn(Modifier.fillMaxSize()) {
            sectioned(groups, key = { it.id }, folding = model.folding("todo", searching = query.isNotBlank()),
                reorder = model.groupReorder("todo", model.todoGroup, groups, model.todos.map { it.list }, searching = query.isNotBlank()),
                itemModifier = { if (sortMode) drag.modifier(it.id) else Modifier }) { t ->
                if (sortMode) {
                    val s = groups.first { g -> g.items.any { it.id == t.id } }
                    TodoRow(model, t, t.id in withReminder, today,
                        onOpen = { previewing = t.id }, onEdit = { editing = t }, onCopy = {}, onDelete = {},
                        sort = model.rowSort("todo", s.key, s.items.map { it.id }, t.id, keep, drag))
                    return@sectioned
                }
                SwipeRow(
                    start = SwipeAction(if (t.done) "Buka lagi" else "Selesai", Icons.Outlined.CheckCircle, OkGreen) { model.toggleTodo(t) },
                    end = SwipeAction("Hapus", DeleteIcon, DangerRed) { deleting = t },
                    enabled = model.swipeRowsOn("todo"),
                ) {
                    TodoRow(model, t, t.id in withReminder, today,
                        onOpen = { previewing = t.id },
                        onEdit = { editing = t },
                        onCopy = { Notifier.copy(ctx, t.copyText()); model.say(if (t.notes.isBlank()) "Judul disalin" else "Judul & detail disalin") },
                        onDelete = { deleting = t },
                        onSort = if (canSort) { { sorting = true } } else null)
                }
            }
        }
    }
    if (adding) TodoSheet(model, null) { onAdded() }
    editing?.let { t -> TodoSheet(model, t) { editing = null } }
    previewing?.let { id -> model.todos.firstOrNull { it.id == id } }?.let { t ->
        TodoPreview(model, t, onClose = { previewing = null }, onEdit = { previewing = null; editing = t })
    }
    deleting?.let { t -> ConfirmDelete("“${t.title}”", { deleting = null }) { model.act("Todo dihapus") { it.deleteTodo(t.id) } } }
}

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun TodoRow(
    model: MainModel, t: Todo, hasReminder: Boolean, today: String, onOpen: () -> Unit, onEdit: () -> Unit, onCopy: () -> Unit,
    onDelete: () -> Unit, onSort: (() -> Unit)? = null, sort: RowSort? = null,
) {
    var menu by remember { mutableStateOf(false) }
    Row(
        Modifier.fillMaxWidth().combinedClickable(onClick = onOpen, onLongClick = { menu = true }).padding(end = 16.dp, top = 4.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        // Mode urutkan: ○ diganti pegangan ≡ (seret di dalam kelompoknya).
        if (sort != null) DragHandle(t.title, sort) else IconButton(onClick = { model.toggleTodo(t) }) {
            Icon(if (t.done) Icons.Outlined.CheckCircle else Icons.Outlined.RadioButtonUnchecked,
                if (t.done) "Buka lagi" else "Tandai selesai",
                tint = if (t.done) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Column(Modifier.weight(1f).padding(vertical = 6.dp)) {
            Text(t.title, textDecoration = if (t.done) TextDecoration.LineThrough else null, maxLines = 3, overflow = TextOverflow.Ellipsis)
            val meta = listOfNotNull(
                if (t.done) Dates.stamp(t.completedAt, model.zone).ifBlank { null }?.let { "Selesai $it" } else null,
                Dates.due(t, model.zone).ifBlank { null },
                t.list.ifBlank { null },
                if (t.priority == "high") "Penting" else null,
            )
            if (meta.isNotEmpty() || hasReminder) {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                    val late = !t.done && t.dueDate.isNotBlank() && t.dueDate < today
                    Text(meta.joinToString(" · "), style = MaterialTheme.typography.bodySmall,
                        color = if (late) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant)
                    if (hasReminder) Icon(Icons.Outlined.Notifications, "Ada pengingat", Modifier.size(14.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
            if (t.notes.isNotBlank()) Text(t.notes, style = MaterialTheme.typography.bodySmall, maxLines = 1, overflow = TextOverflow.Ellipsis,
                color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Box {
            DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
                // Mode urutkan: tekan lama = jalan lain selain seret ≡.
                if (sort != null) return@DropdownMenu SortMenuItems(sort) { menu = false }
                DropdownMenuItem(text = { Text("Salin") }, onClick = { menu = false; onCopy() })
                DropdownMenuItem(text = { Text("Ubah…") }, leadingIcon = { Icon(Icons.Outlined.Edit, null) }, onClick = { menu = false; onEdit() })
                onSort?.let { DropdownMenuItem(text = { Text("Urutkan") }, leadingIcon = { Icon(Icons.Outlined.DragHandle, null) }, onClick = { menu = false; it() }) }
                DropdownMenuItem(text = { Text("Hapus…", color = MaterialTheme.colorScheme.error) }, onClick = { menu = false; onDelete() })
            }
        }
    }
}

/** Pratinjau todo: judul, tenggat · kategori · prioritas, detail lengkap + Salin / Selesai (Buka lagi) / Ubah. */
@Composable
private fun TodoPreview(model: MainModel, t: Todo, onClose: () -> Unit, onEdit: () -> Unit) {
    val ctx = LocalContext.current
    val meta = listOfNotNull(
        if (t.done) Dates.stamp(t.completedAt, model.zone).ifBlank { null }?.let { "Selesai $it" } ?: "Selesai" else null,
        Dates.due(t, model.zone).ifBlank { null },
        t.list.ifBlank { null },
        if (t.priority == "high") "Penting" else null,
    ).joinToString(" · ")
    PreviewSheet(t.title, meta, t.notes, onClose, done = t.done) {
        TextButton(onClick = {
            Notifier.copy(ctx, t.copyText())
            model.say(if (t.notes.isBlank()) "Judul disalin" else "Judul & detail disalin")
        }) { Text("Salin") }
        Box(Modifier.weight(1f))
        OutlinedButton(onClick = { model.toggleTodo(t); onClose() }) { Text(if (t.done) "Buka lagi" else "Selesai") }
        Button(onClick = onEdit) { Text("Ubah") }
    }
}

/** Lembar tambah / ubah todo. Tanggal & jam lewat picker; pilihan cepat Hari ini / Besok / Lusa. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TodoSheet(model: MainModel, todo: Todo?, onClose: () -> Unit) {
    val today = Dates.today(model.zone)
    var title by remember { mutableStateOf(todo?.title ?: "") }
    var notes by remember { mutableStateOf(todo?.notes ?: "") }
    var list by remember { mutableStateOf(todo?.list ?: "") }
    var date by remember { mutableStateOf(todo?.dueDate ?: if (todo == null) today.toString() else "") }
    var time by remember { mutableStateOf(todo?.dueTime ?: "") }
    var priority by remember { mutableStateOf(todo?.priority?.ifBlank { "normal" } ?: "normal") }
    var pickDate by remember { mutableStateOf(false) }
    var pickTime by remember { mutableStateOf(false) }
    val ctx = LocalContext.current

    ModalBottomSheet(onDismissRequest = onClose, sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)) {
        Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text(if (todo == null) "Todo baru" else "Ubah todo", style = MaterialTheme.typography.titleLarge)
            OutlinedTextField(title, { title = it }, Modifier.fillMaxWidth(), label = { Text("Judul") }, singleLine = true)
            OutlinedTextField(notes, { notes = it }, Modifier.fillMaxWidth(), label = { Text("Detail (opsional)") }, minLines = 2, maxLines = 6)
            Text("Kapan", style = MaterialTheme.typography.labelLarge)
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                listOf("" to "Tanpa", today.toString() to "Hari ini", today.plusDays(1).toString() to "Besok", today.plusDays(2).toString() to "Lusa")
                    .forEach { (v, label) -> FilterChip(selected = date == v, onClick = { date = v; if (v.isEmpty()) time = "" }, label = { Text(label) }) }
            }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedButton(onClick = { pickDate = true }) { Text(if (date.isBlank()) "Pilih tanggal" else Dates.friendlyDate(date, model.zone)) }
                OutlinedButton(onClick = { pickTime = true }, enabled = date.isNotBlank()) { Text(time.ifBlank { "Jam (opsional)" }) }
                if (time.isNotBlank()) TextButton(onClick = { time = "" }) { Text("Tanpa jam") }
            }
            OutlinedTextField(list, { list = it }, Modifier.fillMaxWidth(), label = { Text("Kategori (opsional)") }, singleLine = true)
            SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
                val ps = listOf("low" to "Santai", "normal" to "Normal", "high" to "Penting")
                ps.forEachIndexed { i, (k, l) ->
                    SegmentedButton(priority == k, { priority = k }, SegmentedButtonDefaults.itemShape(i, ps.size)) { Text(l) }
                }
            }
            Row(Modifier.fillMaxWidth().padding(bottom = 24.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (todo != null) {
                    TextButton(onClick = { Notifier.copy(ctx, todo.copyText()); model.say("Disalin") }) { Text("Salin") }
                }
                Box(Modifier.weight(1f))
                TextButton(onClick = onClose) { Text("Batal") }
                Button(enabled = title.isNotBlank(), onClick = {
                    val f = JSONObject().put("title", title.trim()).put("notes", notes.trim()).put("list", list.trim())
                        .put("dueDate", date).put("dueTime", if (date.isBlank()) "" else time).put("priority", priority)
                    model.saveTodo(todo?.id, f)
                    onClose()
                }) { Text("Simpan") }
            }
        }
    }
    if (pickDate) DateDialog(date.ifBlank { today.toString() }, { pickDate = false }) { date = it }
    if (pickTime) TimeDialog(time, { pickTime = false }) { time = it }
}
