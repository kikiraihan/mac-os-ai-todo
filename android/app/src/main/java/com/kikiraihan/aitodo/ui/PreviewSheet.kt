package com.kikiraihan.aitodo.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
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
    ModalBottomSheet(onDismissRequest = onClose, sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)) {
        Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SelectionContainer {
                Text(title, style = MaterialTheme.typography.titleLarge,
                    textDecoration = if (done) TextDecoration.LineThrough else null,
                    color = if (done) c.onSurfaceVariant else c.onSurface)
            }
            if (meta.isNotBlank()) Text(meta, style = MaterialTheme.typography.bodySmall, color = c.onSurfaceVariant)
            if (body.isNotBlank()) {
                HorizontalDivider(color = c.outlineVariant.copy(alpha = 0.5f))
                Box(Modifier.heightIn(max = 360.dp).verticalScroll(rememberScrollState())) {
                    SelectionContainer { Text(detailText(body, c.primary), style = MaterialTheme.typography.bodyMedium) }
                }
            }
            Row(Modifier.fillMaxWidth().padding(top = 4.dp, bottom = 24.dp), horizontalArrangement = Arrangement.spacedBy(8.dp), content = actions)
        }
    }
}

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
