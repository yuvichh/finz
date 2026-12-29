import SwiftUI

struct TransactionRow: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dynamicTypeSize) private var typeSize
    @Environment(\.horizontalSizeClass) private var sizeClass
    let transaction: Transaction
    var showsDate: Bool = false

    var body: some View {
        Group {
            if typeSize.isAccessibilitySize {
                VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
                    HStack(alignment: .top, spacing: FinzTheme.spaceM) {
                        icon
                        titles
                    }
                    amount
                        .frame(maxWidth: .infinity, alignment: .trailing)
                }
            } else {
                HStack(spacing: FinzTheme.spaceM) {
                    icon
                    titles
                    Spacer(minLength: FinzTheme.spaceS)
                    amount
                }
            }
        }
        .padding(.vertical, 6)
        .frame(minHeight: FinzTheme.minTarget)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
        .accessibilityLabel("\(title), \(MoneyFormat.string(minor: transaction.signedAmount, signed: true)), \(subtitle)")
    }

    private var icon: some View {
        ZStack {
            RoundedRectangle(cornerRadius: FinzTheme.radiusS, style: .continuous)
                .fill(iconColor.opacity(0.14))
                .frame(width: 40, height: 40)
            Image(systemName: CategoryIcon.symbol(for: transaction.category))
                .font(.body.weight(.semibold))
                .foregroundStyle(iconColor)
        }
        .accessibilityHidden(true)
    }

    private var titles: some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(title)
                .font(.body.weight(.medium))
                .foregroundStyle(FinzTheme.primaryText)
                .lineLimit(typeSize.isAccessibilitySize ? 4 : 2)
                .truncationMode(.tail)
                .multilineTextAlignment(.leading)
                .fixedSize(horizontal: false, vertical: true)
                .layoutPriority(1)
            Text(subtitle)
                .font(.caption)
                .foregroundStyle(FinzTheme.secondaryText)
                .lineLimit(typeSize.isAccessibilitySize ? 3 : 2)
                .fixedSize(horizontal: false, vertical: true)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var amount: some View {
        MoneyText(
            minor: transaction.signedAmount,
            signed: true,
            font: .body,
            weight: .semibold,
            color: amountColor
        )
    }

    private var title: String {
        if let note = transaction.note, !note.isEmpty, transaction.txnType == .expense || transaction.txnType == .income {
            return note
        }
        if transaction.txnType == .adjustment {
            return transaction.note?.isEmpty == false ? transaction.note! : "Balance correction"
        }
        if transaction.txnType == .transfer {
            return transaction.category ?? "Transfer"
        }
        return transaction.category ?? transaction.txnType.label
    }

    private var subtitle: String {
        let account = store.accountName(transaction.accountId)
        let kind = transaction.txnType.label
        if transaction.txnType == .adjustment {
            if showsDate {
                return "Correction · \(account) · \(shortDate(transaction.occurredOn))"
            }
            return "Correction · \(account)"
        }
        if transaction.txnType == .transfer {
            if showsDate {
                return "Transfer · \(account) · \(shortDate(transaction.occurredOn))"
            }
            return "Transfer · \(account)"
        }
        if showsDate {
            return "\(account) · \(shortDate(transaction.occurredOn))"
        }
        return "\(transaction.category ?? kind) · \(account)"
    }

    private func shortDate(_ value: String?) -> String {
        guard let date = IST.parseDate(value) else { return value ?? "—" }
        let f = DateFormatter()
        f.timeZone = IST.timeZone
        f.dateFormat = "d MMM"
        return f.string(from: date)
    }

    private var iconColor: Color {
        switch transaction.txnType {
        case .income: return FinzTheme.positive
        case .expense: return FinzTheme.negative
        case .transfer, .adjustment: return FinzTheme.accent
        }
    }

    private var amountColor: Color {
        switch transaction.txnType {
        case .income: return FinzTheme.positive
        case .expense: return FinzTheme.primaryText
        case .transfer, .adjustment: return FinzTheme.secondaryText
        }
    }
}

struct AmountKeypad: View {
    @Binding var digits: String

    private let keys = ["1", "2", "3", "4", "5", "6", "7", "8", "9", ".", "0", "⌫"]

    var body: some View {
        LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 8), count: 3), spacing: 8) {
            ForEach(keys, id: \.self) { key in
                Button {
                    tap(key)
                } label: {
                    Text(key)
                        .font(.title2.weight(.semibold))
                        .foregroundStyle(FinzTheme.primaryText)
                        .frame(maxWidth: .infinity, minHeight: 44)
                        .background(FinzTheme.surfaceRaised, in: RoundedRectangle(cornerRadius: FinzTheme.radiusS, style: .continuous))
                }
                .buttonStyle(.plain)
                .accessibilityLabel(key == "⌫" ? "Delete" : key)
            }
        }
    }

    private func tap(_ key: String) {
        UIImpactFeedbackGenerator(style: .light).impactOccurred()
        if key == "⌫" {
            if !digits.isEmpty { digits.removeLast() }
            return
        }
        if key == "." {
            if digits.contains(".") { return }
            digits = digits.isEmpty ? "0." : digits + "."
            return
        }
        if let dot = digits.firstIndex(of: ".") {
            let decimals = digits[digits.index(after: dot)...]
            if decimals.count >= 2 { return }
        }
        if digits == "0" { digits = key; return }
        digits.append(key)
    }
}
