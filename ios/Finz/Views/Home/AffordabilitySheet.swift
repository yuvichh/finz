import SwiftUI

struct AffordabilitySheet: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    @State private var digits = ""
    @State private var result: AffordabilityResult?
    @State private var loading = false

    var body: some View {
        NavigationStack {
            VStack(spacing: 16) {
                Text("Can I buy this?")
                    .font(.title2.weight(.semibold))
                Text(MoneyFormat.inr(minor: MoneyFormat.parseMajorToMinor(digits) ?? 0))
                    .font(.system(size: 40, weight: .semibold, design: .rounded))
                    .monospacedDigit()
                AmountKeypad(digits: $digits)
                Button(loading ? "Checking…" : "Check") {
                    Task { await run() }
                }
                .buttonStyle(.borderedProminent)
                .disabled((MoneyFormat.parseMajorToMinor(digits) ?? 0) <= 0 || loading)

                if result == nil, let error = store.lastError {
                    Text(error).font(.footnote).foregroundStyle(.secondary)
                }
                if let result {
                    FinzCard {
                        VStack(alignment: .leading, spacing: 8) {
                            Text(verdictTitle(result))
                                .font(.headline)
                                .foregroundStyle(verdictColor(result))
                            row("Safe to spend now", result.safeToSpendMinor)
                            row("After purchase", result.postPurchaseSafeToSpendMinor)
                            row("Per day now", result.currentPerDayMinor)
                            row("Per day after", result.newPerDayMinor)
                            Text("\(result.daysRemaining ?? 0) days until payday")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                        }
                    }
                }
                Spacer()
            }
            .padding()
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Close") { dismiss() }
                }
            }
        }
    }

    private func row(_ title: String, _ minor: Int64?) -> some View {
        HStack {
            Text(title)
            Spacer()
            MoneyText(minor: minor ?? 0, font: .subheadline)
        }
    }

    private func verdictTitle(_ result: AffordabilityResult) -> String {
        switch result.parsedVerdict {
        case .safe: return "Safe to buy"
        case .tight: return "Tight, but possible"
        case .breaksFloor: return "This would break your floor"
        }
    }

    private func verdictColor(_ result: AffordabilityResult) -> Color {
        switch result.parsedVerdict {
        case .safe: return FinzTheme.positive
        case .tight: return FinzTheme.tight
        case .breaksFloor: return FinzTheme.negative
        }
    }

    private func run() async {
        guard let amount = MoneyFormat.parseMajorToMinor(digits) else { return }
        loading = true
        result = await store.checkAffordability(amount: amount, accountId: nil)
        loading = false
    }
}
