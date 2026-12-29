import SwiftUI

struct HomeView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.colorScheme) private var scheme

    var onEdit: (Transaction) -> Void
    var onQuickAdd: () -> Void

    @State private var showCheckin = false
    @State private var showFloor = false
    @State private var showAfford = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                if let message = store.statusMessage {
                    StatusBanner(text: message, tone: .warning)
                }
                if let error = store.lastError, store.dashboard == nil, !store.usingMock {
                    StatusBanner(text: error, tone: .warning)
                    Button("Retry") { Task { await store.refreshAll() } }
                }
                if store.dashboard == nil && !store.usingMock {
                    FinzCard {
                        VStack(alignment: .leading, spacing: 8) {
                            Text("No live balances")
                                .font(.headline)
                            Text("Finz will not show sample figures as your money. Reconnect to the server, or choose demo data in Settings.")
                                .font(.footnote)
                                .foregroundStyle(.secondary)
                        }
                    }
                } else if sizeClass == .regular {
                    padDashboard
                } else if store.dashboard != nil || store.usingMock {
                    phoneDashboard
                }
            }
            .padding()
        }
        .background(FinzTheme.background(scheme).ignoresSafeArea())
        .refreshable { await store.refreshAll() }
        .sheet(isPresented: $showCheckin) {
            CheckInSheet().environmentObject(store)
        }
        .sheet(isPresented: $showFloor) {
            FloorSheet().environmentObject(store)
        }
        .sheet(isPresented: $showAfford) {
            AffordabilitySheet().environmentObject(store)
        }
    }

    private var phoneDashboard: some View {
        VStack(alignment: .leading, spacing: 16) {
            heroCard
            HStack(spacing: 12) {
                floorBadge
                runwayCard
            }
            actionRow
            recentCard
        }
    }

    private var padDashboard: some View {
        VStack(alignment: .leading, spacing: 16) {
            LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], spacing: 16) {
                heroCard
                VStack(spacing: 16) {
                    floorBadge
                    runwayCard
                }
            }
            actionRow
            LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], spacing: 16) {
                monthCard
                duesCard
            }
            recentCard
        }
    }

    private var heroCard: some View {
        FinzCard(padding: 20) {
            VStack(alignment: .leading, spacing: 10) {
                Text("Safe to spend")
                    .font(.subheadline.weight(.medium))
                    .foregroundStyle(FinzTheme.secondaryText(scheme))
                MoneyText(
                    minor: store.dashboard?.safeToSpendMinor ?? 0,
                    font: .system(size: 42, weight: .semibold, design: .rounded)
                )
                .foregroundStyle(FinzTheme.primaryText(scheme))
                HStack {
                    labeledMini("Liquid", store.dashboard?.liquidIncludedMinor ?? 0)
                    Spacer()
                    labeledMini("Floor", store.dashboard?.currentFloorMinor ?? 0)
                }
            }
        }
    }

    private var floorBadge: some View {
        Button { showFloor = true } label: {
            FinzCard {
                VStack(alignment: .leading, spacing: 8) {
                    Label("Savings floor", systemImage: "shield.lefthalf.filled")
                        .font(.caption.weight(.semibold))
                        .foregroundStyle(FinzTheme.gold)
                    MoneyText(minor: store.floor?.currentFloorMinor ?? store.dashboard?.currentFloorMinor ?? 0, font: .title3)
                    Text("Tap to view history")
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                }
            }
        }
        .buttonStyle(.plain)
    }

    private var runwayCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: 8) {
                Label("Payday runway", systemImage: "calendar")
                    .font(.caption.weight(.semibold))
                    .foregroundStyle(FinzTheme.gold)
                Text("\(store.dashboard?.paydayRunway?.daysRemaining ?? 0) days")
                    .font(.title3.weight(.semibold))
                MoneyText(minor: store.dashboard?.paydayRunway?.perDayMinor ?? 0, font: .subheadline)
                Text("left per day")
                    .font(.caption2)
                    .foregroundStyle(.secondary)
            }
        }
    }

    private var actionRow: some View {
        HStack(spacing: 12) {
            Button { showAfford = true } label: {
                Label("Can I buy this?", systemImage: "questionmark.circle")
                    .frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)

            Button { showCheckin = true } label: {
                Label("Bank check-in", systemImage: "building.columns")
                    .frame(maxWidth: .infinity)
            }
            .buttonStyle(.bordered)
        }
    }

    private var monthCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: 8) {
                SectionLabel(title: "This month")
                labeledMini("Income", store.dashboard?.monthSpend?.incomeMinor ?? 0)
                labeledMini("Spent", store.dashboard?.monthSpend?.expenseMinor ?? 0)
                labeledMini("Net", store.dashboard?.monthSpend?.netMinor ?? 0)
            }
        }
    }

    private var duesCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: 8) {
                SectionLabel(title: "Upcoming dues")
                ForEach(store.dashboard?.upcomingDues ?? []) { due in
                    HStack {
                        Text(due.name ?? "Due")
                        Spacer()
                        if due.paid == true {
                            Text("Paid").font(.caption).foregroundStyle(FinzTheme.positive)
                        } else {
                            MoneyText(minor: due.amountMinor ?? 0, font: .subheadline)
                        }
                    }
                }
            }
        }
    }

    private var recentCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: 8) {
                HStack {
                    SectionLabel(title: "Recent transactions")
                    Spacer()
                    Button("Add", action: onQuickAdd)
                        .font(.caption.weight(.semibold))
                }
                let items = store.dashboard?.recentTransactions ?? Array(store.transactions.prefix(6))
                if items.isEmpty {
                    Text("No transactions yet.")
                        .foregroundStyle(.secondary)
                } else {
                    ForEach(items) { txn in
                        Button { onEdit(txn) } label: {
                            TransactionRow(transaction: txn)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
    }

    private func labeledMini(_ title: String, _ minor: Int64) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(title).font(.caption).foregroundStyle(.secondary)
            MoneyText(minor: minor, font: .subheadline)
        }
    }
}
