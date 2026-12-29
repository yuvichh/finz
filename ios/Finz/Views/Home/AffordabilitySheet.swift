import SwiftUI

struct AffordabilitySheet: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    @State private var digits = ""
    @State private var result: AffordabilityResult?
    @State private var loading = false

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: FinzTheme.spaceL) {
                    Text("Can I buy this?")
                        .font(.title2.weight(.semibold))
                        .foregroundStyle(FinzTheme.primaryText)
                    Text(MoneyFormat.inr(minor: MoneyFormat.parseMajorToMinor(digits) ?? 0))
                        .font(.largeTitle.weight(.bold))
                        .monospacedDigit()
                        .foregroundStyle(FinzTheme.primaryText)
                        .frame(maxWidth: .infinity)
                        .minimumScaleFactor(0.6)
                    AmountKeypad(digits: $digits)
                    Button(loading ? "Checking…" : "Check") {
                        Task { await run() }
                    }
                    .buttonStyle(.borderedProminent)
                    .frame(maxWidth: .infinity, minHeight: FinzTheme.minTarget)
                    .disabled((MoneyFormat.parseMajorToMinor(digits) ?? 0) <= 0 || loading)

                    if result == nil, let error = store.lastError {
                        StatusBanner(text: error, tone: .warning)
                    }
                    if let result {
                        FinzCard {
                            VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
                                Text(verdictTitle(result))
                                    .font(.headline)
                                    .foregroundStyle(verdictColor(result))
                                row("Safe to spend now", result.safeToSpendMinor)
                                row("After purchase", result.postPurchaseSafeToSpendMinor)
                                row("Per day now", result.currentPerDayMinor)
                                row("Per day after", result.newPerDayMinor)
                                Text("\(result.daysRemaining ?? 0) days until payday")
                                    .font(.caption)
                                    .foregroundStyle(FinzTheme.secondaryText)
                            }
                        }
                    }
                }
                .padding(FinzTheme.spaceL)
            }
            .finzScreen()
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Close") { dismiss() }
                }
            }
        }
        .presentationDetents([.large])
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
        case .tight: return FinzTheme.warning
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
