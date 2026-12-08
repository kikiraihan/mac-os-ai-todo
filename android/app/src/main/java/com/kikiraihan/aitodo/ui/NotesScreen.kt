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
import androidx.compose.material.icons.outlined.PushPin
import androidx.compose.material3.Button
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Switch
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
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.kikiraihan.aitodo.Note
import com.kikiraihan.aitodo.Notifier
import org.json.JSONObject
import java.time.Instant

@Composable
fun NotesScreen(model: MainModel, modifier: Modifier, adding: Boolean, onAdded: () -> Unit) {
    var pinnedOnly by remember { mutableStateOf(false) }
    var query by remember { mutableStateOf("") }
    var editing by remember { mutableStateOf<Note?>(null) }
    var deleting by remember { mutableStateOf<Note?>(null) }
    // Ketuk baris = pratinjau isi dulu; ubah lewat tombol Ubah di pratinjau / tekan lama.
    var previewing by remember { mutableStateOf<Long?>(null) }
    val ctx = LocalContext.current
    // Bawaan: yang disematkan di atas, lalu yang paling terakhir dibuat (yang paling lama paling bawah).
    val shown = model.notes.filter { n -> (!pinnedOnly || n.pinned) && TextSearch.matches(listOf(n.title, n.content, n.list), query) }
        .sortedWith(compareByDescending<Note> { it.pinned }.thenByDescending { it.id })
    // Hari = terakhir diubah (terbaru dulu, zona pengguna).
    val groups = sections(shown, model.noteGroup, model.zone,
        day = { n -> runCatching { Instant.parse(n.updatedAt).atZone(model.zone).toLocalDate().toString() }.getOrDefault("") },
        category = { it.list }, noDay = "Tanpa tanggal", newestFirst = true, order = model.groupOrders["note"].orEmpty())

    // "Lihat" dari kartu aksi chat: tampilkan Semua bila catatannya tidak disematkan, lalu buka pratinjaunya.
    LaunchedEffect(model.reveal) {
        val rv = model.reveal?.takeIf { it.kind == "note" } ?: return@LaunchedEffect
        model.reveal = null
        val n = model.notes.firstOrNull { it.id == rv.id } ?: return@LaunchedEffect
        if (!n.pinned) pinnedOnly = false
        query = ""
        previewing = n.id
    }

    Column(modifier.fillMaxSize()) {
        Row(Modifier.padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
            FilterChip(selected = !pinnedOnly, onClick = { pinnedOnly = false }, label = { Text("Semua") })
            FilterChip(selected = pinnedOnly, onClick = { pinnedOnly = true }, label = { Text("Disematkan") })
        }
        SearchField(query, { query = it }, "Cari catatan")
        if (!model.loaded) return@Column Empty("Memuat…")
        if (shown.isEmpty()) return@Column Empty(if (query.isNotBlank()) "Tidak ada catatan yang cocok dengan “${query.trim()}”." else "Belum ada catatan. Ketuk ＋ untuk menyimpan teks atau link.")
        LazyColumn(Modifier.fillMaxSize()) {
            sectioned(groups, key = { it.id }, folding = model.folding("note", searching = query.isNotBlank()),
                reorder = model.groupReorder("note", model.noteGroup, groups, model.notes.map { it.list }, searching = query.isNotBlank())) { n ->
                SwipeRow(
                    start = SwipeAction(if (n.pinned) "Lepas" else "Sematkan", Icons.Outlined.PushPin, OkGreen) { togglePin(model, n) },
                    end = SwipeAction("Hapus", DeleteIcon, DangerRed) { deleting = n },
                    enabled = model.swipeRowsOn("note"),
                ) {
                    NoteRow(model, n, onOpen = { previewing = n.id }, onEdit = { editing = n }, onCopy = {
                        Notifier.copy(ctx, n.copyText())
                        model.say(if (n.content.isBlank()) "Judul disalin" else "Judul & isi disalin")
                    }, onDelete = { deleting = n })
                }
            }
        }
    }
    if (adding) NoteSheet(model, null) { onAdded() }
    editing?.let { n -> NoteSheet(model, n) { editing = null } }
    previewing?.let { id -> model.notes.firstOrNull { it.id == id } }?.let { n ->
        PreviewSheet(n.title, listOfNotNull(if (n.pinned) "Disematkan" else null, n.list.ifBlank { null },
            Dates.stamp(n.updatedAt, model.zone).ifBlank { null }).joinToString(" · "), n.content, onClose = { previewing = null }) {
            TextButton(onClick = {
                Notifier.copy(ctx, n.copyText())
                model.say(if (n.content.isBlank()) "Judul disalin" else "Judul & isi disalin")
            }) { Text("Salin") }
            Box(Modifier.weight(1f))
            Button(onClick = { previewing = null; editing = n }) { Text("Ubah") }
        }
    }
    deleting?.let { n -> ConfirmDelete("catatan “${n.title}”", { deleting = null }) { model.act("Catatan dihapus") { it.deleteNote(n.id) } } }
}

private fun togglePin(model: MainModel, n: Note) =
    model.act(if (n.pinned) "Sematan dilepas" else "Catatan disematkan") { it.updateNote(n.id, JSONObject().put("pinned", !n.pinned)) }

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun NoteRow(model: MainModel, n: Note, onOpen: () -> Unit, onEdit: () -> Unit, onCopy: () -> Unit, onDelete: () -> Unit) {
    var menu by remember { mutableStateOf(false) }
    Row(Modifier.fillMaxWidth().combinedClickable(onClick = onOpen, onLongClick = { menu = true }).padding(end = 16.dp, top = 4.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically) {
        IconButton(onClick = { togglePin(model, n) }) {
            Icon(Icons.Outlined.PushPin, if (n.pinned) "Lepas sematan" else "Sematkan",
                tint = if (n.pinned) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.outlineVariant)
        }
        Column(Modifier.weight(1f).padding(vertical = 6.dp)) {
            Text(n.title, maxLines = 2, overflow = TextOverflow.Ellipsis)
            val preview = n.content.lines().map { it.trim().removePrefix("- ") }.firstOrNull { it.isNotBlank() && it != n.title }
            if (preview != null) Text(preview, style = MaterialTheme.typography.bodySmall, maxLines = 1, overflow = TextOverflow.Ellipsis,
                color = MaterialTheme.colorScheme.onSurfaceVariant)
            val meta = listOfNotNull(n.list.ifBlank { null }, Dates.stamp(n.updatedAt, model.zone).ifBlank { null })
            Text(meta.joinToString(" · "), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Box {
            DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
                DropdownMenuItem(text = { Text("Salin") }, onClick = { menu = false; onCopy() })
                DropdownMenuItem(text = { Text("Ubah…") }, onClick = { menu = false; onEdit() })
                DropdownMenuItem(text = { Text(if (n.pinned) "Lepas sematan" else "Sematkan") }, onClick = { menu = false; togglePin(model, n) })
                DropdownMenuItem(text = { Text("Hapus…", color = MaterialTheme.colorScheme.error) }, onClick = { menu = false; onDelete() })
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun NoteSheet(model: MainModel, note: Note?, onClose: () -> Unit) {
    var title by remember { mutableStateOf(note?.title ?: "") }
    var content by remember { mutableStateOf(note?.content ?: "") }
    var list by remember { mutableStateOf(note?.list ?: "") }
    var pinned by remember { mutableStateOf(note?.pinned ?: false) }
    val ctx = LocalContext.current
    ModalBottomSheet(onDismissRequest = onClose, sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)) {
        Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text(if (note == null) "Catatan baru" else "Catatan", style = MaterialTheme.typography.titleLarge)
            OutlinedTextField(title, { title = it }, Modifier.fillMaxWidth(), label = { Text("Judul (kosong = baris pertama isi)") }, singleLine = true)
            OutlinedTextField(content, { content = it }, Modifier.fillMaxWidth(), label = { Text("Isi / link") }, minLines = 4, maxLines = 12)
            OutlinedTextField(list, { list = it }, Modifier.fillMaxWidth(), label = { Text("Kategori (opsional)") }, singleLine = true)
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text("Sematkan di atas", Modifier.weight(1f))
                Switch(pinned, { pinned = it })
            }
            Row(Modifier.fillMaxWidth().padding(bottom = 24.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (note != null) TextButton(onClick = { Notifier.copy(ctx, note.copyText()); model.say("Disalin") }) { Text("Salin") }
                Box(Modifier.weight(1f))
                TextButton(onClick = onClose) { Text("Batal") }
                Button(enabled = title.isNotBlank() || content.isNotBlank(), onClick = {
                    model.saveNote(note?.id, JSONObject().put("title", title.trim()).put("content", content.trim()).put("list", list.trim()).put("pinned", pinned))
                    onClose()
                }) { Text("Simpan") }
            }
        }
    }
}
