import SwiftUI

struct FloorSheet: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    @State private var amount = ""
    @State private var reason = ""

    var body: some View {
        NavigationStack {
            List {
                Section("Current floor") {
                    MoneyText(minor: store.floor?.currentFloorMinor ?? 0, font: .title)
                    Text("A floor change is a dated event. It is never income.")
                        .font(.footnote)
                        .foregroundStyle(FinzTheme.secondaryText)
                    TextField("New amount (₹)", text: $amount)
                        .keyboardType(.decimalPad)
                    TextField("Reason", text: $reason)
                    Button("Update floor") {
                        Task {
                            if let minor = MoneyFormat.parseMajorToMinor(amount) {
                                await store.updateFloor(amount: minor, reason: reason.isEmpty ? "Manual adjustment" : reason)
                                dismiss()
                            }
                        }
                    }
                    .disabled(MoneyFormat.parseMajorToMinor(amount) == nil)
                }
                Section("History") {
                    if (store.floor?.history ?? []).isEmpty {
                        EmptyState(title: "No floor changes yet", detail: "Each update is stored with its date and reason.", systemImage: "clock")
                    } else {
                        ForEach(store.floor?.history ?? []) { item in
                            VStack(alignment: .leading, spacing: 4) {
                                Text(IST.displayDate(item.date))
                                    .font(.caption)
                                    .foregroundStyle(FinzTheme.secondaryText)
                                HStack {
                                    MoneyText(minor: item.previousAmountMinor ?? 0, font: .subheadline)
                                    Image(systemName: "arrow.right")
                                        .foregroundStyle(FinzTheme.secondaryText)
                                    MoneyText(minor: item.newAmountMinor ?? 0, font: .subheadline)
                                }
                                Text(item.reason ?? "")
                                    .font(.footnote)
                                    .foregroundStyle(FinzTheme.primaryText)
                            }
                            .padding(.vertical, 4)
                        }
                    }
                }
            }
            .navigationTitle("Savings floor")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Close") { dismiss() }
                }
            }
            .onAppear {
                let minor = store.floor?.currentFloorMinor ?? 0
                amount = minor % 100 == 0 ? String(minor / 100) : String(format: "%.2f", Double(minor) / 100.0)
            }
        }
    }
}
