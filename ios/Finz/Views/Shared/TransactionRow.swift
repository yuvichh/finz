import SwiftUI

struct TransactionRow: View {
    @EnvironmentObject private var store: FinzStore
    let transaction: Transaction

    var body: some View {
        HStack(spacing: 12) {
            ZStack {
                Circle()
                    .fill(iconColor.opacity(0.15))
                    .frame(width: 40, height: 40)
                Image(systemName: icon)
                    .foregroundStyle(iconColor)
            }
            VStack(alignment: .leading, spacing: 2) {
                Text(transaction.category ?? transaction.txnType.label)
                    .font(.body.weight(.medium))
                Text(subtitle)
                    .font(.caption)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
            }
            Spacer()
            MoneyText(
                minor: transaction.signedAmount,
                signed: true,
                font: .body,
                weight: .semibold
            )
            .foregroundStyle(transaction.signedAmount < 0 ? Color.primary : FinzTheme.positive)
        }
        .padding(.vertical, 4)
        .contentShape(Rectangle())
    }

    private var subtitle: String {
        let account = store.accountName(transaction.accountId)
        let date = IST.displayDate(transaction.occurredOn)
        if let note = transaction.note, !note.isEmpty {
            return "\(note) · \(account) · \(date)"
        }
        return "\(account) · \(date)"
    }

    private var icon: String {
        switch transaction.txnType {
        case .income: return "arrow.down.left"
        case .transfer: return "arrow.left.arrow.right"
        case .adjustment: return "slider.horizontal.3"
        case .expense: return "arrow.up.right"
        }
    }

    private var iconColor: Color {
        transaction.txnType == .income ? FinzTheme.positive : FinzTheme.gold
    }
}

struct AmountKeypad: View {
    @Binding var digits: String

    private let keys = ["1", "2", "3", "4", "5", "6", "7", "8", "9", ".", "0", "⌫"]

    var body: some View {
        LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 10), count: 3), spacing: 10) {
            ForEach(keys, id: \.self) { key in
                Button {
                    tap(key)
                } label: {
                    Text(key)
                        .font(.title2.weight(.semibold))
                        .frame(maxWidth: .infinity, minHeight: 52)
                        .background(Color.primary.opacity(0.06), in: RoundedRectangle(cornerRadius: 12, style: .continuous))
                }
                .buttonStyle(.plain)
            }
        }
    }

    private func tap(_ key: String) {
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
