import SwiftUI

struct SpendsView: View {
    @EnvironmentObject private var store: FinzStore
    var onEdit: (Transaction) -> Void
    @State private var showCSV = false
    @State private var showAlert = false
    @State private var pendingDelete: Transaction?

    var body: some View {
        VStack(spacing: 0) {
            monthBar
            filterBar
            List {
                if store.filteredTransactions.isEmpty {
                    EmptyState(
                        title: "No transactions",
                        detail: "Nothing matches this month, search, or filter.",
                        systemImage: "magnifyingglass"
                    )
                    .listRowBackground(Color.clear)
                } else {
                    ForEach(groupedDays, id: \.day) { group in
                        Section(IST.displayDate(group.day)) {
                            ForEach(group.items) { txn in
                                Button { onEdit(txn) } label: {
                                    TransactionRow(transaction: txn)
                                }
                                .buttonStyle(.plain)
                                .listRowBackground(FinzTheme.surface)
                                .swipeActions(edge: .trailing, allowsFullSwipe: false) {
                                    Button("Delete", role: .destructive) { pendingDelete = txn }
                                    Button("Edit") { onEdit(txn) }
                                        .tint(FinzTheme.accent)
                                }
                            }
                        }
                    }
                }
            }
            .listStyle(.insetGrouped)
            .scrollContentBackground(.hidden)
            .contentMargins(.top, 0, for: .scrollContent)
            .listSectionSpacing(FinzTheme.spaceS)
        }
        .finzScreen()
        .searchable(text: $store.searchText, placement: .navigationBarDrawer(displayMode: .always), prompt: "Search spends")
        .toolbar {
            ToolbarItem(placement: .topBarLeading) {
                Menu {
                    Button("Import CSV") { showCSV = true }
                    Button("Paste Bank Alert") { showAlert = true }
                } label: {
                    Image(systemName: "square.and.arrow.down")
                }
                .accessibilityLabel("Import")
            }
        }
        .sheet(isPresented: $showCSV) { CSVImportSheet().environmentObject(store) }
        .sheet(isPresented: $showAlert) { BankAlertSheet().environmentObject(store) }
        .confirmationDialog("Delete this transaction?", isPresented: Binding(
            get: { pendingDelete != nil },
            set: { if !$0 { pendingDelete = nil } }
        ), titleVisibility: .visible) {
            Button("Delete", role: .destructive) {
                if let id = pendingDelete?.id {
                    Task { await store.deleteTransaction(id) }
                }
                pendingDelete = nil
            }
        }
        .onChange(of: store.selectedMonth) { _, _ in
            Task { await store.refreshTransactions() }
        }
    }

    private var groupedDays: [(day: String, items: [Transaction])] {
        let groups = Dictionary(grouping: store.filteredTransactions) { $0.occurredOn ?? "" }
        return groups.keys.sorted(by: >).map { day in
            (day, groups[day] ?? [])
        }
    }

    private var monthBar: some View {
        HStack {
            Button {
                store.selectedMonth = IST.shiftMonth(store.selectedMonth, by: -1)
            } label: {
                Image(systemName: "chevron.left")
                    .frame(width: FinzTheme.minTarget, height: FinzTheme.minTarget)
            }
            .accessibilityLabel("Previous month")
            Spacer()
            Text(IST.displayMonth(store.selectedMonth))
                .font(.headline)
            Spacer()
            Button {
                store.selectedMonth = IST.shiftMonth(store.selectedMonth, by: 1)
            } label: {
                Image(systemName: "chevron.right")
                    .frame(width: FinzTheme.minTarget, height: FinzTheme.minTarget)
            }
            .accessibilityLabel("Next month")
        }
        .padding(.horizontal, FinzTheme.spaceL)
        .padding(.vertical, 0)
    }

    private var filterBar: some View {
        VStack(alignment: .leading, spacing: FinzTheme.spaceXS) {
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: FinzTheme.spaceS) {
                    FilterChip(title: "All", selected: store.typeFilter == nil) { store.typeFilter = nil }
                    ForEach(TransactionType.allCases) { type in
                        FilterChip(title: type.label, selected: store.typeFilter == type.rawValue) {
                            store.typeFilter = type.rawValue
                        }
                    }
                }
                .padding(.horizontal, FinzTheme.spaceL)
            }
            .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: FinzTheme.spaceS) {
                    FilterChip(title: "All categories", selected: store.categoryFilter == nil) { store.categoryFilter = nil }
                    ForEach(SpendCategory.all, id: \.self) { category in
                        FilterChip(title: category, selected: store.categoryFilter == category) {
                            store.categoryFilter = category
                        }
                    }
                }
                .padding(.horizontal, FinzTheme.spaceL)
            }
            .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
        }
    }
}
