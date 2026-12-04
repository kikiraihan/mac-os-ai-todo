package com.kikiraihan.aitodo.ui

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.VectorConverter
import androidx.compose.animation.core.spring
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.Orientation
import androidx.compose.foundation.gestures.draggable
import androidx.compose.foundation.gestures.rememberDraggableState
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.Dp
import kotlinx.coroutines.launch
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.withLink
import androidx.compose.ui.unit.dp

/**
 * Pratinjau item (todo, pengingat, catatan) — ketuk baris membuka ini dulu, bukan langsung form ubah.
 * Judul & detail bisa dipilih, link http(s) bisa diketuk, daftar "- x" tampil sebagai "•  x" (yang disalin tetap asli).
 * Tombol aksi (Salin, Ubah, Selesai/Buka lagi, …) diisi pemanggil lewat [actions].
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun PreviewSheet(
    title: String,
    meta: String,
    body: String,
    onClose: () -> Unit,
    done: Boolean = false,
    actions: @Composable RowScope.() -> Unit,
) {
    val c = MaterialTheme.colorScheme
    // Tinggi awal 70% layar walau isinya sedikit (keputusan pemilik: posisi tombol selalu sama, mudah dijangkau);
    // isi panjang menggulir di dalamnya, tombol aksi tetap menempel di bawah.
    // Garis atas (pegangan) bisa ditarik: ke atas melewati ambang → "magnet" menempel ke ujung atas layar;
    // ditarik ke bawah (dari 70% maupun dari layar penuh) → lembar ditutup; tarikan pendek → kembali ke posisinya.
    val sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)
    val scope = rememberCoroutineScope()
    val density = LocalDensity.current
    val screen = LocalConfiguration.current.screenHeightDp.dp
    ModalBottomSheet(onDismissRequest = onClose, sheetState = sheetState, dragHandle = null) {
        BoxWithConstraints(Modifier.fillMaxWidth()) {
            val full = if (constraints.hasBoundedHeight) maxHeight else screen
            val base = minOf(screen * PREVIEW_HEIGHT_FRACTION, full)
            var expanded by remember { mutableStateOf(false) }
            val height = remember { Animatable(base, Dp.VectorConverter) }
            fun close() = scope.launch { sheetState.hide() }.invokeOnCompletion { if (!sheetState.isVisible) onClose() }
            val drag = rememberDraggableState { dy ->
                scope.launch { height.snapTo((height.value - with(density) { dy.toDp() }).coerceIn(base * 0.4f, full)) }
            }
            Column(Modifier.fillMaxWidth().height(height.value).testTag(PREVIEW_TAG)) {
                // Pegangan: area ketuk/tarik selebar lembar (garis kecil di tengah, gaya bawaan M3)
                Box(
                    Modifier.fillMaxWidth().height(PREVIEW_HANDLE_HEIGHT).testTag(PREVIEW_HANDLE_TAG)
                        .draggable(drag, Orientation.Vertical, onDragStopped = { v ->
                            val anchor = if (expanded) full else base
                            val pulledUp = height.value - anchor
                            when {
                                // magnet atas: lewat 1/4 jarak ke atas, atau kibasan cepat ke atas
                                !expanded && (pulledUp > (full - base) / 4 || v < -1500f) -> {
                                    expanded = true
                                    height.animateTo(full, spring(stiffness = Spring.StiffnessMediumLow))
                                }
                                pulledUp < -PREVIEW_CLOSE_PULL || v > 1500f -> close()
                                else -> height.animateTo(anchor, spring(stiffness = Spring.StiffnessMediumLow))
                            }
                        })
                        .semantics { contentDescription = if (expanded) "Tarik ke bawah untuk menutup" else "Tarik ke atas untuk layar penuh" },
                    contentAlignment = Alignment.Center,
                ) {
                    Box(Modifier.size(width = 32.dp, height = 4.dp).clip(RoundedCornerShape(2.dp)).background(c.onSurfaceVariant.copy(alpha = 0.4f)))
                }
                Column(Modifier.weight(1f).fillMaxWidth().padding(horizontal = 20.dp)) {
                    Column(Modifier.weight(1f).fillMaxWidth().verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        SelectionContainer {
                            Text(title, style = MaterialTheme.typography.titleLarge,
                                textDecoration = if (done) TextDecoration.LineThrough else null,
                                color = if (done) c.onSurfaceVariant else c.onSurface)
                        }
                        if (meta.isNotBlank()) Text(meta, style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant)
                        if (body.isNotBlank()) {
                            HorizontalDivider(color = c.outlineVariant.copy(alpha = 0.5f))
                            SelectionContainer { Text(detailText(body, c.primary), style = MaterialTheme.typography.bodyMedium) }
                        }
                    }
                    Row(Modifier.fillMaxWidth().padding(top = 12.dp, bottom = 24.dp), horizontalArrangement = Arrangement.spacedBy(8.dp), content = actions)
                }
            }
        }
    }
}

/** Tinggi lembar pratinjau terhadap tinggi layar. */
const val PREVIEW_HEIGHT_FRACTION = 0.7f
const val PREVIEW_TAG = "preview-sheet"
const val PREVIEW_HANDLE_TAG = "preview-handle"
private val PREVIEW_HANDLE_HEIGHT = 28.dp
/** Tarikan ke bawah sejauh ini (dari 70% / layar penuh) = tutup. */
private val PREVIEW_CLOSE_PULL = 72.dp

private val urlRegex = Regex("""https?://[^\s<>"]+""")

/** Detail siap tampil: "- x" / "* x" → "•  x", link http(s) bisa diketuk (sama dengan pratinjau Mac). */
private fun detailText(body: String, link: androidx.compose.ui.graphics.Color): AnnotatedString {
    val shown = body.lines().joinToString("\n") { line ->
        val t = line.trimStart(' ')
        if (t.startsWith("- ") || t.startsWith("* ")) "•  " + t.drop(2) else line
    }
    val style = TextLinkStyles(SpanStyle(color = link, textDecoration = TextDecoration.Underline))
    return buildAnnotatedString {
        var i = 0
        for (m in urlRegex.findAll(shown)) {
            val url = m.value.trimEnd('.', ',', ')', ';', ':')
            append(shown.substring(i, m.range.first))
            withLink(LinkAnnotation.Url(url, style)) { append(url) }
            i = m.range.first + url.length
        }
        append(shown.substring(i))
    }
}
