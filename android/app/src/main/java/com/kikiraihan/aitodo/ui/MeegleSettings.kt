package com.kikiraihan.aitodo.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectDragGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Checkbox
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.zIndex
import androidx.compose.ui.unit.dp
import com.kikiraihan.aitodo.MeegleInfo
import com.kikiraihan.aitodo.MeegleInfoFormat
import com.kikiraihan.aitodo.MeegleTitle
import kotlin.math.roundToInt

/**
 * Pengaturan → Integrasi Meegle (sama dengan web & Mac): aktif/mati + format judul todo Meegle + info di detail todo.
 * Centang = tampil di judul, seret ≡ = urutan (getar tiap pindah posisi); jalan lain: ketuk ≡ → Naikkan / Turunkan.
 * Sinkron sendiri berjalan dari aplikasi Mac (meegle-cli) — HP hanya mengatur.
 */
@Composable
fun MeegleSettings(model: MainModel, info: MeegleInfo) {
    val c = MaterialTheme.colorScheme
    Row(verticalAlignment = Alignment.CenterVertically) {
        Column(Modifier.weight(1f)) {
            Text("Impor dari Meegle")
            Text("Work item Meegle yang ditugaskan kepadamu masuk jadi todo, diambil aplikasi Mac lewat meegle-cli.",
                style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant)
        }
        Switch(info.enabled, model::setMeegle)
    }
    if (!info.enabled) return
    if (info.lastSync.isNotBlank()) {
        Text("Sinkron terakhir: ${info.lastSummary}", style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant)
    }
    if (info.infoSupported) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text("↻ sekalian sinkron Meegle")
                Text("Tombol ↻ di tab Todo juga meminta aplikasi Mac (yang menyala) menjalankan sinkron Meegle.",
                    style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant)
            }
            Switch(model.refreshMeegle, model::chooseRefreshMeegle)
        }
    }
    MeegleTitleEditor(info.title, model::saveMeegleTitle)
    if (info.infoSupported) MeegleInfoEditor(info.info, model::saveMeegleInfo)
}

@Composable
fun MeegleTitleEditor(saved: MeegleTitle, onSave: (MeegleTitle) -> Unit) {
    val c = MaterialTheme.colorScheme
    var f by remember(saved) { mutableStateOf(saved) }
    fun save(n: MeegleTitle) {
        f = n
        onSave(n)
    }

    Text("Format judul todo", style = MaterialTheme.typography.labelLarge)
    Text("Centang bagian yang tampil di depan judul, seret ≡ untuk mengubah urutan.",
        style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant)
    PartList(f.parts, MeegleTitle::label, { f = f.copy(parts = it) }) { save(f.copy(parts = it)) }
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text("Nama owner", style = MaterialTheme.typography.labelLarge)
        SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
            val opts = MeegleTitle.OWNER_FORMATS
            opts.forEachIndexed { i, (v, l) ->
                SegmentedButton(f.owner == v, { if (f.owner != v) save(f.copy(owner = v)) }, SegmentedButtonDefaults.itemShape(i, opts.size), icon = {}) {
                    Text(l, maxLines = 1)
                }
            }
        }
    }
    Row(verticalAlignment = Alignment.CenterVertically) {
        Text("Sembunyikan owner kalau itu saya", Modifier.weight(1f))
        Switch(f.hideSelf, { save(f.copy(hideSelf = it)) })
    }
    Text("Contoh: ${f.preview()}", style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant)
}

/** Format blok info di detail todo Meegle: baris yang ditulis (tautan, prioritas, …, tenggat, dibuat, lama berjalan). */
@Composable
fun MeegleInfoEditor(saved: MeegleInfoFormat, onSave: (MeegleInfoFormat) -> Unit) {
    val c = MaterialTheme.colorScheme
    var f by remember(saved) { mutableStateOf(saved) }
    Text("Info di detail todo", style = MaterialTheme.typography.labelLarge)
    Text("Baris di blok \"sync from meegle\" pada detail todo. Centang yang ditulis, seret ≡ untuk mengubah urutan; " +
        "catatanmu di luar blok tidak disentuh.", style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant)
    PartList(f.parts, MeegleInfoFormat::label, { f = f.copy(parts = it) }) { f = f.copy(parts = it); onSave(f) }
    Text("Contoh:\n" + f.preview().ifEmpty { "(blok info kosong)" }, style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant)
}

/**
 * Daftar bagian yang bisa dicentang & diurutkan: seret ≡ (getar tiap pindah posisi), jalan lain ketuk ≡ → Naikkan / Turunkan.
 * onChange = selama diseret (belum disimpan), onSave = perubahan selesai.
 */
@Composable
private fun PartList(
    parts: List<MeegleTitle.Part>, label: (String) -> String,
    onChange: (List<MeegleTitle.Part>) -> Unit, onSave: (List<MeegleTitle.Part>) -> Unit,
) {
    val c = MaterialTheme.colorScheme
    val haptic = LocalHapticFeedback.current
    var dragging by remember { mutableIntStateOf(-1) }
    var dragY by remember { mutableFloatStateOf(0f) }
    val rowH = 48.dp
    val rowPx = with(LocalDensity.current) { rowH.toPx() }
    val cur by androidx.compose.runtime.rememberUpdatedState(parts)
    // Urutan selama diseret (langsung diperbarui tiap pindah, tidak menunggu recompose).
    var work by remember { mutableStateOf(parts) }
    fun moved(l: List<MeegleTitle.Part>, from: Int, to: Int): List<MeegleTitle.Part> {
        if (from !in l.indices || to !in l.indices || from == to) return l
        return l.toMutableList().apply { add(to, removeAt(from)) }
    }
    Column {
        parts.forEachIndexed { i, p ->
            var menu by remember { mutableStateOf(false) }
            val label = label(p.part)
            Row(
                Modifier.fillMaxWidth().height(rowH)
                    .zIndex(if (dragging == i) 1f else 0f)
                    .offset { IntOffset(0, if (dragging == i) dragY.roundToInt() else 0) },
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Checkbox(p.show, { v -> onSave(parts.mapIndexed { j, x -> if (j == i) x.copy(show = v) else x }) })
                Text(label, Modifier.weight(1f).clickable {
                    onSave(parts.mapIndexed { j, x -> if (j == i) x.copy(show = !x.show) else x })
                })
                Box {
                    Box(
                        contentAlignment = Alignment.Center,
                        modifier = Modifier.size(48.dp)
                            .semantics { contentDescription = "Pindahkan $label" }
                            .clickable { menu = true }
                            .pointerInput(p.part) {
                                detectDragGestures(
                                    onDragStart = {
                                        work = cur
                                        dragging = work.indexOfFirst { it.part == p.part }
                                        dragY = 0f
                                        haptic.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                                    },
                                    onDrag = { change, amount ->
                                        change.consume()
                                        dragY += amount.y
                                        val to = (dragging + (dragY / rowPx).roundToInt()).coerceIn(0, work.lastIndex)
                                        if (to != dragging) {
                                            dragY -= (to - dragging) * rowPx
                                            work = moved(work, dragging, to)
                                            onChange(work)
                                            dragging = to
                                            haptic.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                                        }
                                    },
                                    onDragEnd = { dragging = -1; dragY = 0f; onSave(work) },
                                    onDragCancel = { dragging = -1; dragY = 0f; onSave(work) },
                                )
                            },
                    ) { Text("≡", style = MaterialTheme.typography.titleLarge, color = c.onSurfaceVariant) }
                    DropdownMenu(menu, { menu = false }) {
                        DropdownMenuItem({ Text("Naikkan") }, enabled = i > 0, onClick = { menu = false; onSave(moved(parts, i, i - 1)) })
                        DropdownMenuItem({ Text("Turunkan") }, enabled = i < parts.lastIndex, onClick = { menu = false; onSave(moved(parts, i, i + 1)) })
                    }
                }
            }
        }
    }
}
