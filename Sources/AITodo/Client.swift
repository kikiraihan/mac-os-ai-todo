// Klien server AI Todo — hanya Foundation (tanpa AppKit), jadi bisa dikompilasi
// & diuji di Linux terhadap server Go asli (lihat scripts/test-client.sh).
//
// Keamanan: token perangkat dikirim sebagai "Authorization: Bearer", tidak
// pernah ditulis ke log; server wajib HTTPS kecuali localhost (pengembangan);
// redirect tidak diikuti supaya token tidak terkirim ke host lain.

import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

// MARK: - Model

struct User: Codable {
    let id: Int64
    let username: String
    let displayName: String
    let role: String
}

struct Prefs: Codable {
    var briefTime: String
    var nudgeTime: String
    var hideContent: Bool
    var dueNotify: Bool
    var defaultModelId: Int64? = nil
    // WhatsApp (nil = server lama): nomor tujuan, jam pesan rutin pagi & malam ("" = mati), pengingat ikut dikirim.
    var waNumbers: [String]? = nil
    var waMorningTime: String? = nil
    var waEveningTime: String? = nil
    var waReminders: Bool? = nil
    /// Grup WhatsApp tujuan (ditambah lewat tautan undangan) & judul todo ikut tampil di grup (bawaan tidak).
    var waGroups: [WaGroup]? = nil
    var waGroupContent: Bool? = nil
    // Integrasi Meegle (nil = server lama): AI boleh mengimpor work item Meegle lewat MCP.
    var meegle: Bool? = nil
    /// Sinkron otomatis Meegle terakhir (RFC3339 UTC) & ringkasannya, mis. "2 baru · 1 diperbarui".
    var meegleLastSync: String? = nil
    var meegleLastSummary: String? = nil
    /// Format judul todo Meegle (nil = server lama), disusun server — lihat MeegleTitle.
    var meegleTitle: MeegleTitle? = nil
    /// Format blok info di detail todo Meegle (nil = server lama), disusun server — lihat MeegleInfo.
    var meegleInfo: MeegleInfo? = nil
    /// Waktu terakhir sinkron Meegle diminta dari perangkat lain (Android / web, RFC3339); Mac ini lalu menjalankannya.
    var meegleSyncRequest: String? = nil
}

/// Format judul todo Meegle (pref "meegleTitle", sama dengan web & Android): bagian yang tampil di depan nama
/// item & urutannya. Judul disusun server (core.RenderTitle); di sini hanya label, bawaan & pratinjau.
struct MeegleTitle: Codable, Equatable {
    struct Part: Codable, Equatable { var part: String; var show: Bool }
    var parts: [Part]
    /// "full" = nama lengkap, "first" = nama depan saja, "last" = nama belakang saja, "initials" = inisial (MZK).
    var owner: String
    /// Owner yang adalah saya sendiri tidak ditulis.
    var hideSelf: Bool

    static let labels: [(id: String, title: String)] = [
        ("priority", "Prioritas"), ("state", "State / node"), ("owner", "Node owner"),
        ("id", "ID tiket"), ("type", "Jenis"), ("project", "Proyek"),
    ]
    static func label(_ id: String) -> String { labels.first { $0.id == id }?.title ?? id }

    static let ownerFormats: [(id: String, title: String)] = [
        ("full", "Nama lengkap"), ("first", "Nama depan saja"), ("last", "Nama belakang saja"), ("initials", "Inisial (MZK)"),
    ]
    private static func validOwner(_ o: String) -> String { ownerFormats.contains { $0.id == o } ? o : "full" }

    /// Nama owner sesuai format (sama dengan core.OwnerName di server), mis. "Mohammad Zulkifli Katili" → "MZK".
    static func ownerName(_ n: String, _ format: String) -> String {
        let w = n.split(whereSeparator: \.isWhitespace).map(String.init)
        guard let first = w.first, let last = w.last else { return "" }
        switch format {
        case "first": return first
        case "last": return last
        case "initials":
            let i = w.compactMap { $0.first { $0.isLetter || $0.isNumber } }.map { String($0).uppercased() }.joined()
            return i.isEmpty ? w.joined(separator: " ") : i
        default: return w.joined(separator: " ")
        }
    }

    static var standard: MeegleTitle {
        MeegleTitle(parts: labels.enumerated().map { Part(part: $0.element.id, show: $0.offset < 3) }, owner: "full", hideSelf: false)
    }

    /// Bagian tidak dikenal / ganda dibuang, yang belum ada ditambahkan di akhir (tersembunyi); kosong = bawaan.
    var normalized: MeegleTitle {
        var seen = Set<String>()
        var out = parts.filter { p in MeegleTitle.labels.contains { $0.id == p.part } && seen.insert(p.part).inserted }
        if out.isEmpty { return MeegleTitle(parts: MeegleTitle.standard.parts, owner: MeegleTitle.validOwner(owner), hideSelf: hideSelf) }
        for l in MeegleTitle.labels where !seen.contains(l.id) { out.append(Part(part: l.id, show: false)) }
        return MeegleTitle(parts: out, owner: MeegleTitle.validOwner(owner), hideSelf: hideSelf)
    }

    mutating func move(from: Int, to: Int) { MeegleTitle.move(&parts, from: from, to: to) }

    /// Pindahkan satu bagian; to = posisi sisip (sebelum baris `to`, seperti tabel AppKit).
    static func move(_ parts: inout [Part], from: Int, to: Int) {
        guard parts.indices.contains(from), to >= 0, to <= parts.count, from != to else { return }
        let p = parts.remove(at: from)
        parts.insert(p, at: to > from ? to - 1 : to)
    }

    /// Pratinjau dengan contoh tetap (sama dengan web).
    var preview: String {
        let sample = ["priority": "P0", "state": "Backend Development", "owner": "Budi Santoso", "id": "#23487115",
                      "type": "Features", "project": "Singapay APP"]
        let tags = parts.filter(\.show).compactMap { p -> String? in
            guard var v = sample[p.part] else { return nil }
            if p.part == "priority" { v = v.lowercased() }
            if p.part == "owner" { v = MeegleTitle.ownerName(v, owner) }
            return "[\(v)]"
        }
        return (tags.isEmpty ? "" : tags.joined() + " ") + "Payment link feature"
    }

    var dictionary: [String: Any] {
        ["parts": parts.map { ["part": $0.part, "show": $0.show] }, "owner": owner, "hideSelf": hideSelf]
    }
}

/// Format blok info di detail todo Meegle (pref "meegleInfo", sama dengan web & Android): baris yang ditulis di
/// antara "----- sync from meegle -----" dan "----- end sync -----" & urutannya. Disusun server (core.RenderInfo).
struct MeegleInfo: Codable, Equatable {
    typealias Part = MeegleTitle.Part
    var parts: [Part]

    static let labels: [(id: String, title: String)] = [
        ("link", "Tautan tiket"), ("priority", "Prioritas"), ("state", "State / node"), ("owner", "Node owner"),
        ("due", "Tanggal tenggat (kalau ada)"), ("created", "Tanggal dibuat"), ("ongoing", "Lama berjalan (on going)"),
    ]
    static func label(_ id: String) -> String { labels.first { $0.id == id }?.title ?? id }

    static var standard: MeegleInfo { MeegleInfo(parts: labels.map { Part(part: $0.id, show: true) }) }

    var normalized: MeegleInfo {
        var seen = Set<String>()
        var out = parts.filter { p in MeegleInfo.labels.contains { $0.id == p.part } && seen.insert(p.part).inserted }
        if out.isEmpty { return MeegleInfo.standard }
        for l in MeegleInfo.labels where !seen.contains(l.id) { out.append(Part(part: l.id, show: false)) }
        return MeegleInfo(parts: out)
    }

    mutating func move(from: Int, to: Int) { MeegleTitle.move(&parts, from: from, to: to) }

    /// Pratinjau dengan contoh tetap (sama dengan web).
    var preview: String {
        let sample = ["link": "https://project.larksuite.com/app/story/detail/23487115", "priority": "priority: p0",
                      "state": "state: Backend Development", "owner": "node owner: Budi Santoso", "due": "due: 2026-06-01",
                      "created": "created: 2026-05-13", "ongoing": "on going: 1 bulan 2 hari"]
        return parts.filter(\.show).compactMap { sample[$0.part] }.joined(separator: "\n")
    }

    var dictionary: [String: Any] { ["parts": parts.map { ["part": $0.part, "show": $0.show] }] }
}

/// Notifikasi WhatsApp aktif di server untuk akun ini (WAHA terpasang & username diizinkan), plus boleh menambah grup
/// tujuan lewat tautan undangan (nil = server lama, false = dimatikan admin).
struct WhatsAppInfo: Codable {
    let enabled: Bool
    var groups: Bool? = nil
    var maxGroups: Int? = nil
}

/// Panduan singkat menambah grup WhatsApp (Pengaturan Mac → WhatsApp; sama dengan web & Android).
enum WhatsAppGroupGuide {
    static let steps = """
    1. Buka grupnya di WhatsApp → klik nama grup → Undang lewat tautan → Salin tautan. Biasanya hanya admin grup yang bisa.
    2. Tempel tautannya di kolom Tautan undangan lalu klik Tambah. Nomor pengirim AI Todo otomatis bergabung ke grup \
    (anggota melihat pemberitahuan "bergabung menggunakan tautan undangan").
    3. Klik Kirim tes untuk mencoba.

    Berhenti: klik Hapus di grup. Nomor pengirim tetap di grup sampai dikeluarkan admin grup (info grup → nomor itu → Keluarkan).
    """
}

/// Grup WhatsApp tujuan (hanya ID & nama).
struct WaGroup: Codable, Equatable {
    let id: String
    let name: String
}

/// Kelompok yang bisa dilipat di popover (Pengaturan → Umum → "Kelompok bisa dilipat", sama dengan Android).
/// Kunci = "tab:judul" (mis. "todo:Kantor", "reminder:Besok", "note:Disematkan"), disimpan lokal di Mac ini.
enum GroupFolding {
    static func key(_ tab: String, _ title: String) -> String { tab + ":" + title }

    /// nil = judul kelompok biasa (fitur mati, atau sedang mencari: semua terbuka supaya hasil terlihat);
    /// true = terlipat, false = terbuka.
    static func state(enabled: Bool, searching: Bool, collapsed: Set<String>, key: String) -> Bool? {
        guard enabled, !searching else { return nil }
        return collapsed.contains(key)
    }

    static func toggled(_ collapsed: Set<String>, _ key: String) -> Set<String> { collapsed.symmetricDifference([key]) }
}

/// Kolom nomor WhatsApp di Pengaturan Mac: beberapa nomor dipisah koma / titik koma / baris baru.
/// Perapian sebenarnya (0812… → 62812…, maks. 5) dilakukan server.
enum WhatsAppNumbers {
    static let max = 5
    static func split(_ text: String) -> [String] {
        text.components(separatedBy: CharacterSet(charactersIn: ",;\n"))
            .map { $0.trimmingCharacters(in: .whitespaces) }
            .filter { !$0.isEmpty }
    }
    /// Nomor tersimpan (62812…) → teks kolom ("+62812…, +62857…").
    static func join(_ numbers: [String]) -> String { numbers.map { "+" + $0 }.joined(separator: ", ") }
}

struct AIModelOption: Codable, Equatable {
    let id: Int64
    let provider: String
    let modelId: String
    let label: String
    let free: Bool
}

struct AIInfo: Codable, Equatable {
    let enabled: Bool
    let defaultModelId: Int64
    let defaultModelLabel: String
    let models: [AIModelOption]
}

struct Me: Codable {
    let user: User
    let timezone: String
    let prefs: Prefs
    let ai: AIInfo?
    let version: String?
    var whatsapp: WhatsAppInfo? = nil
}

struct Todo: Codable, Equatable {
    let id: Int64
    var title: String
    var notes: String
    var status: String
    var priority: String
    var list: String
    var dueDate: String
    var dueTime: String
    /// RFC3339 UTC; hanya terisi untuk todo selesai (urutan daftar Selesai).
    var completedAt: String? = nil
    /// Item di layanan luar asal todo ini (impor lewat MCP, mis. Meegle). nil = todo biasa / server lama.
    var external: [ExternalRef]? = nil
}

/// Link todo ke item di layanan luar (GET /api/todos → external).
struct ExternalRef: Codable, Equatable {
    let provider: String
    var key: String? = nil
    var url: String? = nil

    /// Nama layanan untuk tampilan, mis. "Meegle".
    var name: String { ["meegle": "Meegle"][provider] ?? provider }
    /// Label ringkas, mis. "Meegle STORY-12".
    var label: String { (key ?? "").isEmpty ? name : "\(name) \(key!)" }
    /// Tautan https saja (yang lain diabaikan).
    var link: URL? {
        guard let s = url, let u = URL(string: s), u.scheme == "https", u.host != nil else { return nil }
        return u
    }
}

/// Catatan (GET /api/notes): hal umum tanpa waktu — teks, kumpulan link. pinned = disematkan (paling atas).
struct Note: Codable, Equatable {
    let id: Int64
    var title: String
    var content: String
    var list: String
    var pinned: Bool
    var source: String? = nil
    var updatedAt: String? = nil
}

struct Occurrence: Codable, Equatable {
    let reminderId: Int64
    let todoId: Int64?
    let title: String
    let body: String
    let at: String
}

/// Pengingat (GET /api/reminders). todoId nil = pengingat lepas (tab Pengingat di Mac);
/// todoId terisi = cukup ikon 🔔 di baris todo-nya.
struct Reminder: Codable, Equatable {
    let id: Int64
    let todoId: Int64?
    let title: String
    let message: String
    let nextFireAt: String
    let active: Bool
    let scheduleText: String
    var schedule: ReminderSchedule? = nil
    var lastFiredAt: String? = nil

    /// Nonaktif karena sudah berbunyi & tidak ada jadwal berikutnya (bukan dijeda pengguna).
    var ended: Bool { !active && schedule?.kind == "once" && !(lastFiredAt ?? "").isEmpty }
}

/// Jadwal pengingat (sama dengan `schedule.Schedule` di server). Field yang tidak dipakai jenisnya = nil.
struct ReminderSchedule: Codable, Equatable {
    var kind: String
    var at: String? = nil           // once: YYYY-MM-DDTHH:MM (zona pengguna)
    var time: String? = nil         // daily/weekly/monthly/yearly: HH:MM
    var every: Int? = nil
    var weekdays: [Int]? = nil      // 1=Senin … 7=Minggu
    var monthDay: Int? = nil
    var month: Int? = nil
    var everyMinutes: Int? = nil
    var startDate: String? = nil
    var until: String? = nil
    var count: Int? = nil

    /// Bentuk JSON untuk body request (tanpa field kosong).
    var body: [String: Any] {
        var b: [String: Any] = ["kind": kind]
        if let at { b["at"] = at }
        if let time { b["time"] = time }
        if let every { b["every"] = every }
        if let weekdays { b["weekdays"] = weekdays }
        if let monthDay { b["monthDay"] = monthDay }
        if let month { b["month"] = month }
        if let everyMinutes { b["everyMinutes"] = everyMinutes }
        if let startDate { b["startDate"] = startDate }
        if let until { b["until"] = until }
        if let count { b["count"] = count }
        return b
    }
}

struct ChatMessage: Codable {
    let id: Int64
    let role: String
    let content: String
    let batchId: Int64?
    let model: String?
    let createdAt: String
}

struct BatchItem: Codable {
    let op: String
    let summary: String
    /// Data yang dibuat aksi ini (todo | reminder | note) untuk tombol "Lihat"; nil untuk aksi lain / server lama.
    var kind: String? = nil
    var id: Int64? = nil

    /// Tujuan tombol "Lihat" (hanya todo / pengingat / catatan yang baru dibuat).
    var viewTarget: (kind: String, id: Int64)? {
        guard let kind, ["todo", "reminder", "note"].contains(kind), let id, id > 0 else { return nil }
        return (kind, id)
    }
}

struct BatchView: Codable {
    let id: Int64
    let status: String
    let items: [BatchItem]
    let undoable: Bool
    let expiresAt: String?
}

struct ChatReply: Codable {
    let user: ChatMessage
    let assistant: ChatMessage
    let batch: BatchView?
}

struct ChatPage: Codable {
    let messages: [ChatMessage]
    let batches: [String: BatchView]
}

// MARK: - Chat mengalir (Server-Sent Events)

/// Kemajuan jawaban asisten selama POST /api/chat/stream.
enum ChatStreamEvent: Equatable {
    /// Pesan pengguna sudah tersimpan di server.
    case user(id: Int64)
    /// Potongan teks jawaban: tambahkan ke teks yang sudah tampil.
    case delta(String)
    /// Buang teks yang sudah tampil (server mencoba model lain / menulis ulang jawaban).
    case reset
}

/// Pengurai Server-Sent Events: potongan byte → event lengkap (nama + data). Komentar (": ping") diabaikan.
struct SSEParser {
    struct Event: Equatable { let name: String; let data: String }
    private var buffer = Data()
    private var name = ""
    private var lines: [String] = []

    init() {}

    mutating func feed(_ chunk: Data) -> [Event] {
        buffer.append(chunk)
        var out: [Event] = []
        while let nl = buffer.firstIndex(of: 0x0A) {
            var line = String(decoding: buffer[buffer.startIndex..<nl], as: UTF8.self)
            buffer = Data(buffer[buffer.index(after: nl)...])
            if line.hasSuffix("\r") { line.removeLast() }
            if line.isEmpty {
                if !lines.isEmpty { out.append(Event(name: name.isEmpty ? "message" : name, data: lines.joined(separator: "\n"))) }
                name = ""
                lines = []
            } else if line.hasPrefix(":") {
                continue
            } else if line.hasPrefix("event:") {
                name = line.dropFirst(6).trimmingCharacters(in: .whitespaces)
            } else if line.hasPrefix("data:") {
                var v = String(line.dropFirst(5))
                if v.hasPrefix(" ") { v.removeFirst() }
                lines.append(v)
            }
        }
        return out
    }
}

/// Satu request chat mengalir. Memakai URLSession sendiri (delegate) supaya potongan jawaban terbaca begitu
/// datang; redirect ditolak (token tidak boleh ikut ke host lain). Bisa dibatalkan dengan `cancel()`.
/// Keadaannya hanya disentuh di antrean delegate (serial), jadi aman dipakai lintas thread.
final class ChatStreamTask: NSObject, URLSessionDataDelegate, @unchecked Sendable {
    private let onEvent: (ChatStreamEvent) -> Void
    private let completion: (Result<ChatReply, APIError>) -> Void
    private var session: URLSession?
    private var parser = SSEParser()
    private var status = 0
    private var isStream = false
    private var body = Data()
    private var finished = false

    init(onEvent: @escaping (ChatStreamEvent) -> Void, completion: @escaping (Result<ChatReply, APIError>) -> Void) {
        self.onEvent = onEvent
        self.completion = completion
    }

    func start(_ req: URLRequest) {
        let cfg = URLSessionConfiguration.ephemeral
        cfg.httpCookieAcceptPolicy = .never
        cfg.requestCachePolicy = .reloadIgnoringLocalCacheData
        cfg.timeoutIntervalForRequest = req.timeoutInterval
        let q = OperationQueue()
        q.maxConcurrentOperationCount = 1
        let s = URLSession(configuration: cfg, delegate: self, delegateQueue: q)
        session = s
        s.dataTask(with: req).resume()
    }

    func cancel() { session?.invalidateAndCancel() }

    private func finish(_ r: Result<ChatReply, APIError>) {
        guard !finished else { return }
        finished = true
        completion(r)
        session?.finishTasksAndInvalidate() // URLSession menahan delegate: lepaskan
        session = nil
    }

    func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
                    newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void) {
        completionHandler(nil)
    }

    func urlSession(_ session: URLSession, dataTask: URLSessionDataTask, didReceive response: URLResponse,
                    completionHandler: @escaping (URLSession.ResponseDisposition) -> Void) {
        let http = response as? HTTPURLResponse
        status = http?.statusCode ?? 0
        let type = (http?.allHeaderFields["Content-Type"] as? String) ?? (http?.allHeaderFields["content-type"] as? String) ?? ""
        isStream = (200..<300).contains(status) && type.contains("text/event-stream")
        completionHandler(.allow)
    }

    func urlSession(_ session: URLSession, dataTask: URLSessionDataTask, didReceive data: Data) {
        guard isStream else { body.append(data); return }
        for e in parser.feed(data) where !finished { handle(e) }
    }

    func urlSession(_ session: URLSession, task: URLSessionTask, didCompleteWithError error: Error?) {
        if finished { return }
        if let error { return finish(.failure(.network(error.localizedDescription))) }
        if status == 401 { return finish(.failure(.unauthorized)) }
        guard (200..<300).contains(status) else {
            let msg = (try? JSONSerialization.jsonObject(with: body) as? [String: Any])?["error"] as? String ?? ""
            return finish(.failure(.server(status, msg)))
        }
        if !isStream { // tidak seharusnya terjadi: anggap balasan JSON biasa
            do { return finish(.success(try APIClient.decoder.decode(ChatReply.self, from: body))) }
            catch { return finish(.failure(.decode(String(describing: error)))) }
        }
        finish(.failure(.network("koneksi terputus sebelum jawaban selesai")))
    }

    private func handle(_ e: SSEParser.Event) {
        let data = Data(e.data.utf8)
        switch e.name {
        case "user":
            if let m = try? APIClient.decoder.decode(ChatMessage.self, from: data) { onEvent(.user(id: m.id)) }
        case "delta":
            if let d = try? JSONSerialization.jsonObject(with: data) as? [String: Any], let t = d["text"] as? String, !t.isEmpty {
                onEvent(.delta(t))
            }
        case "reset":
            onEvent(.reset)
        case "done":
            do { finish(.success(try APIClient.decoder.decode(ChatReply.self, from: data))) }
            catch { finish(.failure(.decode(String(describing: error)))) }
        case "error":
            let msg = (try? JSONSerialization.jsonObject(with: data) as? [String: Any])?["error"] as? String ?? ""
            finish(.failure(.server(500, msg)))
        default:
            break
        }
    }
}

/// Satu fakta yang diingat asisten. target: "profile" (Profil saya) | "notes" (Catatan asisten).
struct Memory: Codable, Equatable {
    let id: Int64
    let target: String
    let content: String
    let source: String // manual | chat
    let createdAt: String
    let updatedAt: String
}

struct MemoryList: Codable {
    let memories: [Memory]
    let usage: [String: Int]  // karakter terpakai per target
    let limits: [String: Int] // batas karakter per target
    let maxEntry: Int

    func items(_ target: String) -> [Memory] { memories.filter { $0.target == target } }
}

// MARK: - Error

enum APIError: Error, CustomStringConvertible {
    case notConnected
    case insecureURL
    case network(String)
    case unauthorized
    case server(Int, String)
    case decode(String)

    var description: String {
        switch self {
        case .notConnected: return "Belum terhubung ke server"
        case .insecureURL: return "Alamat server harus https:// (http hanya untuk localhost)"
        case .network(let m): return "Tidak bisa terhubung: \(m)"
        case .unauthorized: return "Sesi tidak berlaku lagi, hubungkan ulang"
        case .server(let code, let m): return m.isEmpty ? "Server menjawab HTTP \(code)" : m
        case .decode(let m): return "Balasan server tidak dikenali: \(m)"
        }
    }
}

// MARK: - URL server

enum ServerURL {
    /// Rapikan & validasi alamat server. https wajib, kecuali localhost/127.0.0.1.
    static func normalize(_ raw: String) -> URL? {
        var s = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        if s.isEmpty { return nil }
        if !s.contains("://") { s = "https://" + s }
        while s.hasSuffix("/") { s.removeLast() }
        guard let u = URL(string: s), let host = u.host, !host.isEmpty, u.user == nil, u.password == nil,
              u.query == nil, u.fragment == nil else { return nil }
        let local = host == "localhost" || host == "127.0.0.1" || host == "::1"
        guard u.scheme == "https" || (u.scheme == "http" && local) else { return nil }
        return u
    }
}

/// Menolak redirect: token Bearer tidak boleh ikut terkirim ke host lain.
final class NoRedirect: NSObject, URLSessionTaskDelegate {
    func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
                    newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void) {
        completionHandler(nil)
    }
}

// MARK: - Klien

final class APIClient {
    private(set) var base: URL?
    private(set) var token: String?
    let session: URLSession

    init() {
        let cfg = URLSessionConfiguration.ephemeral // tanpa cookie/cache di disk
        cfg.httpCookieAcceptPolicy = .never
        cfg.requestCachePolicy = .reloadIgnoringLocalCacheData
        cfg.timeoutIntervalForRequest = 100
        session = URLSession(configuration: cfg, delegate: NoRedirect(), delegateQueue: nil)
    }

    func configure(base: URL?, token: String?) {
        self.base = base
        self.token = token
    }

    var isConfigured: Bool { base != nil && token != nil }

    static let decoder = JSONDecoder()

    /// Satu request JSON. completion dipanggil di antrean URLSession (bukan main).
    func send<T: Decodable>(_ method: String, _ path: String, body: [String: Any]? = nil, timeout: TimeInterval = 30,
                            auth: Bool = true, as type: T.Type, completion: @escaping (Result<T, APIError>) -> Void) {
        raw(method, path, body: body, timeout: timeout, auth: auth) { r in
            switch r {
            case .failure(let e): completion(.failure(e))
            case .success(let data):
                do { completion(.success(try APIClient.decoder.decode(T.self, from: data))) }
                catch { completion(.failure(.decode(String(describing: error)))) }
            }
        }
    }

    /// Request mentah: body balasan 2xx apa adanya (mis. ekspor Markdown).
    func raw(_ method: String, _ path: String, body: [String: Any]? = nil, timeout: TimeInterval = 30,
             auth: Bool = true, completion: @escaping (Result<Data, APIError>) -> Void) {
        guard let base else { return completion(.failure(.notConnected)) }
        guard let url = URL(string: base.absoluteString + "/api" + path) else {
            return completion(.failure(.network("alamat tidak valid")))
        }
        var req = URLRequest(url: url)
        req.httpMethod = method
        req.timeoutInterval = timeout
        req.setValue("1", forHTTPHeaderField: "X-AITodo")
        req.setValue("application/json", forHTTPHeaderField: "Accept")
        req.setValue("AITodo-Mac", forHTTPHeaderField: "User-Agent")
        if auth {
            guard let token else { return completion(.failure(.notConnected)) }
            req.setValue("Bearer " + token, forHTTPHeaderField: "Authorization")
        }
        if let body {
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.httpBody = try? JSONSerialization.data(withJSONObject: body)
        } else if method != "GET" {
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.httpBody = Data("{}".utf8)
        }
        session.dataTask(with: req) { data, resp, err in
            if let err { return completion(.failure(.network(err.localizedDescription))) }
            guard let http = resp as? HTTPURLResponse else { return completion(.failure(.network("tanpa balasan"))) }
            let data = data ?? Data()
            if http.statusCode == 401 && auth { return completion(.failure(.unauthorized)) }
            guard (200..<300).contains(http.statusCode) else {
                let msg = (try? JSONSerialization.jsonObject(with: data) as? [String: Any])?["error"] as? String ?? ""
                return completion(.failure(.server(http.statusCode, msg)))
            }
            completion(.success(data))
        }.resume()
    }

    // MARK: Endpoint

    struct DeviceLogin: Decodable { let token: String; let user: User }

    /// Login dengan password → token perangkat (tidak menyimpan password).
    func loginDevice(base: URL, username: String, password: String, device: String,
                     completion: @escaping (Result<DeviceLogin, APIError>) -> Void) {
        self.base = base
        send("POST", "/login/device", body: ["username": username, "password": password, "device": device],
             auth: false, as: DeviceLogin.self, completion: completion)
    }

    func me(_ c: @escaping (Result<Me, APIError>) -> Void) { send("GET", "/me", as: Me.self, completion: c) }

    struct Todos: Decodable { let todos: [Todo]; let rev: Int64 }
    func openTodos(_ c: @escaping (Result<Todos, APIError>) -> Void) {
        send("GET", "/todos?status=open", as: Todos.self, completion: c)
    }

    struct Upcoming: Decodable { let occurrences: [Occurrence]; let rev: Int64 }
    func upcoming(hours: Int, _ c: @escaping (Result<Upcoming, APIError>) -> Void) {
        send("GET", "/reminders/upcoming?hours=\(hours)", as: Upcoming.self, completion: c)
    }

    struct Reminders: Decodable { let reminders: [Reminder]; let rev: Int64 }
    func reminders(_ c: @escaping (Result<Reminders, APIError>) -> Void) {
        send("GET", "/reminders", as: Reminders.self, completion: c)
    }

    struct ReminderResult: Decodable { let reminder: Reminder }
    /// body: title, message, todoId (0 = tanpa todo), schedule (ReminderSchedule.body), active.
    func createReminder(_ body: [String: Any], _ c: @escaping (Result<ReminderResult, APIError>) -> Void) {
        send("POST", "/reminders", body: body, as: ReminderResult.self, completion: c)
    }
    func updateReminder(_ id: Int64, _ body: [String: Any], _ c: @escaping (Result<ReminderResult, APIError>) -> Void) {
        send("PUT", "/reminders/\(id)", body: body, as: ReminderResult.self, completion: c)
    }
    func deleteReminder(_ id: Int64, _ c: @escaping (Result<Ok, APIError>) -> Void) {
        send("DELETE", "/reminders/\(id)", as: Ok.self, completion: c)
    }

    struct Rev: Decodable { let rev: Int64 }
    /// Long-poll: kembali segera kalau ada perubahan, atau setelah ±25 detik.
    func changes(since: Int64, _ c: @escaping (Result<Rev, APIError>) -> Void) {
        send("GET", "/changes?since=\(since)&wait=1", timeout: 60, as: Rev.self, completion: c)
    }

    struct TodoResult: Decodable { let todo: Todo }
    func createTodo(title: String, dueDate: String, dueTime: String, _ c: @escaping (Result<TodoResult, APIError>) -> Void) {
        send("POST", "/todos", body: ["title": title, "dueDate": dueDate, "dueTime": dueTime], as: TodoResult.self, completion: c)
    }

    /// Ubah sebagian kolom todo (PUT /api/todos/{id}; kolom yang tidak dikirim tidak berubah).
    /// Kunci: title, list, priority (low/normal/high), dueDate (YYYY-MM-DD atau ""), dueTime (HH:MM atau "").
    func updateTodo(_ id: Int64, _ fields: [String: String], _ c: @escaping (Result<TodoResult, APIError>) -> Void) {
        send("PUT", "/todos/\(id)", body: fields, as: TodoResult.self, completion: c)
    }

    func complete(todo id: Int64, _ c: @escaping (Result<TodoResult, APIError>) -> Void) {
        send("POST", "/todos/\(id)/complete", as: TodoResult.self, completion: c)
    }

    // Kelola todo lengkap (tab Todo di Pengaturan Mac) — endpoint yang sama dengan web → Todo.

    /// Daftar todo menurut status: open, done, archived, atau all.
    func todos(status: String, _ c: @escaping (Result<Todos, APIError>) -> Void) {
        send("GET", "/todos?status=\(status)", as: Todos.self, completion: c)
    }

    /// Buat todo dengan kolom lengkap (title, notes, list, priority, dueDate, dueTime).
    func createTodo(_ fields: [String: String], _ c: @escaping (Result<TodoResult, APIError>) -> Void) {
        send("POST", "/todos", body: fields, as: TodoResult.self, completion: c)
    }

    func reopen(todo id: Int64, _ c: @escaping (Result<TodoResult, APIError>) -> Void) {
        send("POST", "/todos/\(id)/reopen", as: TodoResult.self, completion: c)
    }

    /// Hapus todo (pengingatnya ikut terhapus di server).
    func deleteTodo(_ id: Int64, _ c: @escaping (Result<TodoResult, APIError>) -> Void) {
        send("DELETE", "/todos/\(id)", as: TodoResult.self, completion: c)
    }

    struct Archived: Decodable { let archived: Int }
    /// Arsipkan semua todo yang sudah selesai.
    func archiveDone(_ c: @escaping (Result<Archived, APIError>) -> Void) {
        send("POST", "/todos/archive-done", as: Archived.self, completion: c)
    }

    // MARK: Catatan (sama dengan web → Catatan)

    struct Notes: Decodable { let notes: [Note]; let rev: Int64 }
    func notes(_ c: @escaping (Result<Notes, APIError>) -> Void) {
        send("GET", "/notes", as: Notes.self, completion: c)
    }

    struct NoteResult: Decodable { let note: Note }
    /// body: title, content, list (String), pinned (Bool). Judul kosong = baris pertama isi (di server).
    func createNote(_ body: [String: Any], _ c: @escaping (Result<NoteResult, APIError>) -> Void) {
        send("POST", "/notes", body: body, as: NoteResult.self, completion: c)
    }

    /// Ubah sebagian kolom catatan (yang tidak dikirim tidak berubah).
    func updateNote(_ id: Int64, _ body: [String: Any], _ c: @escaping (Result<NoteResult, APIError>) -> Void) {
        send("PUT", "/notes/\(id)", body: body, as: NoteResult.self, completion: c)
    }

    func deleteNote(_ id: Int64, _ c: @escaping (Result<NoteResult, APIError>) -> Void) {
        send("DELETE", "/notes/\(id)", as: NoteResult.self, completion: c)
    }

    struct Ok: Decodable {}
    func snooze(reminder id: Int64, minutes: Int, _ c: @escaping (Result<Ok, APIError>) -> Void) {
        send("POST", "/reminders/\(id)/snooze", body: ["minutes": minutes], as: Ok.self, completion: c)
    }

    func chatHistory(_ c: @escaping (Result<ChatPage, APIError>) -> Void) {
        send("GET", "/chat", as: ChatPage.self, completion: c)
    }

    /// Pesan ke asisten. AI bisa butuh sampai ±75 detik.
    /// modelId > 0 memilih model tertentu untuk pesan ini; nil/0 = ikuti bawaan (pilihan pengguna / server).
    func chat(_ message: String, modelId: Int64? = nil, _ c: @escaping (Result<ChatReply, APIError>) -> Void) {
        var body: [String: Any] = ["message": message]
        if let modelId, modelId > 0 { body["modelId"] = modelId }
        send("POST", "/chat", body: body, timeout: 95, as: ChatReply.self, completion: c)
    }

    /// Pesan ke asisten dengan jawaban mengalir (POST /api/chat/stream, Server-Sent Events): onEvent menerima
    /// pesan pengguna yang tersimpan, potongan teks jawaban (kata per kata), dan reset; completion menerima hasil
    /// akhir (sama dengan `chat`). Server lama tanpa endpoint stream → otomatis memakai `chat` biasa.
    /// Semua callback dipanggil di antrean latar (bukan main), berurutan.
    @discardableResult
    func chatStream(_ message: String, modelId: Int64? = nil, onEvent: @escaping (ChatStreamEvent) -> Void,
                    _ completion: @escaping (Result<ChatReply, APIError>) -> Void) -> ChatStreamTask? {
        guard let base, let token else { completion(.failure(.notConnected)); return nil }
        guard let url = URL(string: base.absoluteString + "/api/chat/stream") else {
            completion(.failure(.network("alamat tidak valid"))); return nil
        }
        var body: [String: Any] = ["message": message]
        if let modelId, modelId > 0 { body["modelId"] = modelId }
        var req = URLRequest(url: url)
        req.httpMethod = "POST"
        req.timeoutInterval = 100 // jeda antar-potongan; server mengirim ping tiap 10 detik
        req.setValue("1", forHTTPHeaderField: "X-AITodo")
        req.setValue("text/event-stream", forHTTPHeaderField: "Accept")
        req.setValue("AITodo-Mac", forHTTPHeaderField: "User-Agent")
        req.setValue("Bearer " + token, forHTTPHeaderField: "Authorization")
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        req.httpBody = try? JSONSerialization.data(withJSONObject: body)
        let task = ChatStreamTask(onEvent: onEvent) { [weak self] r in
            // server lama: endpoint stream belum ada → kirim lewat POST /api/chat biasa
            if case .failure(.server(let code, _)) = r, code == 404 || code == 405, let self {
                self.chat(message, modelId: modelId, completion)
            } else {
                completion(r)
            }
        }
        task.start(req)
        return task
    }

    struct PrefsResult: Decodable { let prefs: Prefs }
    /// Simpan model AI bawaan pilihan pengguna (0 = ikuti bawaan server).
    func setDefaultModel(_ modelId: Int64, _ c: @escaping (Result<PrefsResult, APIError>) -> Void) {
        send("PUT", "/me/prefs", body: ["defaultModelId": modelId], as: PrefsResult.self, completion: c)
    }

    /// Simpan pengaturan WhatsApp (web/Android/Mac sama: PUT /me/prefs). Nomor dirapikan server.
    /// groupContent nil = tidak diubah (server lama tanpa fitur grup).
    func saveWhatsApp(numbers: [String], morning: String, evening: String, reminders: Bool, groupContent: Bool? = nil,
                      _ c: @escaping (Result<PrefsResult, APIError>) -> Void) {
        var body: [String: Any] = ["waNumbers": numbers, "waMorningTime": morning, "waEveningTime": evening, "waReminders": reminders]
        if let groupContent { body["waGroupContent"] = groupContent }
        send("PUT", "/me/prefs", body: body, as: PrefsResult.self, completion: c)
    }

    struct WhatsAppJoin: Decodable { let group: WaGroup; let added: Bool; let prefs: Prefs }
    /// Tambah grup tujuan lewat tautan undangan (https://chat.whatsapp.com/…): nomor pengirim AI Todo bergabung ke grup.
    func joinWhatsAppGroup(link: String, _ c: @escaping (Result<WhatsAppJoin, APIError>) -> Void) {
        send("POST", "/whatsapp/groups", body: ["link": link], as: WhatsAppJoin.self, completion: c)
    }

    /// Sisakan grup tujuan ini saja (hapus yang lain). Grup baru hanya bisa ditambah lewat tautan undangan.
    func keepWhatsAppGroups(_ ids: [String], _ c: @escaping (Result<PrefsResult, APIError>) -> Void) {
        send("PUT", "/me/prefs", body: ["waGroups": ids], as: PrefsResult.self, completion: c)
    }

    /// Izinkan / matikan impor Meegle lewat MCP (PUT /me/prefs, sama dengan web).
    func setMeegle(_ on: Bool, _ c: @escaping (Result<PrefsResult, APIError>) -> Void) {
        send("PUT", "/me/prefs", body: ["meegle": on], as: PrefsResult.self, completion: c)
    }

    /// Simpan format judul todo Meegle; server langsung menyusun ulang judul todo Meegle yang sudah ada.
    func setMeegleTitle(_ f: MeegleTitle, _ c: @escaping (Result<PrefsResult, APIError>) -> Void) {
        send("PUT", "/me/prefs", body: ["meegleTitle": f.dictionary], as: PrefsResult.self, completion: c)
    }

    /// Simpan format blok info di detail todo Meegle; server langsung menyusun ulang detail todo Meegle yang ada.
    func setMeegleInfo(_ f: MeegleInfo, _ c: @escaping (Result<PrefsResult, APIError>) -> Void) {
        send("PUT", "/me/prefs", body: ["meegleInfo": f.dictionary], as: PrefsResult.self, completion: c)
    }

    struct MeegleRequestResult: Decodable { let requested: Bool }
    /// Minta aplikasi Mac (yang menyala) menjalankan sinkron Meegle sekarang — dipakai perangkat tanpa meegle-cli.
    func requestMeegleSync(_ c: @escaping (Result<MeegleRequestResult, APIError>) -> Void) {
        send("POST", "/integrations/meegle/request-sync", body: [String: Any](), as: MeegleRequestResult.self, completion: c)
    }

    struct MeegleSyncResult: Decodable { let summary: String; let items: Int; let lastSync: String }
    /// Kirim output mentah meegle-cli (halaman todo & done) ke server untuk diimpor jadi todo.
    func syncMeegle(_ pages: MeegleCLI.Pages, _ c: @escaping (Result<MeegleSyncResult, APIError>) -> Void) {
        send("POST", "/integrations/meegle/sync", body: ["host": pages.host, "todo": pages.todo, "done": pages.done, "details": pages.details,
                                                            "me": pages.me ?? NSNull()],
             timeout: 60,
             as: MeegleSyncResult.self, completion: c)
    }

    struct WhatsAppTest: Decodable { let sent: Int }
    /// Kirim pesan tes ke semua nomor & grup WhatsApp tersimpan.
    func testWhatsApp(_ c: @escaping (Result<WhatsAppTest, APIError>) -> Void) {
        send("POST", "/whatsapp/test", as: WhatsAppTest.self, completion: c)
    }

    struct BatchResult: Decodable { let batch: BatchView }
    /// action: confirm | reject | undo
    func batch(_ id: Int64, _ action: String, _ c: @escaping (Result<BatchResult, APIError>) -> Void) {
        send("POST", "/chat/batches/\(id)/\(action)", as: BatchResult.self, completion: c)
    }

    // MARK: Ingatan AI (sama dengan web → Ingatan; hanya milik pengguna ini)

    func memories(_ c: @escaping (Result<MemoryList, APIError>) -> Void) {
        send("GET", "/memory", as: MemoryList.self, completion: c)
    }

    struct MemoryResult: Decodable { let memory: Memory }
    func addMemory(target: String, content: String, _ c: @escaping (Result<MemoryResult, APIError>) -> Void) {
        send("POST", "/memory", body: ["target": target, "content": content], as: MemoryResult.self, completion: c)
    }

    func updateMemory(_ id: Int64, content: String, _ c: @escaping (Result<MemoryResult, APIError>) -> Void) {
        send("PUT", "/memory/\(id)", body: ["content": content], as: MemoryResult.self, completion: c)
    }

    func deleteMemory(_ id: Int64, _ c: @escaping (Result<Ok, APIError>) -> Void) {
        send("DELETE", "/memory/\(id)", as: Ok.self, completion: c)
    }

    /// Ekspor semua ingatan sebagai Markdown.
    func exportMemory(_ c: @escaping (Result<String, APIError>) -> Void) {
        raw("GET", "/memory/export") { r in c(r.map { String(decoding: $0, as: UTF8.self) }) }
    }

    /// Hapus seluruh riwayat chat pengguna ini (sama dengan web → Hapus riwayat). Server juga menghapus
    /// semua kartu aksi: yang menunggu konfirmasi batal (tidak dijalankan), yang sudah jalan tidak bisa di-undo lagi.
    func clearChat(_ c: @escaping (Result<Ok, APIError>) -> Void) {
        send("DELETE", "/chat", as: Ok.self, completion: c)
    }

    func logout(_ c: @escaping (Result<Ok, APIError>) -> Void) {
        send("POST", "/logout", as: Ok.self, completion: c)
    }

    // MARK: Pembaruan aplikasi (lewat server, repo GitHub boleh private)

    /// Rilis terbaru aplikasi Mac. version = tag rilis apa adanya (mis. "v0.11.0", ikut ditandatangani).
    struct MacRelease: Decodable {
        let version: String
        let page: String?
        let zip: Bool
        let sig: Bool
    }

    func macRelease(_ c: @escaping (Result<MacRelease, APIError>) -> Void) {
        send("GET", "/app/mac/latest", timeout: 20, as: MacRelease.self, completion: c)
    }

    /// Unduh file rilis ("AITodo.zip" / "AITodo.zip.sig"). Keasliannya dicek pemanggil (tanda tangan Ed25519).
    func macDownload(_ name: String, _ c: @escaping (Result<Data, APIError>) -> Void) {
        raw("GET", "/app/mac/download/" + name, timeout: 600, completion: c)
    }
}

// MARK: - Waktu (zona pengguna, bukan zona Mac)

enum Clock {
    static func zone(_ name: String) -> TimeZone { TimeZone(identifier: name) ?? .current }

    static func parseStamp(_ s: String) -> Date? {
        let f = ISO8601DateFormatter()
        f.formatOptions = [.withInternetDateTime]
        return f.date(from: s)
    }

    static func ymd(_ d: Date, _ tz: TimeZone) -> String {
        let f = DateFormatter()
        f.locale = Locale(identifier: "en_US_POSIX")
        f.timeZone = tz
        f.dateFormat = "yyyy-MM-dd"
        return f.string(from: d)
    }

    static func hm(_ d: Date, _ tz: TimeZone) -> String {
        let f = DateFormatter()
        f.locale = Locale(identifier: "en_US_POSIX")
        f.timeZone = tz
        f.dateFormat = "HH:mm"
        return f.string(from: d)
    }

    /// Tanggal + jam tenggat (zona pengguna) → Date.
    static func due(_ date: String, _ time: String, _ tz: TimeZone) -> Date? {
        let f = DateFormatter()
        f.locale = Locale(identifier: "en_US_POSIX")
        f.timeZone = tz
        f.dateFormat = "yyyy-MM-dd HH:mm"
        return f.date(from: date + " " + time)
    }

    static let days = ["Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"]
    static let months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"]

    /// "hari ini", "besok", atau "Sab 1 Nov".
    static func friendly(_ date: String, now: Date, _ tz: TimeZone) -> String {
        let today = ymd(now, tz)
        var cal = Calendar(identifier: .gregorian)
        cal.timeZone = tz
        let tomorrow = ymd(cal.date(byAdding: .day, value: 1, to: now) ?? now, tz)
        if date == today { return "hari ini" }
        if date == tomorrow { return "besok" }
        guard let d = due(date, "12:00", tz) else { return date }
        let c = cal.dateComponents([.weekday, .day, .month], from: d)
        return "\(days[(c.weekday ?? 1) - 1]) \(c.day ?? 0) \(months[(c.month ?? 1) - 1])"
    }
}

// MARK: - Ringkasan daftar untuk menu bar

struct TodoBuckets {
    var overdue: [Todo] = []
    var today: [Todo] = []
    var upcoming: [Todo] = []
    var noDate: [Todo] = []

    /// Angka di menu bar: hari ini + terlambat.
    var badge: Int { overdue.count + today.count }

    init(_ todos: [Todo], now: Date, tz: TimeZone) {
        let t = Clock.ymd(now, tz)
        for x in todos where x.status == "open" {
            if x.dueDate.isEmpty { noDate.append(x) }
            else if x.dueDate < t { overdue.append(x) }
            else if x.dueDate == t { today.append(x) }
            else { upcoming.append(x) }
        }
        // Urutan bawaan: yang paling terakhir dibuat di atas, yang paling lama di bawah (id naik sesuai waktu dibuat).
        // Mendatang tetap urut tanggal (dikelompokkan per hari di `upcomingByDay`); di dalam satu hari terbaru di atas.
        let newest: (Todo, Todo) -> Bool = { $0.id > $1.id }
        overdue.sort(by: newest)
        today.sort(by: newest)
        upcoming.sort { a, b in a.dueDate != b.dueDate ? a.dueDate < b.dueDate : a.id > b.id }
        noDate.sort(by: newest)
    }

    /// Todo mendatang dikelompokkan per tanggal (urut naik) untuk tampilan "Semua" di tab Manual.
    var upcomingByDay: [(date: String, todos: [Todo])] {
        var out: [(date: String, todos: [Todo])] = []
        for t in upcoming {
            if out.last?.date == t.dueDate { out[out.count - 1].todos.append(t) } else { out.append((t.dueDate, [t])) }
        }
        return out
    }

    /// Jumlah semua todo terbuka.
    var total: Int { overdue.count + today.count + upcoming.count + noDate.count }
}

// MARK: - Urutan manual (popover Mac: tahan ⌃ lalu seret ≡)

/// Urutan buatan pengguna di satu kelompok daftar (mis. "Hari ini", "Besok", "Belanja"), disimpan sebagai
/// daftar id (depan = lebih atas). Item yang belum punya urutan (mis. todo baru) tetap di posisi bawaannya
/// (menurut waktu); item yang punya urutan mengisi sisa posisi sesuai urutan itu.
/// Juga dipakai untuk urutan kelompok kategori (`LocalPrefs.todoGroupOrder`, kunci = nama kategori,
/// "" = Tanpa kategori): kelompok yang belum punya urutan tetap di posisi bawaannya (abjad).
enum ManualOrder {
    static func apply<T, K: Hashable>(_ items: [T], order: [K], id: (T) -> K) -> [T] {
        guard !order.isEmpty else { return items }
        var rank: [K: Int] = [:]
        for (i, x) in order.enumerated() where rank[x] == nil { rank[x] = i }
        let ranked = items.filter { rank[id($0)] != nil }.sorted { rank[id($0)]! < rank[id($1)]! }
        var next = ranked.makeIterator()
        return items.map { rank[id($0)] != nil ? next.next()! : $0 }
    }

    /// Simpan urutan baru satu kelompok: id kelompok itu dipindah ke belakang dengan urutan baru
    /// (urutan relatif kelompok lain tidak berubah). `keep` = id yang masih ada (sisanya dibuang).
    static func place<K: Hashable>(_ section: [K], in order: [K], keep: Set<K>) -> [K] {
        let s = Set(section)
        return order.filter { !s.contains($0) && keep.contains($0) } + section
    }

    /// Kembalikan kelompok ke urutan bawaan (menurut waktu).
    static func reset<K: Hashable>(_ section: [K], in order: [K]) -> [K] {
        let s = Set(section)
        return order.filter { !s.contains($0) }
    }
}

// MARK: - Perintah chat

/// Perintah garis miring di kotak pesan chat (tidak dikirim ke asisten).
/// `/clear` = hapus semua pesan (tetap lewat konfirmasi, sama dengan tombol hapus riwayat).
/// Sama dengan web (`ChatView.vue`) & Android (`MainModel.isClearCommand`).
enum ChatCommand {
    static func isClear(_ text: String) -> Bool {
        text.trimmingCharacters(in: .whitespacesAndNewlines).lowercased() == "/clear"
    }
}

// MARK: - Cari di popover (tab Todo & Pengingat)

/// Pencocokan kata kunci: dipecah per spasi, setiap kata harus ada di salah satu kolom
/// (urutan bebas; huruf besar/kecil & aksen diabaikan). Kata kunci kosong = semua cocok.
enum TextSearch {
    static func normalize(_ s: String) -> String {
        s.folding(options: [.caseInsensitive, .diacriticInsensitive, .widthInsensitive], locale: Locale(identifier: "id_ID"))
    }

    static func terms(_ query: String) -> [String] {
        normalize(query).split(whereSeparator: { $0.isWhitespace }).map(String.init)
    }

    static func matches(_ fields: [String], query: String) -> Bool {
        let words = terms(query)
        guard !words.isEmpty else { return true }
        let text = fields.map(normalize).joined(separator: "\n")
        return words.allSatisfy { text.contains($0) }
    }

    /// Todo: judul, detail, kategori.
    static func matches(_ t: Todo, query: String) -> Bool { matches([t.title, t.notes, t.list], query: query) }

    /// Catatan: judul, isi, kategori.
    static func matches(_ n: Note, query: String) -> Bool { matches([n.title, n.content, n.list], query: query) }

    /// Pengingat: judul, pesan, jadwal, dan judul todo terkait (bila ada).
    static func matches(_ r: Reminder, todoTitle: String? = nil, query: String) -> Bool {
        matches([r.title, r.message, r.scheduleText, todoTitle ?? ""], query: query)
    }
}

// MARK: - Pintasan papan ketik (Pengaturan → Pintasan)

/// Satu kombinasi tombol. `keyCode` = kode tombol fisik (kVK_* di Carbon; dipakai hotkey global & pencocokan
/// event), `chars` = karakter tombol tanpa modifier (keyEquivalent tombol & label), `mods` = gabungan
/// `KeyCombo.command/option/control/shift`.
struct KeyCombo: Equatable {
    var keyCode: Int
    var chars: String
    var mods: Int

    static let command = 1, option = 2, control = 4, shift = 8

    // Kode tombol fisik yang dipakai di sini (sama dengan kVK_* di Carbon.HIToolbox).
    static let tabKey = 0x30, spaceKey = 0x31, returnKey = 0x24, deleteKey = 0x33, forwardDeleteKey = 0x75, escapeKey = 0x35

    /// Label tombol khusus (yang karakternya tidak bisa ditampilkan).
    private static let specialLabels: [Int: String] = [
        tabKey: "⇥", spaceKey: "Spasi", returnKey: "↩", 0x4C: "⌤", deleteKey: "⌫", forwardDeleteKey: "⌦", escapeKey: "⎋",
        0x7B: "←", 0x7C: "→", 0x7D: "↓", 0x7E: "↑", 0x73: "↖", 0x77: "↘", 0x74: "⇞", 0x79: "⇟",
        0x7A: "F1", 0x78: "F2", 0x63: "F3", 0x76: "F4", 0x60: "F5", 0x61: "F6", 0x62: "F7", 0x64: "F8",
        0x65: "F9", 0x6D: "F10", 0x67: "F11", 0x6F: "F12", 0x69: "F13", 0x6B: "F14", 0x71: "F15",
    ]

    /// Tombol F1–F15: boleh tanpa ⌘ / ⌃ (tidak mengetik huruf).
    var isFunctionKey: Bool { KeyCombo.specialLabels[keyCode]?.hasPrefix("F") == true }

    var keyLabel: String { KeyCombo.specialLabels[keyCode] ?? chars.uppercased() }

    /// Urutan simbol modifier mengikuti macOS: ⌃ ⌥ ⇧ ⌘.
    var display: String {
        var s = ""
        if mods & KeyCombo.control != 0 { s += "⌃" }
        if mods & KeyCombo.option != 0 { s += "⌥" }
        if mods & KeyCombo.shift != 0 { s += "⇧" }
        if mods & KeyCombo.command != 0 { s += "⌘" }
        return s + keyLabel
    }

    /// Disimpan di UserDefaults sebagai "keyCode:mods:chars" (chars boleh berisi ':').
    var stored: String { "\(keyCode):\(mods):\(chars)" }

    init(keyCode: Int, chars: String, mods: Int) {
        self.keyCode = keyCode
        self.chars = chars.lowercased()
        self.mods = mods & (KeyCombo.command | KeyCombo.option | KeyCombo.control | KeyCombo.shift)
    }

    init?(stored: String) {
        let p = stored.split(separator: ":", maxSplits: 2, omittingEmptySubsequences: false)
        guard p.count == 3, let k = Int(p[0]), let m = Int(p[1]), k >= 0, !p[2].isEmpty else { return nil }
        self.init(keyCode: k, chars: String(p[2]), mods: m)
    }

    /// Sama tombol & modifier (karakter tidak dibandingkan: bisa beda menurut tata letak papan ketik).
    func same(_ o: KeyCombo) -> Bool { keyCode == o.keyCode && mods == o.mods }
}

/// Semua pintasan aplikasi Mac yang bisa diatur. Bawaan = pintasan yang sudah ada sebelumnya
/// (⌥⌘T, ⌘N, ⌘F, ⌘R) + pintasan baru (buka popover di tab terakhir, pindah tab).
enum ShortcutAction: String, CaseIterable {
    case toggleChat, togglePopover, tabChat, tabTodo, tabReminders, tabNotes, nextTab, previousTab, newItem, search, resync

    var title: String {
        switch self {
        case .toggleChat: return "Buka / tutup asisten"
        case .togglePopover: return "Buka / tutup AI Todo"
        case .tabChat: return "Tab Chat"
        case .tabTodo: return "Tab Todo"
        case .tabReminders: return "Tab Pengingat"
        case .tabNotes: return "Tab Catatan"
        case .nextTab: return "Tab berikutnya"
        case .previousTab: return "Tab sebelumnya"
        case .newItem: return "Todo / pengingat / catatan baru"
        case .search: return "Cari"
        case .resync: return "Sinkronkan ulang"
        }
    }

    var detail: String {
        switch self {
        case .toggleChat: return "Popover langsung di tab Chat, dari aplikasi mana pun."
        case .togglePopover: return "Sama dengan klik ikon di menu bar: popover di tab terakhir, dari aplikasi mana pun."
        case .tabChat, .tabTodo, .tabReminders, .tabNotes: return "Pindah tab di popover."
        case .nextTab, .previousTab: return "Pindah tab di popover secara berurutan (berputar)."
        case .newItem: return "Kartu tambah di popover, juga tombol ＋ di Pengaturan → Todo / Pengingat."
        case .search: return "Fokus ke kolom cari di tab Todo, Pengingat & Catatan."
        case .resync: return "Ambil ulang data dari server (tombol ↻)."
        }
    }

    /// Berlaku dari aplikasi mana pun (hotkey global), bukan hanya saat popover aktif.
    var isGlobal: Bool { self == .toggleChat || self == .togglePopover }

    var defaultCombo: KeyCombo {
        let cmd = KeyCombo.command, opt = KeyCombo.option, ctrl = KeyCombo.control, shift = KeyCombo.shift
        switch self {
        case .toggleChat: return KeyCombo(keyCode: 0x11, chars: "t", mods: cmd | opt)
        case .togglePopover: return KeyCombo(keyCode: 0x11, chars: "t", mods: cmd | opt | shift)
        case .tabChat: return KeyCombo(keyCode: 0x12, chars: "1", mods: cmd)
        case .tabTodo: return KeyCombo(keyCode: 0x13, chars: "2", mods: cmd)
        case .tabReminders: return KeyCombo(keyCode: 0x14, chars: "3", mods: cmd)
        case .tabNotes: return KeyCombo(keyCode: 0x15, chars: "4", mods: cmd)
        case .nextTab: return KeyCombo(keyCode: KeyCombo.tabKey, chars: "\t", mods: ctrl)
        case .previousTab: return KeyCombo(keyCode: KeyCombo.tabKey, chars: "\t", mods: ctrl | shift)
        case .newItem: return KeyCombo(keyCode: 0x2D, chars: "n", mods: cmd)
        case .search: return KeyCombo(keyCode: 0x03, chars: "f", mods: cmd)
        case .resync: return KeyCombo(keyCode: 0x0F, chars: "r", mods: cmd)
        }
    }
}

enum Shortcuts {
    /// Pintasan standar macOS yang tetap dipegang aplikasi (menu Edit, tutup, keluar, dsb.).
    static let reserved: [(KeyCombo, String)] = [
        (KeyCombo(keyCode: 0x08, chars: "c", mods: KeyCombo.command), "Salin"),
        (KeyCombo(keyCode: 0x09, chars: "v", mods: KeyCombo.command), "Tempel"),
        (KeyCombo(keyCode: 0x07, chars: "x", mods: KeyCombo.command), "Potong"),
        (KeyCombo(keyCode: 0x00, chars: "a", mods: KeyCombo.command), "Pilih semua"),
        (KeyCombo(keyCode: 0x06, chars: "z", mods: KeyCombo.command), "Urungkan"),
        (KeyCombo(keyCode: 0x06, chars: "z", mods: KeyCombo.command | KeyCombo.shift), "Ulangi"),
        (KeyCombo(keyCode: 0x0D, chars: "w", mods: KeyCombo.command), "Tutup"),
        (KeyCombo(keyCode: 0x0C, chars: "q", mods: KeyCombo.command), "Keluar"),
        (KeyCombo(keyCode: 0x2B, chars: ",", mods: KeyCombo.command), "Pengaturan"),
        (KeyCombo(keyCode: 0x04, chars: "h", mods: KeyCombo.command), "Sembunyikan"),
        (KeyCombo(keyCode: KeyCombo.tabKey, chars: "\t", mods: KeyCombo.command), "Ganti aplikasi"),
        (KeyCombo(keyCode: KeyCombo.spaceKey, chars: " ", mods: KeyCombo.command), "Spotlight"),
    ]

    /// Pintasan yang berlaku dari isi UserDefaults: kunci = `ShortcutAction.rawValue`, nilai = `KeyCombo.stored`,
    /// "" = dimatikan, tidak ada = bawaan. `chatHotkeyOff` = sakelar lama "Pintasan ⌥⌘T" (≤0.18) dimatikan.
    static func resolve(_ stored: [String: String], chatHotkeyOff: Bool = false) -> [ShortcutAction: KeyCombo] {
        var out: [ShortcutAction: KeyCombo] = [:]
        for a in ShortcutAction.allCases {
            if let s = stored[a.rawValue] {
                if let c = KeyCombo(stored: s) { out[a] = c }
            } else if !(a == .toggleChat && chatHotkeyOff) {
                out[a] = a.defaultCombo
            }
        }
        return out
    }

    /// nil = boleh dipakai untuk `action`; selain itu alasan penolakan (ditampilkan di Pengaturan).
    static func validate(_ c: KeyCombo, for action: ShortcutAction, in current: [ShortcutAction: KeyCombo]) -> String? {
        if c.mods & (KeyCombo.command | KeyCombo.control) == 0 && !c.isFunctionKey {
            return "Pakai ⌘ atau ⌃ (mis. ⌘\(c.keyLabel)) supaya tidak bentrok dengan mengetik."
        }
        if let r = reserved.first(where: { $0.0.same(c) }) {
            return "\(c.display) sudah dipakai macOS (\(r.1))."
        }
        if let other = current.first(where: { $0.key != action && $0.value.same(c) }) {
            return "\(c.display) sudah dipakai untuk “\(other.key.title)”."
        }
        return nil
    }

    /// Aksi (bukan global) yang cocok dengan tombol yang ditekan.
    static func action(keyCode: Int, mods: Int, in current: [ShortcutAction: KeyCombo]) -> ShortcutAction? {
        let pressed = KeyCombo(keyCode: keyCode, chars: "?", mods: mods)
        return ShortcutAction.allCases.first { !$0.isGlobal && current[$0]?.same(pressed) == true }
    }
}

// MARK: - Notifikasi lokal yang perlu dijadwalkan

struct PlannedNotification: Equatable {
    let id: String // stabil: sama → tidak dijadwalkan ulang
    let title: String
    let body: String
    let fireAt: Date
    let todoId: Int64?
    let reminderId: Int64?
}

enum NotificationPlan {
    static let dueLead: TimeInterval = 10 * 60
    static let maxPending = 50 // macOS membatasi jumlah notifikasi terjadwal

    /// Gabungkan kemunculan pengingat (dari server) + tenggat todo berjam.
    static func build(occurrences: [Occurrence], todos: [Todo], prefs: Prefs, tz: TimeZone, now: Date) -> [PlannedNotification] {
        var out: [PlannedNotification] = []
        for o in occurrences {
            guard let at = Clock.parseStamp(o.at), at > now else { continue }
            out.append(PlannedNotification(id: "rem-\(o.reminderId)-\(o.at)", title: o.title, body: o.body, fireAt: at,
                                           todoId: o.todoId, reminderId: o.reminderId))
        }
        if prefs.dueNotify {
            for t in todos where t.status == "open" && !t.dueTime.isEmpty {
                guard let due = Clock.due(t.dueDate, t.dueTime, tz) else { continue }
                let at = due.addingTimeInterval(-dueLead)
                guard at > now, at < now.addingTimeInterval(48 * 3600) else { continue }
                out.append(PlannedNotification(id: "due-\(t.id)-\(t.dueDate)T\(t.dueTime)", title: t.title,
                                               body: "Tenggat 10 menit lagi (\(t.dueTime))", fireAt: at, todoId: t.id, reminderId: nil))
            }
        }
        if prefs.hideContent {
            out = out.map { PlannedNotification(id: $0.id, title: "Pengingat", body: "Buka AI Todo untuk melihatnya",
                                                fireAt: $0.fireAt, todoId: $0.todoId, reminderId: $0.reminderId) }
        }
        out.sort { $0.fireAt < $1.fireAt }
        return Array(out.prefix(maxPending))
    }
}

// MARK: - Meegle (meegle-cli di Mac ini)

/// Sinkron otomatis Meegle: aplikasi Mac menjalankan `meegle` (meegle-cli, login akun Meegle pengguna sendiri)
/// lalu mengirim output mentahnya ke server (POST /api/integrations/meegle/sync); server yang membacanya.
/// Tidak ada token Meegle yang disentuh aplikasi ini — sesi login dikelola meegle-cli sendiri.
enum MeegleCLI {
    /// Shell untuk menjalankan `meegle`: shell login supaya PATH sama dengan Terminal (Homebrew, nvm, npm global).
    /// Bisa diganti untuk tes (mis. ["/bin/bash", "-c"] dengan meegle palsu di PATH).
    static var shell: [String] = FileManager.default.isExecutableFile(atPath: "/bin/zsh") ? ["/bin/zsh", "-lc"] : ["/bin/bash", "-lc"]
    /// Batas waktu satu perintah (detik).
    static var timeout: TimeInterval = 60
    /// Halaman `--action todo` maksimal (50 item per halaman).
    static let maxPages = 10
    /// Jeda sinkron otomatis (detik).
    static let interval: TimeInterval = 15 * 60
    /// Detail `workitem get` maksimal per sinkron (satu perintah per work item).
    static let maxDetails = 50

    enum Failure: Error, Equatable {
        case notInstalled, notLoggedIn, unreachable, failed(String)

        var description: String {
            switch self {
            case .notInstalled: return "meegle-cli belum terpasang — jalankan: npx @lark-project/meegle@latest install"
            case .notLoggedIn: return "meegle-cli belum login — jalankan: meegle auth login"
            case .unreachable: return "Meegle tidak bisa dihubungi, dicoba lagi nanti"
            case .failed(let m): return "meegle-cli gagal: \(m)"
            }
        }
    }

    struct Output { let status: Int32; let stdout: Data; let stderr: String }

    /// Perintah shell dengan argumen dikutip tunggal (argumen tetap dari aplikasi ini, bukan isian pengguna).
    static func command(_ args: [String]) -> String {
        (["meegle"] + args).map { "'" + $0.replacingOccurrences(of: "'", with: "'\\''") + "'" }.joined(separator: " ")
    }

    /// Jalankan `meegle args…` (sinkron; panggil di luar main thread).
    static func run(_ args: [String]) -> Output {
        let p = Process()
        p.executableURL = URL(fileURLWithPath: shell[0])
        p.arguments = Array(shell.dropFirst()) + [command(args)]
        var env = ProcessInfo.processInfo.environment
        env["MEEGLE_NO_UPDATE_CHECK"] = "1" // jangan tanya pembaruan (tidak ada terminal)
        p.environment = env
        let out = Pipe(), err = Pipe()
        p.standardOutput = out
        p.standardError = err
        p.standardInput = FileHandle.nullDevice
        do { try p.run() } catch { return Output(status: 127, stdout: Data(), stderr: error.localizedDescription) }
        // Baca sambil berjalan supaya pipa tidak penuh; hentikan kalau melewati batas waktu.
        let stdout = DataBox(), stderr = DataBox()
        let group = DispatchGroup()
        group.enter()
        DispatchQueue.global().async { stdout.data = out.fileHandleForReading.readDataToEndOfFile(); group.leave() }
        group.enter()
        DispatchQueue.global().async { stderr.data = err.fileHandleForReading.readDataToEndOfFile(); group.leave() }
        if group.wait(timeout: .now() + timeout) == .timedOut {
            p.terminate()
            _ = group.wait(timeout: .now() + 2)
            return Output(status: -1, stdout: Data(), stderr: "waktu habis")
        }
        p.waitUntilExit()
        return Output(status: p.terminationStatus, stdout: stdout.data, stderr: String(decoding: stderr.data, as: UTF8.self))
    }

    /// Penampung hasil baca pipa (masing-masing ditulis satu thread, dibaca setelah group.wait).
    private final class DataBox: @unchecked Sendable { var data = Data() }

    /// `meegle auth status --format json` → host aktif, mis. {"authenticated": true, "host": "meegle.com"}.
    static func host(fromAuthStatus data: Data) -> String? {
        guard let o = (try? JSONSerialization.jsonObject(with: data)) as? [String: Any],
              (o["authenticated"] as? Bool) == true else { return nil }
        return (o["host"] as? String)?.trimmingCharacters(in: .whitespaces)
    }

    /// Jumlah item di satu halaman output (list / items / data.list); nil = bukan JSON.
    static func itemCount(_ page: Any) -> Int? {
        if let a = page as? [Any] { return a.count }
        guard let o = page as? [String: Any] else { return nil }
        for k in ["list", "items", "work_items", "data", "result"] {
            if let v = o[k], let n = itemCount(v) { return n }
        }
        return nil
    }

    static func failure(_ o: Output) -> Failure {
        let text = o.stderr.trimmingCharacters(in: .whitespacesAndNewlines)
        if o.status == 127 || text.contains("command not found") || text.contains("not found: meegle") { return .notInstalled }
        let last = text.split(separator: "\n").last.map(String.init) ?? "kode \(o.status)"
        return .failed(String(last.prefix(200)))
    }

    /// Pasangan (work_item_id, project_key) unik dari halaman `mywork todo` — untuk `workitem get`.
    static func workItems(_ pages: [Any]) -> [(id: String, project: String)] {
        var out: [(id: String, project: String)] = []
        var seen = Set<String>()
        func text(_ v: Any?) -> String {
            if let s = v as? String { return s.trimmingCharacters(in: .whitespaces) }
            if let n = v as? NSNumber { return n.stringValue }
            return ""
        }
        for page in pages {
            guard let list = (page as? [String: Any])?["list"] as? [Any] else { continue }
            for el in list {
                guard let row = el as? [String: Any], let info = row["work_item_info"] as? [String: Any] else { continue }
                let id = text(info["work_item_id"]), project = text(row["project_key"])
                guard !id.isEmpty, !project.isEmpty, seen.insert(id).inserted else { continue }
                out.append((id, project))
            }
        }
        return out
    }

    struct Pages { let host: String; let todo: [Any]; let done: [Any]; var details: [Any] = []; var me: Any? = nil }

    /// Ambil work item yang ditugaskan ke pengguna (belum selesai, semua halaman) + yang baru selesai (halaman 1).
    static func collect() -> Result<Pages, Failure> {
        let auth = run(["auth", "status", "--format", "json"])
        switch auth.status {
        case 0: break
        case 1: return .failure(.notLoggedIn)
        case 2: return .failure(.unreachable)
        default: return .failure(failure(auth))
        }
        guard let host = host(fromAuthStatus: auth.stdout) else { return .failure(.notLoggedIn) }
        func page(_ action: String, _ n: Int) -> Result<Any, Failure> {
            let o = run(["mywork", "todo", "--action", action, "--page-num", String(n), "--format", "json"])
            guard o.status == 0 else { return .failure(failure(o)) }
            guard let v = try? JSONSerialization.jsonObject(with: o.stdout, options: [.fragmentsAllowed]) else {
                return .failure(.failed("output bukan JSON"))
            }
            return .success(v)
        }
        var todo: [Any] = []
        for n in 1...maxPages {
            let v: Any
            switch page("todo", n) {
            case .failure(let f): return .failure(f)
            case .success(let x): v = x
            }
            let count = itemCount(v) ?? 0
            if count > 0 || n == 1 { todo.append(v) }
            if count < 50 { break } // halaman terakhir (50 item per halaman)
        }
        var done: [Any] = []
        if case .success(let v) = page("done", 1), (itemCount(v) ?? 0) > 0 { done.append(v) }
        // Prioritas, node owner & nama pendek proyek (untuk tautan) tidak ada di mywork: ambil per item.
        // Gagal satu item tidak menggagalkan sinkron (item itu tampil tanpa prioritas/owner).
        var details: [Any] = []
        for w in workItems(todo).prefix(maxDetails) {
            let o = run(["workitem", "get", "--work-item-id", w.id, "--project-key", w.project, "--fields", #"["priority"]"#,
                         "--format", "json"])
            if o.status == 0, let v = try? JSONSerialization.jsonObject(with: o.stdout) { details.append(v) }
        }
        // Pengguna sendiri (untuk "sembunyikan owner kalau itu saya"); opsional.
        let meOut = run(["user", "me", "--format", "json"])
        let me = meOut.status == 0 ? try? JSONSerialization.jsonObject(with: meOut.stdout) : nil
        return .success(Pages(host: host, todo: todo, done: done, details: details, me: me))
    }
}
