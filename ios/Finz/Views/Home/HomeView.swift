import Charts
import SwiftUI
import UIKit

struct HomeView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @Environment(\.dynamicTypeSize) private var typeSize

    var onEdit: (Transaction) -> Void

    @State private var showCheckin = false
    @State private var showFloor = false
    @State private var showAfford = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: sizeClass == .regular ? FinzTheme.spaceL : FinzTheme.spaceM) {
                statusBanners
                if store.dashboard == nil && !store.usingMock {
                    FinzCard {
                        EmptyState(
                            title: store.isLoading ? "Loading balances" : "No live balances",
                            detail: store.isLoading
                                ? "Fetching Safe-to-Spend from your server."
                                : "Finz will not show sample figures as your money. Reconnect to the server, or choose demo data in Settings.",
                            systemImage: store.isLoading ? "arrow.triangle.2.circlepath" : "externaldrive.badge.xmark"
                        )
                        if store.isLoading {
                            ProgressView()
                                .frame(maxWidth: .infinity)
                        } else {
                            Button("Retry") { Task { await store.refreshAll() } }
                                .finzProminentButton()
                                .frame(minHeight: FinzTheme.minTarget)
                        }
                    }
                } else if sizeClass == .regular {
                    padDashboard
                } else {
                    phoneDashboard
                }
            }
            .padding(.horizontal, FinzTheme.spaceL)
            .padding(.top, FinzTheme.spaceM)
        }
        .finzScreen()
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
        .animation(reduceMotion ? nil : .easeInOut(duration: 0.2), value: store.dashboard?.safeToSpendMinor)
    }

    @ViewBuilder
    private var statusBanners: some View {
        if store.usingMock {
            StatusBanner(text: "Demo data is on. These figures are samples, not your money.", tone: .info)
        } else if store.showingCachedData {
            StatusBanner(text: store.statusMessage ?? "Showing last synced data.", tone: .warning)
        } else if let message = store.statusMessage {
            StatusBanner(text: message, tone: .warning)
        }
        if let error = store.lastError, store.dashboard == nil, !store.usingMock {
            StatusBanner(text: error, tone: .warning)
        }
    }

    private var phoneDashboard: some View {
        VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
            heroCard
            monthCard
            actionRow
            categoryChart
            trendChart
            duesCard
            recentCard
        }
    }

    private var padDashboard: some View {
        VStack(alignment: .leading, spacing: FinzTheme.spaceL) {
            EqualHeightRow {
                heroCard
                monthCard
            }
            actionRow
            EqualHeightRow {
                categoryChart
                trendChart
            }
            EqualHeightRow {
                duesCard
                recentCard
            }
        }
    }

    private var heroCard: some View {
        FinzCard(padding: sizeClass == .regular ? FinzTheme.spaceXL : FinzTheme.spaceL, fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                Text("Safe to spend")
                    .font(.subheadline.weight(.medium))
                    .foregroundStyle(FinzTheme.secondaryText)
                MoneyText(
                    minor: store.dashboard?.safeToSpendMinor ?? 0,
                    font: .largeTitle,
                    weight: .bold
                )
                .frame(maxWidth: .infinity, alignment: .leading)
                VStack(alignment: .leading, spacing: 2) {
                    Text("\(MoneyFormat.inr(minor: store.dashboard?.paydayRunway?.perDayMinor ?? 0)) a day")
                        .font(.title3.weight(.semibold))
                        .foregroundStyle(FinzTheme.accent)
                        .monospacedDigit()
                        .minimumScaleFactor(0.7)
                        .lineLimit(2)
                    Text("Until payday · \(store.dashboard?.paydayRunway?.daysRemaining ?? 0) days left")
                        .font(.subheadline)
                        .foregroundStyle(FinzTheme.secondaryText)
                        .fixedSize(horizontal: false, vertical: true)
                }
                metricsRow
            }
        }
        .accessibilityElement(children: .contain)
    }

    @ViewBuilder
    private var metricsRow: some View {
        if typeSize.isAccessibilitySize {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                MetricTile(title: "Liquid", minor: store.dashboard?.liquidIncludedMinor ?? 0)
                floorButton
            }
        } else {
            HStack(spacing: FinzTheme.spaceXL) {
                MetricTile(title: "Liquid", minor: store.dashboard?.liquidIncludedMinor ?? 0)
                floorButton
            }
        }
    }

    private var floorButton: some View {
        Button { showFloor = true } label: {
            MetricTile(title: "Savings floor", minor: store.dashboard?.currentFloorMinor ?? 0)
        }
        .buttonStyle(.plain)
        .accessibilityHint("Opens savings floor history")
    }

    private var monthCard: some View {
        FinzCard(fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                SectionLabel(title: "This month")
                ViewThatFits(in: .horizontal) {
                    HStack(spacing: FinzTheme.spaceL) {
                        MetricTile(title: "Earned", minor: store.dashboard?.monthSpend?.incomeMinor ?? 0)
                        MetricTile(title: "Spent", minor: store.dashboard?.monthSpend?.expenseMinor ?? 0)
                        MetricTile(title: "Net", minor: store.dashboard?.monthSpend?.netMinor ?? 0)
                    }
                    VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                        MetricTile(title: "Earned", minor: store.dashboard?.monthSpend?.incomeMinor ?? 0)
                        MetricTile(title: "Spent", minor: store.dashboard?.monthSpend?.expenseMinor ?? 0)
                        MetricTile(title: "Net", minor: store.dashboard?.monthSpend?.netMinor ?? 0)
                    }
                }
                if interestThisMonth > 0 {
                    HStack {
                        Text("Deposit interest")
                            .font(.subheadline)
                            .foregroundStyle(FinzTheme.secondaryText)
                        Spacer()
                        MoneyText(minor: interestThisMonth, signed: true, font: .subheadline, color: FinzTheme.positive)
                    }
                }
                UnhyphenatedText(
                    text: sizeClass == .regular
                        ? "Transfers and corrections are excluded."
                        : "Transfers, returned principal, and check-in corrections stay out of these totals.",
                    textStyle: .caption1,
                    weight: .regular,
                    color: UIColor(FinzTheme.secondaryText),
                    lineLimit: 3
                )
            }
        }
    }

    private var interestThisMonth: Int64 {
        let month = IST.monthString()
        return store.transactions
            .filter { $0.txnType == .income && ($0.category ?? "") == "Deposit interest" && ($0.occurredOn ?? "").hasPrefix(month) }
            .reduce(Int64(0)) { $0 + abs($1.amountMinor ?? 0) }
    }

    @ViewBuilder
    private var categoryChart: some View {
        let slices = categorySpend
        FinzCard(fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                SectionLabel(title: "Spending by category")
                if slices.isEmpty {
                    EmptyState(title: "No spending yet", detail: "Logged expenses this month will appear here.", systemImage: "chart.bar")
                } else {
                    let peak = max(slices.map(\.amount).max() ?? 1, 1)
                    VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                        ForEach(slices) { slice in
                            VStack(alignment: .leading, spacing: 4) {
                                HStack(alignment: .firstTextBaseline) {
                                    Text(slice.name)
                                        .font(.subheadline)
                                        .foregroundStyle(FinzTheme.primaryText)
                                        .lineLimit(2)
                                        .fixedSize(horizontal: false, vertical: true)
                                    Spacer(minLength: FinzTheme.spaceS)
                                    MoneyText(minor: slice.amount, font: .subheadline)
                                }
                                GeometryReader { geo in
                                    Capsule()
                                        .fill(FinzTheme.accent)
                                        .frame(width: max(8, geo.size.width * CGFloat(slice.amount) / CGFloat(peak)))
                                }
                                .frame(height: 8)
                            }
                            .accessibilityElement(children: .combine)
                            .accessibilityLabel("\(slice.name), \(MoneyFormat.inr(minor: slice.amount))")
                        }
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .top)
    }

    @ViewBuilder
    private var trendChart: some View {
        let points = dailySpend
        FinzCard(fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                SectionLabel(title: "Daily spending")
                Text("Rent and EMI are left out so day-to-day spend stays visible.")
                    .font(.caption)
                    .foregroundStyle(FinzTheme.secondaryText)
                    .fixedSize(horizontal: false, vertical: true)
                if points.isEmpty {
                    EmptyState(title: "No daily trend yet", detail: "Each logged expense this month adds a point.", systemImage: "chart.xyaxis.line")
                } else {
                    Chart(points) { point in
                        BarMark(
                            x: .value("Day", point.day),
                            y: .value("Spent", Double(point.amount) / 100.0)
                        )
                        .foregroundStyle(FinzTheme.accent)
                    }
                    .chartYScale(domain: 0...dailySpendCeiling)
                    .chartYAxis {
                        AxisMarks(position: .leading, values: .automatic(desiredCount: 3)) { value in
                            AxisGridLine()
                            AxisValueLabel {
                                if let amount = value.as(Double.self) {
                                    Text(MoneyFormat.inr(minor: Int64((amount * 100).rounded())))
                                        .font(.caption2)
                                        .monospacedDigit()
                                }
                            }
                        }
                    }
                    .chartPlotStyle { plot in
                        plot.padding(.top, FinzTheme.spaceS)
                    }
                    .frame(minHeight: 180)
                    .accessibilityLabel("Daily spending this month")
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .top)
    }

    private var categorySpend: [CategorySlice] {
        let month = IST.monthString()
        let grouped = Dictionary(grouping: store.transactions.filter {
            $0.txnType == .expense && ($0.occurredOn ?? "").hasPrefix(month)
        }) { $0.category ?? "Other" }
        return grouped.map { CategorySlice(name: $0.key, amount: $0.value.reduce(Int64(0)) { $0 + abs($1.amountMinor ?? 0) }) }
            .sorted { $0.amount > $1.amount }
            .prefix(6)
            .map { $0 }
    }

    private var dailySpend: [DaySpend] {
        let month = IST.monthString()
        let grouped = Dictionary(grouping: store.transactions.filter {
            $0.txnType == .expense
                && ($0.occurredOn ?? "").hasPrefix(month)
                && !["Rent", "EMI"].contains($0.category ?? "")
        }) { txn -> Int in
            Int((txn.occurredOn ?? "").suffix(2)) ?? 0
        }
        return grouped.keys.sorted().compactMap { day in
            guard day > 0 else { return nil }
            let amount = (grouped[day] ?? []).reduce(Int64(0)) { $0 + abs($1.amountMinor ?? 0) }
            return DaySpend(day: day, amount: amount)
        }
    }

    private var dailySpendCeiling: Double {
        let peak = dailySpend.map { Double($0.amount) / 100.0 }.max() ?? 0
        return max(peak * 1.15, 1)
    }

    private var actionRow: some View {
        Group {
            if typeSize.isAccessibilitySize {
                VStack(spacing: FinzTheme.spaceM) {
                    affordButton
                    checkinButton
                }
            } else {
                HStack(spacing: FinzTheme.spaceM) {
                    affordButton
                    checkinButton
                }
            }
        }
    }

    private var affordButton: some View {
        Button { showAfford = true } label: {
            Label("Can I buy this?", systemImage: "questionmark.circle")
                .lineLimit(2)
                .multilineTextAlignment(.center)
                .frame(maxWidth: .infinity, minHeight: FinzTheme.minTarget)
        }
        .finzProminentButton()
    }

    private var checkinButton: some View {
        Button { showCheckin = true } label: {
            Label("Check in", systemImage: "building.columns")
                .lineLimit(2)
                .multilineTextAlignment(.center)
                .frame(maxWidth: .infinity, minHeight: FinzTheme.minTarget)
        }
        .buttonStyle(.bordered)
        .accessibilityLabel("Bank check-in")
    }

    @ViewBuilder
    private var duesCard: some View {
        let dues = unpaidDues
        FinzCard(fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                SectionLabel(title: "Upcoming dues")
                if dues.isEmpty {
                    EmptyState(title: "Nothing due", detail: "Unpaid bills and EMIs still ahead this month show up here.", systemImage: "calendar")
                } else {
                    ForEach(dues) { due in
                        HStack(alignment: .firstTextBaseline) {
                            VStack(alignment: .leading, spacing: 2) {
                                UnhyphenatedText(
                                    text: due.name ?? "Due",
                                    textStyle: .body,
                                    weight: .medium,
                                    color: UIColor(FinzTheme.primaryText),
                                    lineLimit: 3
                                )
                                Text("Due day \(due.dueDay ?? 1)")
                                    .font(.caption)
                                    .foregroundStyle(FinzTheme.secondaryText)
                            }
                            Spacer(minLength: FinzTheme.spaceS)
                            MoneyText(minor: due.amountMinor ?? 0, font: .subheadline)
                        }
                        .frame(minHeight: FinzTheme.minTarget)
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .top)
    }

    private var unpaidDues: [UpcomingDue] {
        (store.dashboard?.upcomingDues ?? []).filter { !($0.paid ?? $0.paidThisMonth ?? false) }
    }

    private var recentCard: some View {
        FinzCard(fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
                SectionLabel(title: "Recent")
                let items = store.dashboard?.recentTransactions ?? Array(store.transactions.prefix(6))
                if items.isEmpty {
                    EmptyState(title: "No transactions yet", detail: "Add a spend from the toolbar.", systemImage: "list.bullet")
                } else {
                    ForEach(items) { txn in
                        Button { onEdit(txn) } label: {
                            TransactionRow(transaction: txn, showsDate: true)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .top)
    }
}

private struct CategorySlice: Identifiable {
    var id: String { name }
    let name: String
    let amount: Int64
}

private struct DaySpend: Identifiable {
    var id: Int { day }
    let day: Int
    let amount: Int64
}
