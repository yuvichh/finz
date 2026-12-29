import SwiftUI

struct CheckInSheet: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss

    @State private var balances: [String: String] = [:]
    @State private var preview: CheckinPreview?
    @State private var loading = false
    @State private var changeFloor = false
    @State private var newFloor = ""
    @State private var floorReason = "Updated during bank check-in"

    var body: some View {
        NavigationStack {
            Form {
                Section("Latest bank balances") {
                    ForEach(store.accounts.filter { $0.accountType == .bank || $0.accountType == .cash }) { account in
                        VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
                            Text(account.displayName)
                                .font(.body.weight(.medium))
                            Text("Now \(MoneyFormat.inr(minor: account.balanceMinor ?? 0))")
                                .font(.caption)
                                .foregroundStyle(FinzTheme.secondaryText)
                            TextField("Reported balance", text: binding(for: account.id))
                                .keyboardType(.decimalPad)
                        }
                        .padding(.vertical, FinzTheme.spaceXS)
                    }
                }

                Section {
                    Toggle("Also update savings floor", isOn: $changeFloor)
                    if changeFloor {
                        TextField("New floor (₹)", text: $newFloor)
                            .keyboardType(.decimalPad)
                        TextField("Reason", text: $floorReason)
                    }
                    Button(loading ? "Checking…" : "Preview drop") {
                        Task { await runPreview() }
                    }
                    .disabled(loading)
                    if preview == nil, let error = store.lastError {
                        Text(error).font(.footnote).foregroundStyle(FinzTheme.secondaryText)
                    }
                }

                if let preview {
                    Section("Live preview") {
                        ForEach(preview.accounts ?? []) { row in
                            VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
                                Text(row.accountName ?? "Account")
                                    .font(.headline)
                                previewLine("Drop", row.dropMinor)
                                previewLine("Logged spends", row.loggedSpendMinor)
                                previewLine("Logged income", row.loggedIncomeMinor)
                                previewLine("Unaccounted", row.unaccountedMinor)
                                if let suggestion = row.suggestedAdjustment {
                                    Text("Correction, not income: \(suggestion.category ?? "Miscellaneous / Unaccounted") \(MoneyFormat.inr(minor: suggestion.amountMinor ?? 0, signed: true))")
                                        .font(.caption)
                                        .foregroundStyle(FinzTheme.secondaryText)
                                        .fixedSize(horizontal: false, vertical: true)
                                }
                            }
                            .padding(.vertical, FinzTheme.spaceXS)
                        }
                        HStack {
                            Text("Total unaccounted")
                            Spacer()
                            MoneyText(minor: preview.totalUnaccountedMinor ?? 0, signed: true)
                        }
                    }
                    Section {
                        Button("Confirm and reconcile") {
                            Task { await commit() }
                        }
                        .font(.headline)
                    }
                }
            }
            .navigationTitle("Bank check-in")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Close") { dismiss() }
                }
            }
            .onAppear {
                for account in store.accounts where account.accountType == .bank || account.accountType == .cash {
                    balances[account.id] = majorAmount(account.balanceMinor ?? 0)
                }
                newFloor = majorAmount(store.floor?.currentFloorMinor ?? 0)
            }
        }
    }

    private func binding(for id: String) -> Binding<String> {
        Binding(
            get: { balances[id] ?? "" },
            set: { balances[id] = $0 }
        )
    }

    private func previewLine(_ title: String, _ minor: Int64?) -> some View {
        HStack {
            Text(title).foregroundStyle(FinzTheme.secondaryText)
            Spacer()
            MoneyText(minor: minor ?? 0, signed: true, font: .subheadline)
        }
        .font(.subheadline)
    }

    private func request() -> CheckinRequest {
        let items = balances.compactMap { id, text -> CheckinBalance? in
            guard let minor = MoneyFormat.parseMajorToMinor(text) else { return nil }
            return CheckinBalance(accountId: id, reportedBalanceMinor: minor)
        }
        var floor: FloorChange?
        if changeFloor, let amount = MoneyFormat.parseMajorToMinor(newFloor) {
            floor = FloorChange(newAmountMinor: amount, reason: floorReason)
        }
        return CheckinRequest(balances: items, floorChange: floor)
    }

    private func runPreview() async {
        loading = true
        preview = await store.previewCheckin(request())
        loading = false
    }

    private func commit() async {
        loading = true
        await store.commitCheckin(request())
        loading = false
        dismiss()
    }

    private func majorAmount(_ minor: Int64) -> String {
        if minor % 100 == 0 { return String(minor / 100) }
        return String(format: "%.2f", Double(minor) / 100.0)
    }
}
