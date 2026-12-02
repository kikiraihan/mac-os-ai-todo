<script setup>
// Pengaturan format judul todo Meegle: centang = tampil, seret ≡ = urutan (mouse & sentuh; papan ketik: ↑/↓ di ≡).
import { computed, ref, watch } from 'vue'
import { titleParts, defaultTitleFormat, previewTitle } from '../meegleTitle'

const props = defineProps({ modelValue: { type: Object, default: null } })
const emit = defineEmits(['save'])

const copy = (f) => JSON.parse(JSON.stringify(f?.parts?.length ? f : defaultTitleFormat()))
const fmt = ref(copy(props.modelValue))
watch(() => props.modelValue, (v) => { if (dragging.value < 0) fmt.value = copy(v) })
const preview = computed(() => previewTitle(fmt.value))

const save = () => emit('save', JSON.parse(JSON.stringify(fmt.value)))

function move(from, to) {
  if (to < 0 || to >= fmt.value.parts.length || from === to) return
  const [p] = fmt.value.parts.splice(from, 1)
  fmt.value.parts.splice(to, 0, p)
}

// Seret lewat pointer events (sama untuk mouse & layar sentuh).
const list = ref(null)
const dragging = ref(-1)
function down(e, i) {
  dragging.value = i
  e.currentTarget.setPointerCapture(e.pointerId)
}
function over(e) {
  if (dragging.value < 0) return
  const rows = [...list.value.children]
  const to = rows.findIndex((r) => {
    const b = r.getBoundingClientRect()
    return e.clientY >= b.top && e.clientY < b.bottom
  })
  if (to >= 0 && to !== dragging.value) {
    move(dragging.value, to)
    dragging.value = to
  }
}
function up() {
  if (dragging.value < 0) return
  dragging.value = -1
  save()
}
function key(e, i) {
  const to = e.key === 'ArrowUp' ? i - 1 : e.key === 'ArrowDown' ? i + 1 : -1
  if (to < 0 || to >= fmt.value.parts.length) return
  e.preventDefault()
  move(i, to)
  save()
  requestAnimationFrame(() => list.value?.children[to]?.querySelector('.grip')?.focus())
}
</script>

<template>
  <div class="title-format">
    <p class="small muted">Format judul todo — centang yang ditampilkan, seret ≡ untuk mengubah urutan:</p>
    <ul ref="list" class="parts">
      <li v-for="(p, i) in fmt.parts" :key="p.part" :class="{ dragging: dragging === i }">
        <label class="check"><input v-model="p.show" type="checkbox" @change="save" /> {{ titleParts[p.part] }}</label>
        <button class="grip" type="button" :aria-label="`Pindahkan ${titleParts[p.part]} (panah atas/bawah)`"
          title="Seret untuk mengubah urutan" @pointerdown.prevent="down($event, i)" @pointermove="over" @pointerup="up"
          @pointercancel="up" @keydown="key($event, i)">≡</button>
      </li>
    </ul>
    <div class="owner-opts">
      <label>Nama owner
        <select v-model="fmt.owner" @change="save">
          <option value="full">Nama lengkap</option>
          <option value="first">Nama depan saja</option>
        </select>
      </label>
      <label class="check"><input v-model="fmt.hideSelf" type="checkbox" @change="save" /> Sembunyikan owner kalau itu saya</label>
    </div>
    <p class="hint">Contoh: <b>{{ preview }}</b><br />Judul todo Meegle langsung disesuaikan; detail todo tetap berisi info lengkap.</p>
  </div>
</template>

<style scoped>
.parts {
  list-style: none;
  margin: 8px 0;
  padding: 0;
  border: 1px solid var(--border);
  border-radius: 10px;
}
.parts li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 4px 4px 4px 12px;
  min-height: 40px;
  border-top: 1px solid var(--border);
}
.parts li:first-child {
  border-top: 0;
}
.parts li.dragging {
  background: var(--surface-2, var(--surface));
  opacity: 0.8;
}
.grip {
  border: 0;
  background: none;
  color: var(--muted);
  font-size: 20px;
  width: 40px;
  height: 40px;
  cursor: grab;
  touch-action: none;
}
.owner-opts {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 16px;
}
</style>
