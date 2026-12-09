// Uji klien Mac (Client.swift) terhadap server Go asli — jalan di Linux & macOS.
//   AITODO_URL=http://127.0.0.1:8099 AITODO_USER=admin AITODO_PASS=... [AITODO_ADMIN_PASS=...] ./client-check
// Dipakai oleh scripts/test-client.sh.
import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

let env = ProcessInfo.processInfo.environment
var failures = 0

func check(_ ok: Bool, _ what: String) {
    print((ok ? "✅ " : "❌ ") + what)
    if !ok { failures += 1 }
}

/// Jalankan panggilan async dan tunggu hasilnya.
func wait<T>(_ f: (@escaping (Result<T, APIError>) -> Void) -> Void) -> Result<T, APIError> {
    let sem = DispatchSemaphore(value: 0)
    var out: Result<T, APIError>!
    f { out = $0; sem.signal() }
    sem.wait()
    return out
}

// URL: https wajib kecuali localhost
check(ServerURL.normalize("todo.katili.dev")?.absoluteString == "https://todo.katili.dev", "normalisasi tanpa skema → https")
check(ServerURL.normalize("http://todo.katili.dev") == nil, "http ke host publik ditolak")
check(ServerURL.normalize("https://user:pw@todo.katili.dev") == nil, "URL dengan kredensial ditolak")
check(ServerURL.normalize("http://127.0.0.1:8080/")?.absoluteString == "http://127.0.0.1:8080", "http localhost boleh")

// Urutan manual (tahan ⌃ lalu seret di popover): item tanpa urutan tetap di posisi bawaannya
check(ManualOrder.apply([1, 2, 3, 4] as [Int64], order: [], id: { $0 }) == [1, 2, 3, 4], "urutan manual kosong → urutan bawaan")
check(ManualOrder.apply([1, 2, 3, 4] as [Int64], order: [4, 3, 2, 1], id: { $0 }) == [4, 3, 2, 1], "urutan manual dipakai")
check(ManualOrder.apply([1, 5, 2, 3] as [Int64], order: [3, 1, 2], id: { $0 }) == [3, 5, 1, 2],
      "item baru (tanpa urutan) tetap di posisi bawaannya")
let placed = ManualOrder.place([3, 1], in: [9, 1, 7, 3, 8], keep: [1, 3, 7, 9])
check(placed == [9, 7, 3, 1], "simpan urutan kelompok: kelompok lain tetap, id yang hilang dibuang (\(placed))")
check(ManualOrder.reset([3, 1], in: [9, 3, 1]) == [9], "kembalikan kelompok ke urutan bawaan")
// Urutan kelompok kategori (kunci = nama, "" = Tanpa kategori): kategori baru tetap di posisi abjadnya
check(ManualOrder.apply(["Kerja", "Lok", "Pribadi", ""], order: ["Pribadi", "", "Kerja"], id: { $0 }) == ["Pribadi", "Lok", "", "Kerja"],
      "urutan kelompok: yang belum diurutkan tetap di posisi bawaan")
check(ManualOrder.place(["Lok", "Kerja"], in: ["Kerja", "Pribadi", "Lama"], keep: ["Kerja", "Lok", "Pribadi"]) == ["Pribadi", "Lok", "Kerja"],
      "simpan urutan kelompok; kategori yang sudah hilang dibuang")

// Kelompok bisa dilipat di popover (Pengaturan → Umum), sama dengan Android
let foldKey = GroupFolding.key("todo", "Kantor")
check(foldKey == "todo:Kantor", "kunci kelompok = tab:judul")
check(GroupFolding.state(enabled: false, searching: false, collapsed: [foldKey], key: foldKey) == nil, "fitur mati → judul biasa (tidak bisa dilipat)")
check(GroupFolding.state(enabled: true, searching: false, collapsed: [foldKey], key: foldKey) == true, "kelompok terlipat")
check(GroupFolding.state(enabled: true, searching: false, collapsed: [], key: foldKey) == false, "kelompok terbuka")
check(GroupFolding.state(enabled: true, searching: true, collapsed: [foldKey], key: foldKey) == nil, "sedang mencari → semua kelompok terbuka")
check(GroupFolding.toggled(GroupFolding.toggled([], foldKey), foldKey).isEmpty && GroupFolding.toggled([], foldKey) == [foldKey],
      "klik judul = lipat / buka")
check(GroupFolding.key("note", "Kantor") != foldKey, "kelompok bernama sama di tab lain dilipat terpisah")

// Todo hasil impor (Meegle): field external terbaca, server lama (tanpa field) tetap terbaca, tautan hanya https.
let extJSON = #"{"id":1,"title":"Halaman login","notes":"","status":"open","priority":"normal","list":"Meegle","dueDate":"","dueTime":"","external":[{"provider":"meegle","key":"STORY-1","url":"https://project.example.com/1"},{"provider":"meegle","url":"javascript:alert(1)"}]}"#
let extTodo = try? JSONDecoder().decode(Todo.self, from: Data(extJSON.utf8))
check(extTodo?.external?.first?.label == "Meegle STORY-1" && extTodo?.external?.first?.link != nil, "todo impor: label & tautan Meegle")
check(extTodo?.external?.last?.link == nil && extTodo?.external?.last?.label == "Meegle", "tautan bukan https diabaikan")
let oldJSON = #"{"id":2,"title":"x","notes":"","status":"open","priority":"normal","list":"","dueDate":"","dueTime":""}"#
check((try? JSONDecoder().decode(Todo.self, from: Data(oldJSON.utf8)))?.external == nil, "todo tanpa external (server lama) tetap terbaca")

// Pintasan papan ketik (Pengaturan → Pintasan): bawaan, simpan, validasi, pencocokan
let defKeys = Shortcuts.resolve([:])
check(defKeys[.toggleChat]?.display == "⌥⌘T" && defKeys[.newItem]?.display == "⌘N" && defKeys[.nextTab]?.display == "⌃⇥",
      "pintasan bawaan sama dengan sebelumnya (⌥⌘T, ⌘N, ⌃⇥)")
check(Shortcuts.resolve([:], chatHotkeyOff: true)[.toggleChat] == nil, "sakelar lama ⌥⌘T mati → pintasan asisten kosong")
check(Shortcuts.resolve(["toggleChat": ""])[.toggleChat] == nil, "\"\" = pintasan dimatikan")
let kc = KeyCombo(keyCode: 0x29, chars: ";", mods: KeyCombo.command | KeyCombo.shift)
check(KeyCombo(stored: kc.stored) == kc && kc.display == "⇧⌘;", "simpan & baca ulang pintasan (\(kc.stored))")
check(Shortcuts.resolve(["search": kc.stored])[.search] == kc, "pintasan tersimpan dipakai")
check(Shortcuts.validate(KeyCombo(keyCode: 0x2D, chars: "n", mods: 0), for: .search, in: defKeys) != nil, "tanpa ⌘/⌃ ditolak")
check(Shortcuts.validate(KeyCombo(keyCode: 0x08, chars: "c", mods: KeyCombo.command), for: .search, in: defKeys) != nil, "⌘C (Salin) ditolak")
check(Shortcuts.validate(KeyCombo(keyCode: 0x2D, chars: "n", mods: KeyCombo.command), for: .search, in: defKeys) != nil,
      "bentrok dengan pintasan lain ditolak")
check(Shortcuts.validate(KeyCombo(keyCode: 0x2D, chars: "n", mods: KeyCombo.command), for: .newItem, in: defKeys) == nil,
      "pintasan yang sama untuk aksinya sendiri boleh")
check(Shortcuts.validate(KeyCombo(keyCode: 0x60, chars: "x", mods: 0), for: .search, in: defKeys) == nil, "F5 tanpa modifier boleh")
check(Shortcuts.action(keyCode: 0x13, mods: KeyCombo.command, in: defKeys) == .tabTodo, "⌘2 → tab Todo")
check(Shortcuts.action(keyCode: 0x11, mods: KeyCombo.command | KeyCombo.option, in: defKeys) == nil, "pintasan global tidak dicocokkan lokal")

// Cari di popover: semua kata harus ada (urutan bebas), abaikan huruf besar/kecil & aksen
let sTodo = Todo(id: 1, title: "Meeting Singapay dengan Irish", notes: "bahas split payment", status: "open",
                 priority: "", list: "Kerja", dueDate: "", dueTime: "")
check(TextSearch.matches(sTodo, query: ""), "cari kosong → semua cocok")
check(TextSearch.matches(sTodo, query: "  singapay  "), "cari judul, abaikan huruf besar & spasi")
check(TextSearch.matches(sTodo, query: "payment split"), "cari di detail, urutan kata bebas")
check(TextSearch.matches(sTodo, query: "kerja irish"), "cari kategori + judul")
check(!TextSearch.matches(sTodo, query: "singapay biller"), "satu kata tidak ada → tidak cocok")
check(TextSearch.matches(["Café Kopi"], query: "cafe"), "aksen diabaikan")
check(ChatCommand.isClear(" /Clear\n"), "perintah /clear dikenali (spasi & huruf besar diabaikan)")
check(!ChatCommand.isClear("/clear semua") && !ChatCommand.isClear("clear"), "selain /clear persis → pesan biasa")
let sRem = Reminder(id: 2, todoId: 1, title: "Siapkan bahan", message: "slide demo", nextFireAt: "", active: true, scheduleText: "Tiap hari 08:00")
check(TextSearch.matches(sRem, todoTitle: sTodo.title, query: "singapay"), "pengingat cocok lewat judul todo terkait")
check(TextSearch.matches(sRem, query: "demo tiap"), "pengingat: cari pesan & jadwal")
check(!TextSearch.matches(sRem, query: "singapay"), "tanpa judul todo terkait → tidak cocok")

guard let base = ServerURL.normalize(env["AITODO_URL"] ?? ""), let user = env["AITODO_USER"], let pass = env["AITODO_PASS"] else {
    print("set AITODO_URL, AITODO_USER, AITODO_PASS"); exit(2)
}

let api = APIClient()
// Password akun admin (terpisah) tidak boleh membuka akun pengguna dengan username sama.
if let adminPass = env["AITODO_ADMIN_PASS"] {
    let r = wait { api.loginDevice(base: base, username: user, password: adminPass, device: "Tes", completion: $0) }
    if case .failure(.server(401, _)) = r { check(true, "password admin → ditolak di login pengguna") }
    else { check(false, "password admin → ditolak di login pengguna (\(r))") }
}
let bad = wait { api.loginDevice(base: base, username: user, password: "salah-sekali-ya", device: "Tes", completion: $0) }
if case .failure(.server(401, _)) = bad { check(true, "password salah → 401") } else { check(false, "password salah → 401 (\(bad))") }

guard case .success(let login) = wait({ api.loginDevice(base: base, username: user, password: pass, device: "MacBook Tes", completion: $0) }) else {
    print("login gagal"); exit(1)
}
check(login.token.hasPrefix("ait_"), "login perangkat mengembalikan token")
api.configure(base: base, token: login.token)

guard case .success(let me) = wait(api.me) else { print("me gagal"); exit(1) }
check(me.user.username == user, "GET /me (zona \(me.timezone))")
check(me.ai != nil, "GET /me menyertakan info model AI")
guard case .success(let prefRes) = wait({ api.setDefaultModel(0, $0) }) else { print("setDefaultModel gagal"); exit(1) }
check((prefRes.prefs.defaultModelId ?? 0) == 0, "PUT /me/prefs defaultModelId=0")
let badModel = wait { api.setDefaultModel(999_999, $0) }
if case .failure(.server(400, _)) = badModel { check(true, "PUT /me/prefs model tidak ada → 400") }
else { check(false, "PUT /me/prefs model tidak ada → 400 (\(badModel))") }
let tz = Clock.zone(me.timezone)

let now = Date()
var cal = Calendar(identifier: .gregorian); cal.timeZone = tz
let today = Clock.ymd(now, tz)
let tomorrow = Clock.ymd(cal.date(byAdding: .day, value: 1, to: now)!, tz)
let yesterday = Clock.ymd(cal.date(byAdding: .day, value: -1, to: now)!, tz)

guard case .success(let r0) = wait(api.openTodos) else { print("todos gagal"); exit(1) }
let rev0 = r0.rev

// long-poll harus bangun saat ada perubahan dari "perangkat lain"
let sem = DispatchSemaphore(value: 0)
var pollRev: Int64 = 0
let pollStart = Date()
api.changes(since: rev0) { r in if case .success(let v) = r { pollRev = v.rev }; sem.signal() }
Thread.sleep(forTimeInterval: 0.5)

guard case .success(let t1) = wait({ api.createTodo(title: "Telpon bengkel (tes Mac)", dueDate: tomorrow, dueTime: "09:00", $0) }) else { print("create gagal"); exit(1) }
_ = sem.wait(timeout: .now() + 10)
check(pollRev > rev0 && Date().timeIntervalSince(pollStart) < 8, "long-poll bangun saat todo dibuat")

_ = wait { api.createTodo(title: "Bayar listrik (tes Mac)", dueDate: yesterday, dueTime: "", $0) }
_ = wait { api.createTodo(title: "Beli galon (tes Mac)", dueDate: today, dueTime: "", $0) }

guard case .success(let r1) = wait(api.openTodos) else { exit(1) }
let buckets = TodoBuckets(r1.todos, now: now, tz: tz)
check(buckets.overdue.contains { $0.title.hasPrefix("Bayar listrik") }, "kelompok terlambat")
check(buckets.today.contains { $0.title.hasPrefix("Beli galon") }, "kelompok hari ini")
check(buckets.upcoming.contains { $0.id == t1.todo.id }, "kelompok akan datang")
check(buckets.badge >= 2, "badge = hari ini + terlambat (\(buckets.badge))")
check(buckets.upcomingByDay.first?.date == tomorrow && buckets.upcomingByDay.first?.todos.contains { $0.id == t1.todo.id } == true,
      "tampilan Semua: todo mendatang dikelompokkan per tanggal")
check(buckets.total == buckets.badge + buckets.upcoming.count + buckets.noDate.count, "jumlah semua todo terbuka")

// asisten tanpa AI: shortcut membuat pengingat lewat chat tidak mungkin, jadi pakai /todo + undo
guard case .success(let rep) = wait({ api.chat("/todo tes dari Mac", $0) }) else { print("chat gagal"); exit(1) }
check(rep.batch?.status == "applied" && rep.batch?.undoable == true, "chat /todo → kartu aksi bisa di-undo")
check(rep.batch?.items.first?.viewTarget?.kind == "todo" && (rep.batch?.items.first?.viewTarget?.id ?? 0) > 0,
      "kartu aksi menunjuk todo yang dibuat (tombol Lihat)")
if let b = rep.batch, case .success(let u) = wait({ api.batch(b.id, "undo", $0) }) {
    check(u.batch.status == "undone", "undo dari Mac")
} else { check(false, "undo dari Mac") }
guard case .success(let hist) = wait(api.chatHistory) else { exit(1) }
check(hist.messages.count >= 2 && !hist.batches.isEmpty, "riwayat chat + kartu aksi")

// Pengurai Server-Sent Events (chat mengalir): potongan bebas, komentar ping diabaikan, \r\n juga boleh
var sse = SSEParser()
let sseRaw = ": ping\n\nevent: delta\ndata: {\"text\":\"Ha\"}\n\nevent: delta\r\ndata: {\"text\":\"lo 😀\"}\r\n\r\nevent: reset\ndata: {}\n\n"
var sseEvents: [SSEParser.Event] = []
for b in Array(sseRaw.utf8) { sseEvents += sse.feed(Data([b])) } // byte demi byte (emoji terpotong di tengah)
check(sseEvents == [.init(name: "delta", data: "{\"text\":\"Ha\"}"), .init(name: "delta", data: "{\"text\":\"lo 😀\"}"),
                    .init(name: "reset", data: "{}")], "pengurai SSE: event utuh walau datang byte demi byte (\(sseEvents.count))")

// Chat mengalir (POST /api/chat/stream): event pesan pengguna tersimpan, lalu hasil akhir sama dengan chat biasa
var streamEvents: [ChatStreamEvent] = []
let streamed = wait { (c: @escaping (Result<ChatReply, APIError>) -> Void) in
    api.chatStream("/todo tes mengalir dari Mac", onEvent: { streamEvents.append($0) }, c)
}
if case .success(let sr) = streamed {
    check(sr.batch?.status == "applied" && sr.assistant.role == "assistant", "chat mengalir → hasil akhir + kartu aksi")
    check(streamEvents.first == .user(id: sr.user.id), "chat mengalir → event pesan pengguna tersimpan dulu")
} else { check(false, "chat mengalir: \(streamed)") }
if case .failure(.server(400, let m)) = wait({ (c: @escaping (Result<ChatReply, APIError>) -> Void) in api.chatStream("   ", onEvent: { _ in }, c) }) {
    check(!m.isEmpty, "chat mengalir: pesan kosong ditolak sebelum stream (\(m))")
} else { check(false, "chat mengalir: pesan kosong ditolak") }

// WhatsApp (Pengaturan → WhatsApp): pemisah nomor, dan server tanpa WAHA menolak nomor
check(WhatsAppNumbers.split("0812 3456 7890, +62 857-1111-2222;\n 081311112222 ,") == ["0812 3456 7890", "+62 857-1111-2222", "081311112222"],
      "pisah nomor WhatsApp (koma / titik koma / baris baru)")
check(WhatsAppNumbers.join(["6281234567890", "6285711112222"]) == "+6281234567890, +6285711112222", "nomor tersimpan → teks kolom")
// Grup WhatsApp: server lama tanpa "groups" tetap terbaca; saklar grup & grup tujuan terbaca.
if let wi = try? JSONDecoder().decode(WhatsAppInfo.self, from: Data(#"{"enabled":true}"#.utf8)) {
    check(wi.enabled && wi.groups == nil, "WhatsAppInfo server lama")
} else { check(false, "WhatsAppInfo server lama") }
if let wi = try? JSONDecoder().decode(WhatsAppInfo.self, from: Data(#"{"enabled":true,"groups":true,"maxGroups":3}"#.utf8)) {
    check(wi.groups == true && wi.maxGroups == 3, "WhatsAppInfo dengan grup")
} else { check(false, "WhatsAppInfo dengan grup") }
check(WhatsAppGroupGuide.steps.contains("Undang lewat tautan"), "panduan grup WhatsApp")
if case .success(let meWA) = wait(api.me) {
    check(meWA.whatsapp?.enabled == false && meWA.prefs.waMorningTime == "09:00" && meWA.prefs.waEveningTime == "21:00"
          && meWA.prefs.waReminders == true && meWA.prefs.waNumbers == [], "bawaan WhatsApp: mati di server, 09:00 / 21:00, pengingat nyala")
    check(meWA.whatsapp?.groups == false && meWA.prefs.waGroups == [] && meWA.prefs.waGroupContent == false,
          "bawaan grup WhatsApp: tidak ada grup, isi di grup disembunyikan")
} else { check(false, "GET /me (WhatsApp)") }
if case .failure(.server(400, let m)) = wait({ api.saveWhatsApp(numbers: ["0812 3456 7890"], morning: "09:00", evening: "21:00", reminders: true, $0) }) {
    check(m.contains("WhatsApp"), "server tanpa WAHA menolak nomor WhatsApp (\(m))")
} else { check(false, "server tanpa WAHA menolak nomor WhatsApp") }
if case .success(let r) = wait({ api.saveWhatsApp(numbers: [], morning: "08:30", evening: "", reminders: false, $0) }) {
    check(r.prefs.waMorningTime == "08:30" && r.prefs.waEveningTime == "" && r.prefs.waReminders == false, "simpan jam & pengingat WhatsApp")
} else { check(false, "simpan jam & pengingat WhatsApp") }
if case .success(let r) = wait({ api.saveWhatsApp(numbers: [], morning: "08:30", evening: "", reminders: false, groupContent: true, $0) }) {
    check(r.prefs.waGroups == [] && r.prefs.waGroupContent == true, "simpan pilihan isi di grup WhatsApp")
} else { check(false, "simpan pilihan isi di grup WhatsApp") }
if case .failure(.server(400, _)) = wait({ api.keepWhatsAppGroups(["120363000000000001@g.us"], $0) }) {
    check(true, "ID grup tidak bisa ditambah langsung")
} else { check(false, "ID grup tidak bisa ditambah langsung") }
if case .failure(.server(let code, _)) = wait({ api.joinWhatsAppGroup(link: "https://chat.whatsapp.com/AbCdEf1234567890", $0) }) {
    check(code == 501, "server tanpa WAHA menolak tambah grup (\(code))")
} else { check(false, "server tanpa WAHA menolak tambah grup") }

// hapus riwayat chat (tombol tempat sampah di popover)
if case .success = wait(api.clearChat), case .success(let empty) = wait(api.chatHistory) {
    check(empty.messages.count == 0 && empty.batches.isEmpty, "hapus riwayat chat → riwayat & kartu aksi kosong")
} else { check(false, "hapus riwayat chat") }

// rencana notifikasi: tenggat todo besok 09:00 → 08:50
guard case .success(let up) = wait({ api.upcoming(hours: 48, $0) }) else { exit(1) }
let plan = NotificationPlan.build(occurrences: up.occurrences, todos: r1.todos, prefs: me.prefs, tz: tz, now: now)
let due = plan.first { $0.todoId == t1.todo.id }
check(due.map { Clock.hm($0.fireAt, tz) == "08:50" } ?? false, "notifikasi tenggat dijadwalkan 10 menit sebelumnya")

// pengingat: yang terkait todo (ikon 🔔 di baris todo) vs pengingat lepas (tab Pengingat)
let onceAt = Clock.ymd(now.addingTimeInterval(86400), tz) + "T07:30"
for (title, todo) in [("Minum obat", nil), ("Ingat telpon bengkel", t1.todo.id)] as [(String, Int64?)] {
    var body: [String: Any] = ["title": title, "schedule": ["kind": "once", "at": onceAt]]
    if let todo { body["todoId"] = todo }
    if case .failure(let e) = wait({ api.raw("POST", "/reminders", body: body, completion: $0) }) { check(false, "buat pengingat: \(e)") }
}
if case .success(let rs) = wait(api.reminders) {
    let loose = rs.reminders.first { $0.title == "Minum obat" }
    let linked = rs.reminders.first { $0.title == "Ingat telpon bengkel" }
    check(loose?.todoId == nil && loose?.active == true && !(loose?.nextFireAt.isEmpty ?? true)
          && !(loose?.scheduleText.isEmpty ?? true), "pengingat lepas: tanpa todo, aktif, ada jadwal")
    check(linked?.todoId == t1.todo.id, "pengingat terkait todo membawa todoId")
    check(loose?.schedule?.kind == "once" && loose?.schedule?.at == onceAt && loose?.ended == false, "jadwal pengingat terbaca")
    // kelola pengingat dari Pengaturan → Pengingat / tab Pengingat popover
    if let loose {
        if case .success(let p) = wait({ api.updateReminder(loose.id, ["active": false], $0) }) {
            check(!p.reminder.active && p.reminder.nextFireAt.isEmpty, "tandai selesai (nonaktif)")
        } else { check(false, "tandai selesai pengingat") }
        if case .success(let p) = wait({ api.updateReminder(loose.id, ["active": true], $0) }) {
            check(p.reminder.active && !p.reminder.nextFireAt.isEmpty, "aktifkan lagi")
        } else { check(false, "aktifkan lagi pengingat") }
        let daily = ReminderSchedule(kind: "daily", time: "07:15", every: 1)
        if case .success(let p) = wait({ api.updateReminder(loose.id, ["title": "Minum obat pagi", "todoId": t1.todo.id,
                                                                        "schedule": daily.body], $0) }) {
            check(p.reminder.title == "Minum obat pagi" && p.reminder.todoId == t1.todo.id && p.reminder.schedule?.kind == "daily"
                  && p.reminder.schedule?.time == "07:15", "ubah judul, kaitkan ke todo, jadwal harian")
        } else { check(false, "ubah pengingat") }
        let past = ReminderSchedule(kind: "once", at: Clock.ymd(now.addingTimeInterval(-86400), tz) + "T07:00")
        if case .failure = wait({ api.updateReminder(loose.id, ["schedule": past.body], $0) }) {
            check(true, "jadwal yang sudah lewat ditolak server")
        } else { check(false, "jadwal yang sudah lewat ditolak server") }
        if case .success = wait({ api.deleteReminder(loose.id, $0) }), case .success(let rs2) = wait(api.reminders) {
            check(!rs2.reminders.contains { $0.id == loose.id }, "hapus pengingat")
        } else { check(false, "hapus pengingat") }
    }
    let weekly = ReminderSchedule(kind: "weekly", time: "18:00", every: 1, weekdays: [1, 3, 5])
    if case .success(let c) = wait({ api.createReminder(["title": "Olahraga", "schedule": weekly.body], $0) }) {
        check(c.reminder.active && c.reminder.todoId == nil && c.reminder.schedule?.weekdays == [1, 3, 5], "buat pengingat mingguan")
        _ = wait({ api.deleteReminder(c.reminder.id, $0) })
    } else { check(false, "buat pengingat mingguan") }
} else { check(false, "daftar pengingat") }

// ubah todo dari tab Manual (mode ubah ⌥)
if case .success(let ed) = wait({ api.updateTodo(t1.todo.id, ["title": "Telpon bengkel (diubah)", "list": "Rumah",
                                                             "dueDate": today, "dueTime": "14:30", "priority": "high"], $0) }) {
    check(ed.todo.title == "Telpon bengkel (diubah)" && ed.todo.list == "Rumah" && ed.todo.dueDate == today
          && ed.todo.dueTime == "14:30" && ed.todo.priority == "high", "ubah judul, kategori, tanggal, jam, prioritas")
} else { check(false, "ubah todo") }
if case .success(let ed) = wait({ api.updateTodo(t1.todo.id, ["dueDate": "", "dueTime": ""], $0) }) {
    check(ed.todo.dueDate.isEmpty && ed.todo.dueTime.isEmpty && ed.todo.list == "Rumah", "hapus tenggat, kolom lain tetap")
} else { check(false, "hapus tenggat") }
if case .failure = wait({ api.updateTodo(t1.todo.id, ["title": "  "], $0) }) {
    check(true, "judul kosong ditolak server")
} else { check(false, "judul kosong ditolak server") }

// selesaikan todo
if case .success(let done) = wait({ api.complete(todo: t1.todo.id, $0) }) {
    check(done.todo.status == "done", "tandai selesai")
} else { check(false, "tandai selesai") }
if case .success(let d) = wait({ api.todos(status: "done", $0) }) {
    check(d.todos.first { $0.id == t1.todo.id }.map { !($0.completedAt ?? "").isEmpty } ?? false, "daftar Selesai membawa completedAt")
} else { check(false, "daftar todo selesai") }

// kelola todo lengkap (tab Todo di Pengaturan Mac)
if case .success(let d) = wait({ api.todos(status: "done", $0) }) {
    check(d.todos.contains { $0.id == t1.todo.id }, "daftar todo selesai")
} else { check(false, "daftar todo selesai") }
if case .success(let ro) = wait({ api.reopen(todo: t1.todo.id, $0) }) {
    check(ro.todo.status == "open", "buka lagi todo selesai")
} else { check(false, "buka lagi todo selesai") }
if case .success(let full) = wait({ api.createTodo(["title": "Tes lengkap Mac", "notes": "catatan", "list": "Kantor",
                                                     "priority": "low", "dueDate": tomorrow, "dueTime": "07:15"], $0) }) {
    let t = full.todo
    check(t.notes == "catatan" && t.list == "Kantor" && t.priority == "low" && t.dueTime == "07:15", "buat todo dengan kolom lengkap")
    if case .success = wait({ api.deleteTodo(t.id, $0) }), case .success(let open) = wait(api.openTodos) {
        check(!open.todos.contains { $0.id == t.id }, "hapus todo")
    } else { check(false, "hapus todo") }
} else { check(false, "buat todo dengan kolom lengkap") }
_ = wait { api.complete(todo: t1.todo.id, $0) }
if case .success(let a) = wait(api.archiveDone), case .success(let d2) = wait({ api.todos(status: "done", $0) }) {
    check(a.archived >= 1 && d2.todos.isEmpty, "arsipkan semua yang selesai (\(a.archived))")
} else { check(false, "arsipkan yang selesai") }

// ingatan AI (tab Ingatan di Pengaturan Mac)
guard case .success(let m0) = wait(api.memories) else { print("ingatan gagal"); exit(1) }
check(m0.limits["profile"] ?? 0 > 0 && m0.maxEntry > 0, "GET /memory: batas & pemakaian")
if case .success(let added) = wait({ api.addMemory(target: "profile", content: "Suka kopi tanpa gula", $0) }) {
    check(added.memory.target == "profile" && added.memory.source == "manual", "tambah ingatan")
    if case .success(let upd) = wait({ api.updateMemory(added.memory.id, content: "Suka kopi susu", $0) }) {
        check(upd.memory.content == "Suka kopi susu", "ubah ingatan")
    } else { check(false, "ubah ingatan") }
    if case .success(let md) = wait(api.exportMemory) { check(md.contains("Suka kopi susu"), "ekspor ingatan .md") }
    else { check(false, "ekspor ingatan .md") }
    guard case .success(let m1) = wait(api.memories) else { exit(1) }
    check(m1.items("profile").count == m0.items("profile").count + 1 && (m1.usage["profile"] ?? 0) > 0, "daftar ingatan per bagian")
    if case .success = wait({ api.deleteMemory(added.memory.id, $0) }) {
        guard case .success(let m2) = wait(api.memories) else { exit(1) }
        check(!m2.memories.contains { $0.id == added.memory.id }, "hapus ingatan")
    } else { check(false, "hapus ingatan") }
} else { check(false, "tambah ingatan") }
if case .failure(.server(400, let msg)) = wait({ api.addMemory(target: "notes", content: "password wifi: rahasia123", $0) }) {
    check(!msg.isEmpty, "ingatan berisi rahasia ditolak (\(msg))")
} else { check(false, "ingatan berisi rahasia ditolak") }

// catatan (tab Catatan): tambah (judul otomatis dari link), sematkan, cari, hapus
if case .success(let created) = wait({ api.createNote(["content": "https://contoh.id/resep\n- cabai", "list": "Link"], $0) }) {
    check(created.note.title == "https://contoh.id/resep" && !created.note.pinned, "tambah catatan (judul otomatis)")
    if case .success(let upd) = wait({ api.updateNote(created.note.id, ["pinned": true, "title": "Resep sambal"], $0) }) {
        check(upd.note.pinned && upd.note.title == "Resep sambal" && upd.note.content.contains("cabai"), "ubah & sematkan catatan")
    } else { check(false, "ubah & sematkan catatan") }
    guard case .success(let ns) = wait(api.notes) else { exit(1) }
    check(ns.notes.first?.id == created.note.id, "GET /notes: yang disematkan paling atas")
    check(ns.notes.first.map { TextSearch.matches($0, query: "SAMBAL link") } == true, "cari catatan (judul + kategori)")
    if case .success = wait({ api.deleteNote(created.note.id, $0) }),
       case .success(let after) = wait(api.notes) {
        check(!after.notes.contains { $0.id == created.note.id }, "hapus catatan")
    } else { check(false, "hapus catatan") }
} else { check(false, "tambah catatan (judul otomatis)") }
if case .failure(.server(400, _)) = wait({ api.createNote(["title": " "], $0) }) { check(true, "catatan kosong ditolak") }
else { check(false, "catatan kosong ditolak") }
check(defKeys[.tabNotes]?.display == "⌘4", "pintasan tab Catatan bawaan ⌘4")

// pembaruan aplikasi lewat server: server tes tidak diatur (GITHUB_RELEASE_REPO kosong) → 501 berpesan
if case .failure(.server(501, let msg)) = wait(api.macRelease) {
    check(msg.contains("GITHUB_RELEASE_REPO"), "pembaruan lewat server belum diatur → 501")
} else { check(false, "pembaruan lewat server belum diatur → 501") }
if case .failure(.server(404, _)) = wait({ api.macDownload("lain.txt", $0) }) { check(true, "unduh file rilis asing ditolak") }
else { check(false, "unduh file rilis asing ditolak") }

// Sinkron otomatis Meegle: meegle-cli palsu (skrip shell) → MeegleCLI.collect → POST /integrations/meegle/sync.
check(MeegleCLI.command(["auth", "it's"]) == "'meegle' 'auth' 'it'\\''s'", "argumen meegle dikutip aman")
check(MeegleCLI.host(fromAuthStatus: Data(#"{"authenticated":true,"host":"meegle.com"}"#.utf8)) == "meegle.com", "host dari auth status")
check(MeegleCLI.host(fromAuthStatus: Data(#"{"authenticated":false,"host":"meegle.com"}"#.utf8)) == nil, "belum login → tanpa host")
check(MeegleCLI.itemCount(["data": ["list": [1, 2]]]) == 2 && MeegleCLI.itemCount(["list": []]) == 0, "hitung item halaman")
let fakeDir = FileManager.default.temporaryDirectory.appendingPathComponent("meegle-fake-\(getpid())")
try? FileManager.default.createDirectory(at: fakeDir, withIntermediateDirectories: true)
let fakeScript = #"""
#!/bin/bash
case "$*" in
  "auth status --format json") [ -f "$(dirname "$0")/logged-out" ] && { echo '{"authenticated":false}'; exit 1; }
    echo '{"authenticated":true,"host":"meegle.com"}' ;;
  *"--action todo --page-num 1"*) echo '{"list":[{"work_item_info":{"work_item_id":901,"work_item_name":"Rapat sprint","work_item_type_key":"story","project_simple_name":"tim"},"updated_at":1},{"node_info":{"node_name":"Dev","node_state_key":"node_dev_902"},"project_key":"p9","work_item_info":{"work_item_id":902,"work_item_name":"Perbaiki bug","work_item_type_key":"issue"},"updated_at":1}],"total":2}' ;;
  "workitem get --work-item-id 902 --project-key p9 --fields [\"priority\"] --format json") echo '{"work_item_attribute":{"work_item_id":"902","owned_project":{"simple_name":"tim"}},"work_item_current_node":[{"id":"dev","name":"Dev","owners":[{"name":"Kiki","key":"7641926886729338394"}]}],"work_item_fields":[{"key":"priority","value":{"label":"P0","value":"0"}}]}' ;;
  *"--action done --page-num 1"*) echo '{"list":[],"total":0}' ;;
  *) echo "perintah tidak dikenal: $*" >&2; exit 3 ;;
esac
"""#
let fakeBin = fakeDir.appendingPathComponent("meegle")
try? fakeScript.write(to: fakeBin, atomically: true, encoding: .utf8)
chmod(fakeBin.path, 0o755)
setenv("PATH", fakeDir.path + ":" + (ProcessInfo.processInfo.environment["PATH"] ?? "/usr/bin:/bin"), 1)
MeegleCLI.shell = ["/bin/bash", "-c"]
if case .success(let pages) = MeegleCLI.collect() {
    check(pages.host == "meegle.com" && pages.todo.count == 1 && pages.done.isEmpty, "meegle-cli: host + 1 halaman todo")
    check(pages.details.count == 1, "meegle-cli: detail workitem get untuk item ber-project_key (\(pages.details.count))")
    if case .failure(.server(400, let m)) = wait({ api.syncMeegle(pages, $0) }) {
        check(m.contains("Meegle"), "sinkron Meegle ditolak sebelum diaktifkan")
    } else { check(false, "sinkron Meegle ditolak sebelum diaktifkan") }
    _ = wait({ api.setMeegle(true, $0) })
    if case .success(let res) = wait({ api.syncMeegle(pages, $0) }), case .success(let open) = wait(api.openTodos),
       case .success(let meM) = wait(api.me) {
        let imported = open.todos.first { $0.title == "Rapat sprint" }
        check(res.summary == "2 baru" && imported?.external?.first?.link?.absoluteString == "https://meegle.com/tim/story/detail/901",
              "sinkron Meegle: 2 todo baru + tautan (\(res.summary))")
        let bug = open.todos.first { $0.title.hasSuffix("Perbaiki bug") }
        check(bug?.title == "[p0][Dev][Kiki] Perbaiki bug" && bug?.priority == "high" &&
              bug?.external?.first?.link?.absoluteString == "https://meegle.com/tim/issue/detail/902?activeStateId=dev",
              "sinkron Meegle: prioritas, node owner & tautan dari workitem get (\(bug?.title ?? "-"))")
        check(meM.prefs.meegleLastSummary == "2 baru" && !(meM.prefs.meegleLastSync ?? "").isEmpty, "status sinkron terakhir di prefs")
    } else { check(false, "sinkron Meegle") }
} else { check(false, "meegle-cli palsu terbaca") }
// Format judul Meegle: bawaan, pratinjau, urutan, simpan ke server → judul todo langsung disusun ulang.
var mt = MeegleTitle.standard
check(mt.preview == "[p0][Backend Development][Budi Santoso] Payment link feature", "format judul Meegle: pratinjau bawaan")
mt.move(from: 1, to: 0)
mt.parts[3].show = true
mt.owner = "first"
check(mt.preview == "[Backend Development][p0][Budi][#23487115] Payment link feature", "format judul Meegle: urutan & nama depan (\(mt.preview))")
check(MeegleTitle(parts: [.init(part: "x", show: true)], owner: "?", hideSelf: false).normalized == MeegleTitle.standard,
      "format judul Meegle: tidak dikenal → bawaan")
if case .success(let res) = wait({ api.setMeegleTitle(mt, $0) }), case .success(let open) = wait(api.openTodos) {
    check(res.prefs.meegleTitle == mt, "format judul Meegle tersimpan di server")
    let bug = open.todos.first { $0.title.hasSuffix("Perbaiki bug") }
    check(bug?.title == "[Dev][p0][Kiki][#902] Perbaiki bug", "judul todo Meegle langsung disusun ulang (\(bug?.title ?? "-"))")
} else { check(false, "simpan format judul Meegle") }
// Nama owner: lengkap / depan / belakang / inisial (sama dengan server).
check(MeegleTitle.ownerName(" Mohammad  Zulkifli Katili", "initials") == "MZK" && MeegleTitle.ownerName("Mohammad Zulkifli Katili", "last") == "Katili" &&
      MeegleTitle.ownerName("Mohammad Zulkifli Katili", "first") == "Mohammad" && MeegleTitle.ownerName("A  B", "full") == "A B",
      "format nama owner Meegle")
check(MeegleTitle(parts: mt.parts, owner: "initials", hideSelf: false).normalized.owner == "initials" &&
      MeegleTitle(parts: mt.parts, owner: "nick", hideSelf: false).normalized.owner == "full", "format nama owner: validasi")
// Info di detail Meegle: bawaan semua tampil, urutan, simpan → detail todo langsung disusun ulang.
var mi = MeegleInfo.standard
check(mi.parts.count == 7 && mi.preview.hasPrefix("https://") && mi.preview.hasSuffix("on going: 1 bulan 2 hari"), "info Meegle: pratinjau bawaan")
mi.move(from: 2, to: 0)
for i in mi.parts.indices where mi.parts[i].part != "state" { mi.parts[i].show = false }
check(mi.preview == "state: Backend Development", "info Meegle: urutan & sembunyikan (\(mi.preview))")
check(MeegleInfo(parts: []).normalized == MeegleInfo.standard, "info Meegle: kosong → bawaan")
if case .success(let res) = wait({ api.setMeegleInfo(mi, $0) }), case .success(let open) = wait(api.openTodos) {
    check(res.prefs.meegleInfo == mi, "format info Meegle tersimpan di server")
    let bug = open.todos.first { $0.title.hasSuffix("Perbaiki bug") }
    check(bug?.notes == "----- sync from meegle -----\nstate: Dev\n----- end sync -----", "detail todo Meegle langsung disusun ulang (\(bug?.notes ?? "-"))")
} else { check(false, "simpan format info Meegle") }
// Minta sinkron dari perangkat lain → terlihat di prefs (Mac lalu menjalankannya).
if case .success(let r) = wait(api.requestMeegleSync), case .success(let me2) = wait(api.me) {
    check(r.requested && !(me2.prefs.meegleSyncRequest ?? "").isEmpty, "minta sinkron Meegle tercatat di prefs")
} else { check(false, "minta sinkron Meegle") }
_ = FileManager.default.createFile(atPath: fakeDir.appendingPathComponent("logged-out").path, contents: nil)
if case .failure(let f) = MeegleCLI.collect() { check(f == .notLoggedIn, "meegle-cli belum login terdeteksi") }
else { check(false, "meegle-cli belum login terdeteksi") }
setenv("PATH", "/usr/bin:/bin", 1)
if case .failure(let f) = MeegleCLI.collect() { check(f == .notInstalled, "meegle-cli tidak terpasang terdeteksi (\(f.description))") }
else { check(false, "meegle-cli tidak terpasang terdeteksi") }
try? FileManager.default.removeItem(at: fakeDir)

// token dicabut → unauthorized
_ = wait(api.logout)
if case .failure(.unauthorized) = wait(api.me) { check(true, "setelah logout token tidak berlaku") } else { check(false, "setelah logout token tidak berlaku") }

print(failures == 0 ? "\nSEMUA LULUS" : "\n\(failures) GAGAL")
exit(failures == 0 ? 0 : 1)
