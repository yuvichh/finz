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
                    ForEach(store.floor?.history ?? []) { item in
                        VStack(alignment: .leading, spacing: 4) {
                            Text(IST.displayDate(item.date)).font(.caption).foregroundStyle(.secondary)
                            HStack {
                                MoneyText(minor: item.previousAmountMinor ?? 0, font: .subheadline)
                                Image(systemName: "arrow.right")
                                MoneyText(minor: item.newAmountMinor ?? 0, font: .subheadline)
                            }
                            Text(item.reason ?? "").font(.footnote)
                        }
                        .padding(.vertical, 4)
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
                amount = String(format: "%.2f", Double(store.floor?.currentFloorMinor ?? 0) / 100.0)
            }
        }
    }
}
