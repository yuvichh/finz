import Foundation

struct CachedSnapshot: Codable {
    var savedAt: Date
    var dashboard: Dashboard?
    var accounts: [Account]
    var transactions: [Transaction]
    var commitments: [Commitment]
    var goals: [SavingsGoal]
    var deposits: [Deposit]
    var holdings: [Holding]
    var floor: FloorState?
    var netWorth: NetWorth?
    var fx: FXRate?
    var settings: AppSettingsPayload?
    var portfolio: PortfolioBreakdown?
}

enum SnapshotCache {
    private static var url: URL {
        let dir = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first
            ?? FileManager.default.temporaryDirectory
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        return dir.appendingPathComponent("finz-snapshot.json")
    }

    static func save(_ snapshot: CachedSnapshot) {
        let encoder = JSONEncoder()
        encoder.dateEncodingStrategy = .iso8601
        guard let data = try? encoder.encode(snapshot) else { return }
        try? data.write(to: url, options: .atomic)
    }

    static func load() -> CachedSnapshot? {
        guard let data = try? Data(contentsOf: url) else { return nil }
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .iso8601
        return try? decoder.decode(CachedSnapshot.self, from: data)
    }

    static func clear() {
        try? FileManager.default.removeItem(at: url)
    }
}

struct PendingSpend: Codable, Identifiable {
    var id: String
    var write: TransactionWrite
}

enum PendingSpendQueue {
    private static let key = "finz.pendingSpends"

    static func load() -> [PendingSpend] {
        guard let data = UserDefaults.standard.data(forKey: key) else { return [] }
        return (try? JSONDecoder().decode([PendingSpend].self, from: data)) ?? []
    }

    static func save(_ items: [PendingSpend]) {
        let data = try? JSONEncoder().encode(items)
        UserDefaults.standard.set(data, forKey: key)
    }

    static func enqueue(_ item: PendingSpend) {
        var items = load()
        if items.contains(where: { $0.id == item.id }) { return }
        items.append(item)
        save(items)
    }

    static func remove(id: String) {
        save(load().filter { $0.id != id })
    }
}
