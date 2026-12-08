package com.kikiraihan.aitodo.ui

import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animate
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.gestures.Orientation
import androidx.compose.foundation.gestures.draggable
import androidx.compose.foundation.gestures.rememberDraggableState
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.Delete
import androidx.compose.material.icons.outlined.ExpandMore
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TimePicker
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.material3.rememberDatePickerState
import androidx.compose.material3.rememberTimePickerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.foundation.gestures.detectVerticalDragGestures
import androidx.compose.material.icons.outlined.DragHandle
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.zIndex
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.semantics.CustomAccessibilityAction
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.onLongClick
import androidx.compose.ui.semantics.customActions
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kikiraihan.aitodo.Todo
import java.text.Normalizer
import java.time.Instant
import java.time.LocalDate
import java.time.LocalTime
import java.time.ZoneId
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.util.Locale
import kotlin.math.abs
import kotlin.math.roundToInt

// Satu aksen teal (sama dengan web & Mac), warna sistem lainnya, mendukung mode gelap.
private val Teal = Color(0xFF0F766E)
private val TealDark = Color(0xFF2DD4BF)

@Composable
fun AITodoTheme(content: @Composable () -> Unit) {
    // Semua warna "container" bawaan Material (ungu) diganti turunan teal, supaya hanya ada satu aksen.
    // Gaya Muse: latar abu sangat muda, daftar & pengaturan di kartu putih (surfaceContainerLowest = warna kartu).
    val scheme = if (isSystemInDarkTheme()) {
        val soft = Color(0xFF134E4A)
        val onSoft = Color(0xFFCCFBF1)
        darkColorScheme(
            primary = TealDark, onPrimary = Color(0xFF00201C), primaryContainer = soft, onPrimaryContainer = onSoft,
            secondary = TealDark, onSecondary = Color(0xFF00201C), secondaryContainer = soft, onSecondaryContainer = onSoft,
            tertiary = TealDark, tertiaryContainer = soft, onTertiaryContainer = onSoft,
            background = Color(0xFF0F1419), surface = Color(0xFF0F1419), surfaceContainerLowest = Color(0xFF1A2129),
            surfaceContainer = Color(0xFF161D24), surfaceContainerHigh = Color(0xFF1D252E), surfaceContainerLow = Color(0xFF131A20),
            surfaceContainerHighest = Color(0xFF242D36), surfaceVariant = Color(0xFF242D36),
        )
    } else {
        val soft = Color(0xFFD5F5EF)
        val onSoft = Color(0xFF134E4A)
        lightColorScheme(
            primary = Teal, onPrimary = Color.White, primaryContainer = soft, onPrimaryContainer = onSoft,
            secondary = Teal, onSecondary = Color.White, secondaryContainer = soft, onSecondaryContainer = onSoft,
            tertiary = Teal, tertiaryContainer = soft, onTertiaryContainer = onSoft,
            background = Color(0xFFF2F3F5), surface = Color(0xFFF2F3F5), surfaceContainerLowest = Color.White,
            surfaceContainer = Color(0xFFEEF1F4), surfaceContainerHigh = Color(0xFFE8ECEF), surfaceContainerLow = Color(0xFFF2F4F6),
            surfaceContainerHighest = Color(0xFFE3E8EC), surfaceVariant = Color(0xFFE3E8EC),
        )
    }
    MaterialTheme(colorScheme = scheme, content = content)
}

private val idLocale = Locale.forLanguageTag("id-ID")

object Dates {
    fun today(zone: ZoneId): LocalDate = LocalDate.now(zone)

    /** "Hari ini", "Besok", "Kemarin", atau "Sen, 2 Des". */
    fun friendlyDate(ymd: String, zone: ZoneId): String {
        val d = try {
            LocalDate.parse(ymd)
        } catch (_: Exception) {
            return ymd
        }
        val t = today(zone)
        return when (d) {
            t -> "Hari ini"
            t.plusDays(1) -> "Besok"
            t.minusDays(1) -> "Kemarin"
            else -> d.format(DateTimeFormatter.ofPattern(if (d.year == t.year) "EEE, d MMM" else "d MMM yyyy", idLocale))
        }
    }

    fun due(t: Todo, zone: ZoneId): String =
        if (t.dueDate.isBlank()) "" else friendlyDate(t.dueDate, zone) + if (t.dueTime.isNotBlank()) " ${t.dueTime}" else ""

    /** Stempel server (RFC3339 UTC) → "Hari ini 15.30" di zona pengguna. */
    /** Tanggal lokal "yyyy-MM-dd" dari waktu RFC3339 (kosong bila tidak terbaca) — untuk kelompok Hari. */
    fun localDay(rfc: String, zone: ZoneId): String =
        runCatching { Instant.parse(rfc).atZone(zone).toLocalDate().toString() }.getOrDefault("")

    fun stamp(rfc: String, zone: ZoneId): String = try {
        val z = Instant.parse(rfc).atZone(zone)
        friendlyDate(z.toLocalDate().toString(), zone) + " " + z.toLocalTime().format(DateTimeFormatter.ofPattern("HH.mm"))
    } catch (_: Exception) {
        ""
    }

    fun ymdToMillis(ymd: String): Long? = try {
        LocalDate.parse(ymd).atStartOfDay().toInstant(ZoneOffset.UTC).toEpochMilli()
    } catch (_: Exception) {
        null
    }

    fun millisToYmd(ms: Long): String = Instant.ofEpochMilli(ms).atZone(ZoneOffset.UTC).toLocalDate().toString()
}

/** Pemilih tanggal (kalender) — tanggal & jam selalu lewat picker, bukan diketik. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun DateDialog(initial: String, onDismiss: () -> Unit, onPick: (String) -> Unit) {
    val state = rememberDatePickerState(initialSelectedDateMillis = Dates.ymdToMillis(initial) ?: System.currentTimeMillis())
    DatePickerDialog(
        onDismissRequest = onDismiss,
        confirmButton = { TextButton(onClick = { state.selectedDateMillis?.let { onPick(Dates.millisToYmd(it)) }; onDismiss() }) { Text("Pilih") } },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Batal") } },
    ) { DatePicker(state = state) }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TimeDialog(initial: String, onDismiss: () -> Unit, onPick: (String) -> Unit) {
    val t = try {
        LocalTime.parse(initial)
    } catch (_: Exception) {
        LocalTime.now().plusHours(1).withMinute(0)
    }
    val state = rememberTimePickerState(initialHour = t.hour, initialMinute = t.minute, is24Hour = true)
    AlertDialog(
        onDismissRequest = onDismiss,
        confirmButton = { TextButton(onClick = { onPick("%02d:%02d".format(state.hour, state.minute)); onDismiss() }) { Text("Pilih") } },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Batal") } },
        text = { TimePicker(state = state) },
    )
}

/** Konfirmasi sebelum menghapus (aksi yang menghapus selalu dikonfirmasi). */
@Composable
fun ConfirmDelete(what: String, onDismiss: () -> Unit, onConfirm: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Hapus $what?") },
        confirmButton = { TextButton(onClick = { onConfirm(); onDismiss() }) { Text("Hapus", color = MaterialTheme.colorScheme.error) } },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Batal") } },
    )
}

data class SwipeAction(val label: String, val icon: ImageVector, val color: Color, val run: () -> Unit)

/** Bagian lebar baris yang harus digeser sebelum aksi jalan (sedikit di atas setengah). */
const val SWIPE_COMMIT = 0.55f

/** Batas lepas: aksi batal lagi kalau digeser balik di bawah ini (selisih dengan SWIPE_COMMIT = tidak bergetar bolak-balik). */
const val SWIPE_RELEASE = 0.45f

/** Tik ringan pertama ("mulai terasa") saat baris mulai digeser. */
const val SWIPE_HINT = 0.2f

/**
 * Baris dengan gestur geser (pola PWA di HP): kanan = aksi utama, kiri = aksi kedua (ubah / hapus).
 * Aksi baru jalan kalau baris digeser lewat SWIPE_COMMIT (55%) lalu dilepas — geser sedikit atau dikibas cepat
 * tidak dihitung. Getaran membantu merasakan posisinya: tik ringan saat mulai digeser (SWIPE_HINT), getar "batas
 * tercapai" + warna penuh saat lewat 55%, tik saat batal (digeser balik di bawah SWIPE_RELEASE), dan getar
 * konfirmasi saat dilepas & aksi jalan. Lepas sebelum batas = kembali.
 * Setiap aksi geser juga punya jalan lain lewat ketukan (lembar ubah / menu) dan aksi aksesibilitas.
 * enabled = false (Pengaturan → Tampilan → Geser baris untuk aksi): baris tidak bisa digeser, geserannya jatuh ke induk
 * (geser pindah tab); aksi aksesibilitas tetap ada.
 */
@Composable
fun SwipeRow(start: SwipeAction?, end: SwipeAction?, enabled: Boolean = true, content: @Composable () -> Unit) {
    val haptic = LocalHapticFeedback.current
    var width by remember { mutableFloatStateOf(0f) }
    var drag by remember { mutableFloatStateOf(0f) }
    var armed by remember { mutableStateOf(false) }
    var hinted by remember { mutableStateOf(false) }
    val drags = rememberDraggableState { d ->
        drag = (drag + d).coerceIn(if (end != null) -width else 0f, if (start != null) width else 0f)
        if (width <= 0f) return@rememberDraggableState
        val f = abs(drag) / width
        if (!hinted && f >= SWIPE_HINT) {
            hinted = true
            haptic.performHapticFeedback(HapticFeedbackType.SegmentFrequentTick)
        } else if (hinted && f < SWIPE_HINT / 2) {
            hinted = false
        }
        if (!armed && f >= SWIPE_COMMIT) {
            armed = true
            haptic.performHapticFeedback(HapticFeedbackType.GestureThresholdActivate)
        } else if (armed && f < SWIPE_RELEASE) {
            armed = false
            haptic.performHapticFeedback(HapticFeedbackType.SegmentTick)
        }
    }
    val a = if (drag > 0f) start else if (drag < 0f) end else null
    val progress = if (width > 0f) (abs(drag) / (width * SWIPE_COMMIT)).coerceIn(0f, 1f) else 0f
    val iconScale by animateFloatAsState(if (armed) 1.25f else 1f, label = "ikon geser")
    Box(
        Modifier
            .fillMaxWidth()
            .onSizeChanged { width = it.width.toFloat() }
            .semantics {
                customActions = listOfNotNull(
                    start?.let { CustomAccessibilityAction(it.label) { it.run(); true } },
                    end?.let { CustomAccessibilityAction(it.label) { it.run(); true } },
                )
            },
    ) {
        if (a != null) {
            val bg = lerp(MaterialTheme.colorScheme.surfaceContainerHigh, a.color, if (armed) 1f else progress * 0.45f)
            val fg = if (armed) Color.White else a.color
            Row(
                Modifier.matchParentSize().background(bg).padding(horizontal = 24.dp),
                horizontalArrangement = if (a == start) Arrangement.Start else Arrangement.End,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon(a.icon, null, Modifier.scale(iconScale), tint = fg)
                Text("  ${a.label}", color = fg)
            }
        }
        Box(
            Modifier
                .offset { IntOffset(drag.roundToInt(), 0) }
                .background(MaterialTheme.colorScheme.surfaceContainerLowest)
                .draggable(
                    drags,
                    Orientation.Horizontal,
                    enabled = enabled,
                    onDragStopped = {
                        val run = if (armed) (if (drag > 0f) start else end) else null
                        armed = false
                        hinted = false
                        if (run != null) haptic.performHapticFeedback(HapticFeedbackType.Confirm)
                        run?.run?.invoke()
                        animate(drag, 0f, animationSpec = spring(stiffness = Spring.StiffnessMediumLow)) { v, _ -> drag = v }
                    },
                ),
        ) { content() }
    }
}

/** Cari seperti di Mac (TextSearch di Client.swift): semua kata harus ada; huruf besar/kecil & aksen diabaikan. */
object TextSearch {
    private val marks = Regex("\\p{Mn}+")
    fun normalize(s: String): String = Normalizer.normalize(s.lowercase(Locale.ROOT), Normalizer.Form.NFD).replace(marks, "")
    fun matches(fields: List<String>, query: String): Boolean {
        val words = normalize(query).split(Regex("\\s+")).filter { it.isNotBlank() }
        if (words.isEmpty()) return true
        val text = fields.joinToString("\n") { normalize(it) }
        return words.all { text.contains(it) }
    }
}

/** Kolom cari berbentuk pil (gaya search bar iOS): teks 16sp (tidak memicu zoom), ✕ mengosongkan. */
@Composable
fun SearchField(query: String, onChange: (String) -> Unit, placeholder: String) {
    val c = MaterialTheme.colorScheme
    val focus = LocalFocusManager.current
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 4.dp).height(40.dp)
            .clip(RoundedCornerShape(20.dp)).background(c.surfaceContainerLowest).padding(start = 12.dp, end = 2.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(Icons.Outlined.Search, null, Modifier.size(18.dp), tint = c.onSurfaceVariant)
        Box(Modifier.weight(1f).padding(horizontal = 8.dp), contentAlignment = Alignment.CenterStart) {
            if (query.isEmpty()) Text(placeholder, color = c.onSurfaceVariant, fontSize = 16.sp, maxLines = 1)
            BasicTextField(
                query, onChange, Modifier.fillMaxWidth().semantics { contentDescription = placeholder },
                singleLine = true,
                textStyle = TextStyle(color = c.onSurface, fontSize = 16.sp),
                cursorBrush = SolidColor(c.primary),
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
                keyboardActions = KeyboardActions(onSearch = { focus.clearFocus() }),
            )
        }
        if (query.isNotEmpty()) {
            IconButton(onClick = { onChange("") }, Modifier.size(36.dp)) {
                Icon(Icons.Outlined.Close, "Kosongkan pencarian", Modifier.size(18.dp), tint = c.onSurfaceVariant)
            }
        }
    }
}

/** Pengelompokan daftar (Pengaturan → Tampilan). Bawaan: tanpa kelompok. */
enum class Grouping(val key: String, val label: String) {
    None("none", "Tanpa kelompok"),
    Day("day", "Hari"),
    Category("category", "Kategori");

    companion object {
        fun of(key: String) = entries.firstOrNull { it.key == key } ?: None
    }
}

/** key = kunci kelompok untuk urutan manual (kategori: nama kategori, "" = Tanpa kategori). */
data class Section<T>(val title: String, val items: List<T>, val key: String = title)

/**
 * Bagi daftar menjadi kelompok. day = tanggal "yyyy-MM-dd" (kosong = tanpa tanggal, paling bawah),
 * category = kategori (kosong = "Tanpa kategori", paling bawah). Urutan di dalam kelompok tetap.
 * order = urutan kelompok kategori buatan pengguna (`MainModel.groupOrders`); yang belum diurutkan tetap di posisi abjadnya.
 */
fun <T> sections(
    items: List<T>, g: Grouping, zone: ZoneId,
    day: (T) -> String, category: (T) -> String,
    noDay: String, newestFirst: Boolean = false, order: List<String> = emptyList(),
): List<Section<T>> = when (g) {
    Grouping.None -> listOf(Section("", items))
    Grouping.Day -> {
        val byDay = items.groupBy(day)
        val keys = byDay.keys.filter { it.isNotBlank() }.let { if (newestFirst) it.sortedDescending() else it.sorted() } +
            listOfNotNull(byDay.keys.firstOrNull { it.isBlank() })
        keys.map { k -> Section(if (k.isBlank()) noDay else Dates.friendlyDate(k, zone), byDay.getValue(k)) }
    }
    Grouping.Category -> {
        val byCat = items.groupBy { category(it).trim() }
        val keys = byCat.keys.filter { it.isNotBlank() }.sortedBy { it.lowercase() } + listOfNotNull(byCat.keys.firstOrNull { it.isBlank() })
        GroupOrder.apply(keys, order).map { k -> Section(k.ifBlank { "Tanpa kategori" }, byCat.getValue(k), key = k) }
    }
}

enum class GroupMove { Top, Up, Down, Bottom, Reset }

/**
 * Urutan manual kelompok (sama dengan `ManualOrder` di Client.swift Mac): daftar kunci, depan = lebih atas.
 * Kunci yang belum punya urutan (mis. kategori baru) tetap di posisi bawaannya; sisanya mengisi posisi sesuai urutan.
 */
object GroupOrder {
    fun <K> apply(keys: List<K>, order: List<K>): List<K> = apply(keys, order) { it }

    /** Juga untuk urutan manual baris (todo / pengingat) di dalam kelompoknya: [id] = kunci tiap item. */
    fun <T, K> apply(items: List<T>, order: List<K>, id: (T) -> K): List<T> {
        if (order.isEmpty()) return items
        val rank = HashMap<K, Int>()
        order.forEachIndexed { i, k -> rank.putIfAbsent(k, i) }
        val ranked = items.filter { id(it) in rank }.sortedBy { rank.getValue(id(it)) }.iterator()
        return items.map { if (id(it) in rank) ranked.next() else it }
    }

    /** Pindahkan satu kunci di daftar yang tampil. */
    fun <K> move(keys: List<K>, key: K, m: GroupMove): List<K> {
        val i = keys.indexOf(key)
        if (i < 0 || m == GroupMove.Reset) return keys
        val rest = keys.toMutableList().apply { removeAt(i) }
        val at = when (m) {
            GroupMove.Top -> 0
            GroupMove.Up -> maxOf(0, i - 1)
            GroupMove.Down -> minOf(rest.size, i + 1)
            else -> rest.size
        }
        return rest.apply { add(at, key) }
    }

    /** Simpan urutan kelompok yang tampil: dipindah ke belakang (urutan relatif lainnya tetap); kunci di luar [keep] dibuang. */
    fun <K> place(shown: List<K>, order: List<K>, keep: Set<K>): List<K> =
        order.filter { it !in shown && it in keep } + shown

    /** Kembalikan kelompok yang tampil ke urutan bawaan (abjad). */
    fun <K> reset(shown: List<K>, order: List<K>): List<K> = order.filter { it !in shown }
}

/**
 * Status seret ≡ di mode urutkan (satu daftar): kelompok yang sedang diseret, urutan sementaranya, baris yang diseret
 * & geserannya. Baris bertukar tempat saat digeser lewat setengah tinggi tetangganya; disimpan saat dilepas.
 */
class DragOrder {
    private var section by mutableStateOf<String?>(null)
    private var before: List<Long> = emptyList()
    private var ids by mutableStateOf<List<Long>>(emptyList())
    var dragging by mutableStateOf<Long?>(null)
        private set
    private var offset by mutableFloatStateOf(0f)
    private val heights = HashMap<Long, Int>()

    fun start(section: String, ids: List<Long>, id: Long) {
        this.section = section
        before = ids
        this.ids = ids
        dragging = id
        offset = 0f
    }

    /** Geser [dy] px; true = baris baru saja bertukar tempat (untuk getar tik). */
    fun drag(dy: Float): Boolean {
        val id = dragging ?: return false
        offset += dy
        val i = ids.indexOf(id)
        if (i < 0) return false
        val j = if (offset > 0 && i < ids.lastIndex) i + 1 else if (offset < 0 && i > 0) i - 1 else return false
        val h = heights[ids[j]] ?: return false
        if (kotlin.math.abs(offset) <= h / 2f) return false
        ids = ids.toMutableList().apply { removeAt(i); add(j, id) }
        offset += if (j > i) -h else h
        return true
    }

    /** Selesai menyeret: (urutan sebelum, urutan sesudah) kelompok itu, atau null kalau tidak sedang menyeret. */
    fun end(): Pair<List<Long>, List<Long>>? {
        if (dragging == null) return null
        val r = before to ids
        section = null
        dragging = null
        offset = 0f
        return r
    }

    /** Kelompok yang sedang diseret tampil dengan urutan sementaranya. */
    fun <T> arrange(s: Section<T>, id: (T) -> Long): Section<T> =
        if (dragging != null && s.key == section) s.copy(items = GroupOrder.apply(s.items, ids, id)) else s

    /** Modifier sel baris: catat tingginya; baris yang diseret mengikuti jari, melayang di atas yang lain. */
    fun modifier(id: Long): Modifier = Modifier.onSizeChanged { heights[id] = it.height }.then(
        if (dragging == id) Modifier.zIndex(1f).graphicsLayer { translationY = offset; shadowElevation = 12f } else Modifier,
    )
}

/** Kendali urutan satu baris di mode urutkan (`MainModel.rowSort`): posisi di kelompoknya, menu pindah & seret ≡. */
class RowSort(
    val index: Int, val count: Int, val custom: Boolean, val move: (GroupMove) -> Unit,
    val onDragStart: () -> Unit, val onDrag: (Float) -> Boolean, val onDragEnd: () -> Unit,
)

/** Isi menu tekan lama di mode urutkan (jalan lain selain seret ≡). */
@Composable
fun SortMenuItems(s: RowSort, close: () -> Unit) {
    val first = s.index <= 0
    val last = s.index >= s.count - 1
    fun pick(m: GroupMove) { close(); s.move(m) }
    DropdownMenuItem(text = { Text("Paling atas") }, enabled = !first, onClick = { pick(GroupMove.Top) })
    DropdownMenuItem(text = { Text("Naikkan") }, enabled = !first, onClick = { pick(GroupMove.Up) })
    DropdownMenuItem(text = { Text("Turunkan") }, enabled = !last, onClick = { pick(GroupMove.Down) })
    DropdownMenuItem(text = { Text("Paling bawah") }, enabled = !last, onClick = { pick(GroupMove.Bottom) })
    HorizontalDivider()
    DropdownMenuItem(text = { Text("Urutan bawaan (menurut waktu)") }, enabled = s.custom, onClick = { pick(GroupMove.Reset) })
}

/** Pegangan ≡ (pengganti ○ di mode urutkan): seret naik/turun, getar saat mulai & tiap bertukar tempat. */
@Composable
fun DragHandle(title: String, s: RowSort) {
    val haptic = LocalHapticFeedback.current
    val start by rememberUpdatedState(s.onDragStart)
    val drag by rememberUpdatedState(s.onDrag)
    val end by rememberUpdatedState(s.onDragEnd)
    Box(
        Modifier.size(48.dp).semantics { contentDescription = "Pindahkan “$title”" }.pointerInput(Unit) {
            detectVerticalDragGestures(
                onDragStart = { haptic.performHapticFeedback(HapticFeedbackType.GestureThresholdActivate); start() },
                onDragEnd = { end() },
                onDragCancel = { end() },
            ) { change, dy ->
                change.consume()
                if (drag(dy)) haptic.performHapticFeedback(HapticFeedbackType.SegmentFrequentTick)
            }
        },
        contentAlignment = Alignment.Center,
    ) { Icon(Icons.Outlined.DragHandle, null, tint = MaterialTheme.colorScheme.onSurfaceVariant) }
}

/** Bar di atas daftar selama mode urutkan: petunjuk + Tutup (bukan "Selesai" supaya tidak tertukar dengan filter Selesai). */
@Composable
fun SortBar(onDone: () -> Unit) {
    Row(Modifier.fillMaxWidth().padding(start = 32.dp, end = 16.dp), verticalAlignment = Alignment.CenterVertically) {
        Text("Seret ≡ untuk mengurutkan", Modifier.weight(1f), style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant)
        TextButton(onClick = onDone) { Text("Tutup") }
    }
}

/** Kelompok yang bisa diurutkan di satu tab (`MainModel.groupReorder`): kunci yang tampil + aksi pindah. */
class GroupReorder(val keys: List<String>, val custom: Boolean, val move: (String, GroupMove) -> Unit)

/** Status lipat kelompok satu tab: judul kelompok yang dilipat + aksi buka/tutup (`MainModel.folding`). */
class Folding(val collapsed: Set<String>, val toggle: (String) -> Unit)

/**
 * Isi LazyColumn per kelompok (gaya Muse / "inset grouped" iOS): judul kelompok kecil abu, lalu baris-baris dalam
 * satu kartu putih membulat; garis pemisah menjorok, tidak ada garis setelah baris terakhir. Ruang di bawah untuk ＋.
 */
fun <T> LazyListScope.sectioned(
    list: List<Section<T>>, key: (T) -> Any, folding: Folding? = null, reorder: GroupReorder? = null,
    itemModifier: (T) -> Modifier = { Modifier }, row: @Composable (T) -> Unit,
) {
    list.forEachIndexed { i, s ->
        // folding null = fitur lipat mati: judul biasa, semua kelompok terbuka.
        val closed = folding != null && s.title.isNotEmpty() && s.title in folding.collapsed
        if (s.title.isNotEmpty()) item(key = "kelompok-${s.key}") {
            SectionHeader(s.title, s.items.size, expanded = folding?.let { !closed }, onToggle = folding?.let { f -> { f.toggle(s.title) } },
                reorder = reorder?.takeIf { s.key in it.keys }?.let { r -> HeaderOrder(r.keys.indexOf(s.key), r.keys.size, r.custom) { m -> r.move(s.key, m) } })
        }
        else item(key = "jarak-$i") { Spacer(Modifier.height(8.dp)) }
        if (closed) return@forEachIndexed
        itemsIndexed(s.items, key = { _, it -> key(it) }) { j, it ->
            Column(itemModifier(it).groupedCell(j, s.items.size)) {
                row(it)
                if (j < s.items.size - 1) GroupDivider()
            }
        }
    }
    item(key = "ruang-bawah") { Spacer(Modifier.height(88.dp)) }
}

private val GroupRadius = 20.dp

/** Satu baris di kartu berkelompok: sudut atas membulat di baris pertama, sudut bawah di baris terakhir. */
@Composable
fun Modifier.groupedCell(index: Int, count: Int): Modifier {
    val top = if (index == 0) GroupRadius else 0.dp
    val bottom = if (index == count - 1) GroupRadius else 0.dp
    val shape = RoundedCornerShape(topStart = top, topEnd = top, bottomStart = bottom, bottomEnd = bottom)
    return this.padding(horizontal = 16.dp).clip(shape).background(MaterialTheme.colorScheme.surfaceContainerLowest)
}

@Composable
fun GroupDivider() = HorizontalDivider(Modifier.padding(start = 16.dp), color = MaterialTheme.colorScheme.outlineVariant.copy(alpha = 0.5f))

/** Kartu berkelompok untuk isi bebas (Pengaturan): judul kecil abu di atas, isi di kartu putih membulat. */
@Composable
fun GroupCard(title: String?, content: @Composable () -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        if (!title.isNullOrBlank()) {
            Text(title, Modifier.padding(start = 16.dp), style = MaterialTheme.typography.titleSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Column(
            Modifier.fillMaxWidth().clip(RoundedCornerShape(GroupRadius)).background(MaterialTheme.colorScheme.surfaceContainerLowest)
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) { content() }
    }
}

/** Tombol ikon bulat putih bergaris tipis (gaya Muse) untuk header: kembali, pengaturan, hapus chat. */
@Composable
fun RoundIconButton(icon: ImageVector, label: String, onClick: () -> Unit) {
    val c = MaterialTheme.colorScheme
    IconButton(
        onClick = onClick,
        modifier = Modifier.padding(horizontal = 4.dp).size(44.dp).clip(CircleShape).background(c.surfaceContainerLowest)
            .border(1.dp, c.outlineVariant.copy(alpha = 0.6f), CircleShape),
    ) { Icon(icon, label, Modifier.size(22.dp), tint = c.onSurface) }
}

/** Posisi satu kelompok untuk menu urutkan di judulnya. */
class HeaderOrder(val index: Int, val count: Int, val custom: Boolean, val move: (GroupMove) -> Unit)

/**
 * Judul kelompok. expanded/onToggle diisi = bisa dilipat: ketuk judul untuk buka/tutup, panah ⌄ / › di kanan.
 * reorder diisi = tekan lama judul → menu Paling atas / Naikkan / Turunkan / Paling bawah / Urutan bawaan (dengan getar).
 */
@OptIn(ExperimentalFoundationApi::class)
@Composable
fun SectionHeader(title: String, count: Int, expanded: Boolean? = null, onToggle: (() -> Unit)? = null, reorder: HeaderOrder? = null) {
    val c = MaterialTheme.colorScheme
    val haptic = LocalHapticFeedback.current
    var menu by remember { mutableStateOf(false) }
    val foldable = onToggle != null && expanded != null
    val openMenu = { haptic.performHapticFeedback(HapticFeedbackType.LongPress); menu = true }
    val tap = if (reorder != null && !foldable) {
        // Bukan tombol (ketuk tidak melakukan apa-apa), hanya tekan lama → menu urutkan.
        Modifier.clip(RoundedCornerShape(12.dp))
            .pointerInput(Unit) { detectTapGestures(onLongPress = { openMenu() }) }
            .semantics { onLongClick(label = "Urutkan kelompok") { openMenu(); true } }
    } else if (reorder != null) {
        Modifier.clip(RoundedCornerShape(12.dp))
            .combinedClickable(
                onClickLabel = if (expanded == true) "Tutup kelompok" else "Buka kelompok",
                onLongClickLabel = "Urutkan kelompok",
                onLongClick = openMenu,
                onClick = { onToggle?.invoke() },
            )
            .semantics { stateDescription = if (expanded == true) "Terbuka" else "Tertutup" }
    } else if (foldable) {
        Modifier.clip(RoundedCornerShape(12.dp))
            .clickable(onClickLabel = if (expanded == true) "Tutup kelompok" else "Buka kelompok", onClick = onToggle!!)
            .semantics { stateDescription = if (expanded == true) "Terbuka" else "Tertutup" }
    } else Modifier
    Row(
        Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, top = 8.dp).then(tap)
            .padding(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(title, Modifier.weight(1f), style = MaterialTheme.typography.titleSmall, color = c.onSurfaceVariant)
        Text("$count", style = MaterialTheme.typography.labelMedium, color = c.onSurfaceVariant)
        if (expanded != null) {
            val turn by animateFloatAsState(if (expanded) 0f else -90f, label = "panah-kelompok")
            Icon(Icons.Outlined.ExpandMore, null, Modifier.padding(start = 4.dp).size(18.dp).rotate(turn), tint = c.onSurfaceVariant)
        }
        if (reorder != null) Box {
            DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
                val first = reorder.index <= 0
                val last = reorder.index >= reorder.count - 1
                fun pick(m: GroupMove) { menu = false; reorder.move(m) }
                DropdownMenuItem(text = { Text("Paling atas") }, enabled = !first, onClick = { pick(GroupMove.Top) })
                DropdownMenuItem(text = { Text("Naikkan") }, enabled = !first, onClick = { pick(GroupMove.Up) })
                DropdownMenuItem(text = { Text("Turunkan") }, enabled = !last, onClick = { pick(GroupMove.Down) })
                DropdownMenuItem(text = { Text("Paling bawah") }, enabled = !last, onClick = { pick(GroupMove.Bottom) })
                HorizontalDivider()
                DropdownMenuItem(text = { Text("Urutan bawaan (abjad)") }, enabled = reorder.custom, onClick = { pick(GroupMove.Reset) })
            }
        }
    }
}

@Composable
fun Empty(text: String) {
    Column(Modifier.fillMaxWidth().padding(32.dp), horizontalAlignment = Alignment.CenterHorizontally) {
        Text(text, color = MaterialTheme.colorScheme.onSurfaceVariant, textAlign = TextAlign.Center)
    }
}

val DeleteIcon = Icons.Outlined.Delete
val DangerRed = Color(0xFFD93025)
val OkGreen = Color(0xFF1E8E3E)
