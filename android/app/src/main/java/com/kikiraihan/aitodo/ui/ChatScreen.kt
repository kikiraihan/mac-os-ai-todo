package com.kikiraihan.aitodo.ui

import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.keyframes
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.sp
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.DeleteSweep
import androidx.compose.material.icons.automirrored.outlined.Send
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.FilledIconButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.dp
import com.kikiraihan.aitodo.Batch

/**
 * Asisten (gaya Muse): pesan pengguna = gelembung pil di kanan, jawaban asisten = teks langsung penuh lebar
 * (tanpa gelembung); kartu aksi dengan Ya / Batal / Batalkan (undo). Pesan yang dikirim langsung tampil,
 * lalu tiga titik "sedang mengetik" sampai jawaban datang. Kotak pesan berbentuk pil dengan tombol kirim bulat.
 * Jawaban mengalir kata per kata (pola tiara-monolith): titik "mengetik" hanya selama belum ada teks sama sekali,
 * setelah itu teks langsung tampil dengan kursor berkedip sampai jawaban selesai.
 */
@Composable
fun ChatScreen(model: MainModel, modifier: Modifier) {
    val list = rememberLazyListState()
    LaunchedEffect(Unit) { model.loadChat() }
    // Item terakhir = titik mengetik saat menunggu, jadi ikut digulir ke sana.
    val last = model.chat.size - 1 + if (model.chatBusy) 1 else 0
    LaunchedEffect(model.chat.size, model.chatBusy) { if (last >= 0) list.animateScrollToItem(last) }
    // Jawaban yang mengalir memanjang: tetap ikuti bagian bawahnya.
    LaunchedEffect(model.chatLive.length) { if (model.chatLive.isNotEmpty() && last >= 0) list.scrollToItem(last, Int.MAX_VALUE) }
    val c = MaterialTheme.colorScheme

    Column(modifier.fillMaxSize().imePadding()) {
        LazyColumn(Modifier.weight(1f).fillMaxWidth(), state = list, contentPadding = PaddingValues(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)) {
            if (model.chat.isEmpty() && !model.chatBusy) item { Empty("Tulis apa yang perlu diingat, mis. “besok jam 9 bayar listrik”.") }
            items(model.chat, key = { it.id }) { m ->
                if (m.role == "user") {
                    Box(Modifier.fillMaxWidth().padding(start = 48.dp), contentAlignment = Alignment.CenterEnd) {
                        SelectionContainer {
                            Text(m.content, Modifier.background(c.primaryContainer, RoundedCornerShape(20.dp))
                                .padding(horizontal = 16.dp, vertical = 10.dp), color = c.onPrimaryContainer)
                        }
                    }
                } else {
                    Column {
                        SelectionContainer { Text(m.content, style = MaterialTheme.typography.bodyLarge) }
                        model.batches[m.batchId]?.let { BatchCard(model, it) }
                    }
                }
            }
            if (model.chatBusy) item(key = "mengetik") {
                if (model.chatLive.isEmpty()) TypingDots() else LiveAnswer(model.chatLive)
            }
        }
        Row(verticalAlignment = Alignment.CenterVertically) {
            // Gaya menu Datar & Penuh tanpa header: hapus riwayat (dikonfirmasi) di samping kotak pesan.
            if (model.inlineActions && model.chat.isNotEmpty()) {
                IconButton(onClick = { model.confirmClearChat = true }, Modifier.padding(start = 4.dp)) {
                    Icon(Icons.Outlined.DeleteSweep, "Hapus riwayat chat", tint = c.onSurfaceVariant)
                }
            }
            ChatInput(model, Modifier.weight(1f))
        }
    }
}

/** Kotak pesan pil (kartu putih + garis tipis), tombol kirim bulat di dalamnya. Teks 16sp. */
@Composable
private fun ChatInput(model: MainModel, modifier: Modifier = Modifier) {
    val c = MaterialTheme.colorScheme
    val canSend = model.chatDraft.isNotBlank() && !model.chatBusy
    Row(
        modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 8.dp)
            .clip(RoundedCornerShape(26.dp)).background(c.surfaceContainerLowest)
            .border(1.dp, c.outlineVariant.copy(alpha = 0.6f), RoundedCornerShape(26.dp))
            .padding(start = 18.dp, end = 6.dp, top = 6.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(Modifier.weight(1f).padding(vertical = 8.dp), contentAlignment = Alignment.CenterStart) {
            if (model.chatDraft.isEmpty()) Text("Tanya atau suruh asisten…", color = c.onSurfaceVariant, fontSize = 16.sp)
            BasicTextField(
                model.chatDraft, { model.chatDraft = it }, Modifier.fillMaxWidth().semantics { contentDescription = "Pesan" },
                textStyle = TextStyle(color = c.onSurface, fontSize = 16.sp), cursorBrush = SolidColor(c.primary), maxLines = 5,
            )
        }
        FilledIconButton(
            onClick = { val t = model.chatDraft.trim(); model.chatDraft = ""; model.sendChat(t) },
            enabled = canSend, modifier = Modifier.size(40.dp),
        ) { Icon(Icons.AutoMirrored.Outlined.Send, "Kirim", Modifier.size(20.dp)) }
    }
}

/** Tiga titik yang berdenyut bergantian dalam gelembung kecil abu (asisten sedang menyusun jawaban). */
@Composable
private fun TypingDots() {
    val c = MaterialTheme.colorScheme
    val t = rememberInfiniteTransition(label = "mengetik")
    Row(
        Modifier.clip(RoundedCornerShape(18.dp)).background(c.surfaceContainerHigh).padding(horizontal = 14.dp, vertical = 12.dp)
            .semantics { contentDescription = "Asisten sedang mengetik" },
        horizontalArrangement = Arrangement.spacedBy(5.dp),
    ) {
        repeat(3) { i ->
            val a by t.animateFloat(
                0.25f, 0.25f,
                infiniteRepeatable(keyframes {
                    durationMillis = 1200
                    0.25f at i * 180
                    1f at i * 180 + 300
                    0.25f at i * 180 + 600
                }),
                label = "titik$i",
            )
            Box(Modifier.size(7.dp).alpha(a).background(c.onSurfaceVariant, CircleShape))
        }
    }
}

/** Jawaban yang sedang mengalir: teks langsung (sama dengan jawaban jadi) + kursor ▍ aksen yang berkedip. */
@Composable
private fun LiveAnswer(text: String) {
    val c = MaterialTheme.colorScheme
    val t = rememberInfiniteTransition(label = "kursor")
    val on by t.animateFloat(
        1f, 1f,
        infiniteRepeatable(keyframes {
            durationMillis = 1000
            1f at 0
            1f at 499
            0f at 500
            0f at 999
        }),
        label = "kedip",
    )
    Text(
        buildAnnotatedString {
            append(text)
            withStyle(SpanStyle(color = c.primary.copy(alpha = on))) { append(" ▍") }
        },
        Modifier.semantics { contentDescription = "Asisten sedang menjawab: $text" },
        style = MaterialTheme.typography.bodyLarge,
    )
}

@Composable
private fun BatchCard(model: MainModel, b: Batch) {
    val dim = b.status in listOf("undone", "rejected", "expired")
    Card(Modifier.fillMaxWidth().padding(top = 8.dp)) {
        Column(Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            b.items.forEach { item ->
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text("• ${item.summary}", Modifier.weight(1f), textDecoration = if (dim) TextDecoration.LineThrough else null)
                    // Lihat = buka tab todo / pengingat / catatan dengan pratinjau item yang baru dibuat
                    if (b.status == "applied" && item.viewable) {
                        TextButton(onClick = { model.openCreated(item.kind, item.id) },
                            modifier = Modifier.semantics { contentDescription = "Lihat ${item.summary}" }) { Text("Lihat") }
                    }
                }
            }
            val status = mapOf("pending" to "Menunggu konfirmasi", "rejected" to "Dibatalkan", "expired" to "Kedaluwarsa — minta ulang lewat chat",
                "undone" to "Sudah di-undo", "failed" to "Gagal")[b.status]
            status?.let { Text(it, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant) }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (b.status == "pending") {
                    OutlinedButton(onClick = { model.batchAction(b.id, "reject") }) { Text("Batal") }
                    Button(onClick = { model.batchAction(b.id, "confirm") }) { Text("Ya, lakukan") }
                } else if (b.undoable) {
                    OutlinedButton(onClick = { model.batchAction(b.id, "undo") }) { Text("↶ Batalkan") }
                }
            }
        }
    }
}
