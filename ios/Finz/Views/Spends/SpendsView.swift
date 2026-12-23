import SwiftUI

struct SpendsView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.colorScheme) private var scheme
    var onEdit: (Transaction) -> Void
    @State private var showCSV = false
    @State private var showAlert = false

    var body: some View {
        VStack(spacing: 0) {
            monthBar
            filterBar
            List {
                if store.filteredTransactions.isEmpty {
                    Text("No transactions for this month.")
                        .foregroundStyle(.secondary)
                } else {
                    ForEach(store.filteredTransactions) { txn in
                        Button { onEdit(txn) } label: {
                            TransactionRow(transaction: txn)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
            .listStyle(.plain)
        }
        .background(FinzTheme.background(scheme).ignoresSafeArea())
        .searchable(text: $store.searchText, prompt: "Search spends")
        .toolbar {
            ToolbarItem(placement: .topBarLeading) {
                Menu {
                    Button("Import CSV") { showCSV = true }
                    Button("Paste Bank Alert") { showAlert = true }
                } label: {
                    Image(systemName: "square.and.arrow.down")
                }
            }
        }
        .sheet(isPresented: $showCSV) { CSVImportSheet().environmentObject(store) }
        .sheet(isPresented: $showAlert) { BankAlertSheet().environmentObject(store) }
        .onChange(of: store.selectedMonth) { _, _ in
            Task { await store.refreshTransactions() }
        }
    }

    private var monthBar: some View {
        HStack {
            Button {
                store.selectedMonth = IST.shiftMonth(store.selectedMonth, by: -1)
            } label: {
                Image(systemName: "chevron.left")
            }
            Spacer()
            Text(IST.displayMonth(store.selectedMonth))
                .font(.headline)
            Spacer()
            Button {
                store.selectedMonth = IST.shiftMonth(store.selectedMonth, by: 1)
            } label: {
                Image(systemName: "chevron.right")
            }
        }
        .padding()
    }

    private var filterBar: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack {
                filterChip("All types", selected: store.typeFilter == nil) { store.typeFilter = nil }
                ForEach(TransactionType.allCases) { type in
                    filterChip(type.label, selected: store.typeFilter == type.rawValue) {
                        store.typeFilter = type.rawValue
                    }
                }
                filterChip("All categories", selected: store.categoryFilter == nil) { store.categoryFilter = nil }
                ForEach(SpendCategory.all, id: \.self) { category in
                    filterChip(category, selected: store.categoryFilter == category) {
                        store.categoryFilter = category
                    }
                }
            }
            .padding(.horizontal)
            .padding(.bottom, 8)
        }
    }

    private func filterChip(_ title: String, selected: Bool, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Text(title)
                .font(.caption.weight(.semibold))
                .padding(.horizontal, 10)
                .padding(.vertical, 6)
                .background(selected ? FinzTheme.gold : Color.primary.opacity(0.06), in: Capsule())
                .foregroundStyle(selected ? FinzTheme.ink : Color.primary)
        }
        .buttonStyle(.plain)
    }
}
