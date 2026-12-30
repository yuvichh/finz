import Foundation

enum IST {
    static let timeZone = TimeZone(identifier: "Asia/Kolkata") ?? TimeZone(secondsFromGMT: 19800)!

    static var calendar: Calendar {
        var cal = Calendar(identifier: .gregorian)
        cal.timeZone = timeZone
        return cal
    }

    static func now() -> Date { Date() }

    static func todayString() -> String { dateString(from: now()) }

    static func monthString(from date: Date = now()) -> String {
        let c = calendar.dateComponents([.year, .month], from: date)
        return String(format: "%04d-%02d", c.year ?? 2026, c.month ?? 1)
    }

    static func dateString(from date: Date) -> String {
        let c = calendar.dateComponents([.year, .month, .day], from: date)
        return String(format: "%04d-%02d-%02d", c.year ?? 2026, c.month ?? 1, c.day ?? 1)
    }

    static func parseDate(_ value: String?) -> Date? {
        guard let value, !value.isEmpty else { return nil }
        let parts = value.split(separator: "-")
        guard parts.count >= 3,
              let y = Int(parts[0]), let m = Int(parts[1]), let d = Int(parts[2].prefix(2)) else { return nil }
        return calendar.date(from: DateComponents(year: y, month: m, day: d))
    }

    static func parseMonth(_ value: String) -> Date? {
        let parts = value.split(separator: "-")
        guard parts.count >= 2, let y = Int(parts[0]), let m = Int(parts[1]) else { return nil }
        return calendar.date(from: DateComponents(year: y, month: m, day: 1))
    }

    static func displayDate(_ value: String?) -> String {
        guard let date = parseDate(value) else { return value ?? "—" }
        let f = DateFormatter()
        f.timeZone = timeZone
        f.dateFormat = "d MMM yyyy"
        return f.string(from: date)
    }

    static func displayMonth(_ value: String) -> String {
        guard let date = parseMonth(value) else { return value }
        let f = DateFormatter()
        f.timeZone = timeZone
        f.dateFormat = "MMMM yyyy"
        return f.string(from: date)
    }

    static func shiftMonth(_ value: String, by delta: Int) -> String {
        guard let date = parseMonth(value),
              let next = calendar.date(byAdding: .month, value: delta, to: date) else { return value }
        return monthString(from: next)
    }

    static func daysInMonth(year: Int, month: Int) -> Int {
        let comps = DateComponents(year: year, month: month)
        guard let date = calendar.date(from: comps),
              let range = calendar.range(of: .day, in: .month, for: date) else { return 30 }
        return range.count
    }
}

enum MoneyFormat {
    static func string(minor: Int64, currency: String = "INR", signed: Bool = false) -> String {
        if currency.uppercased() == "USD" {
            return usd(minor: minor, signed: signed)
        }
        return inr(minor: minor, signed: signed)
    }

    static func inr(minor: Int64, signed: Bool = false) -> String {
        let negative = minor < 0
        let absValue = minor == Int64.min ? Int64.max : abs(minor)
        let rupees = absValue / 100
        let paise = absValue % 100
        let grouped = indianGroup(rupees)
        let body = paise == 0 ? "₹\(grouped)" : "₹\(grouped).\(String(format: "%02d", paise))"
        if signed {
            if minor > 0 { return "+\(body)" }
            if minor < 0 { return "−\(body)" }
            return body
        }
        return negative ? "−\(body)" : body
    }

    static func usd(minor: Int64, signed: Bool = false) -> String {
        let negative = minor < 0
        let absValue = minor == Int64.min ? Int64.max : abs(minor)
        let dollars = absValue / 100
        let cents = absValue % 100
        let formatter = NumberFormatter()
        formatter.numberStyle = .decimal
        formatter.groupingSeparator = ","
        formatter.usesGroupingSeparator = true
        let grouped = formatter.string(from: NSNumber(value: dollars)) ?? "\(dollars)"
        let body = cents == 0 ? "$\(grouped)" : "$\(grouped).\(String(format: "%02d", cents))"
        if signed {
            if minor > 0 { return "+\(body)" }
            if minor < 0 { return "−\(body)" }
            return body
        }
        return negative ? "−\(body)" : body
    }

    static func indianGroup(_ n: Int64) -> String {
        let s = String(n)
        if s.count <= 3 { return s }
        let tail = String(s.suffix(3))
        var head = String(s.dropLast(3))
        var parts: [String] = []
        while head.count > 2 {
            parts.insert(String(head.suffix(2)), at: 0)
            head = String(head.dropLast(2))
        }
        if !head.isEmpty { parts.insert(head, at: 0) }
        return (parts + [tail]).joined(separator: ",")
    }

    static func parseMajorToMinor(_ text: String) -> Int64? {
        let cleaned = text.replacingOccurrences(of: ",", with: "").trimmingCharacters(in: .whitespaces)
        guard !cleaned.isEmpty, let value = Double(cleaned) else { return nil }
        return Int64((value * 100.0).rounded())
    }

    static func bpsPercent(_ bps: Int?) -> String {
        let value = Double(bps ?? 0) / 100.0
        return String(format: "%.2f%%", value)
    }

    static func fxRate(micros: Int64?) -> String {
        let value = Double(micros ?? 0) / 1_000_000.0
        return String(format: "%.4f", value)
    }
}
