import Charts
import SwiftUI
import UIKit

struct NetWorthView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.dynamicTypeSize) private var typeSize
    @State private var showAccount = false
    @State private var showHolding = false
    @State private var editingAccount: Account?
    @State private var editingHolding: Holding?
    @State private var editingDeposit: Deposit?
    @State private var showDeposit = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: FinzTheme.spaceL) {
                if sizeClass == .regular {
                    EqualHeightRow {
                        summaryCard
                        allocationChart
                    }
                    EqualHeightRow {
                        accountsCard
                        depositsColumn
                    }
                    holdingsCard
                } else {
                    summaryCard
                    allocationChart
                    breakdownCard
                    accountsCard
                    depositsColumn
                    holdingsCard
                }
            }
            .padding(FinzTheme.spaceL)
        }
        .finzScreen()
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Menu {
                    Button("Add account") { editingAccount = nil; showAccount = true }
                    Button("Add holding") { editingHolding = nil; showHolding = true }
                    Button("Add FD / RD") { editingDeposit = nil; showDeposit = true }
                    Button("Refresh quotes & FX") { Task { await store.refreshQuotesAndFX() } }
                } label: {
                    Label("Add", systemImage: "plus")
                }
                .accessibilityLabel("Add or refresh net worth")
            }
        }
        .sheet(isPresented: $showAccount) {
            AccountEditor(existing: editingAccount).environmentObject(store)
        }
        .sheet(isPresented: $showHolding) {
            HoldingEditor(existing: editingHolding).environmentObject(store)
        }
        .sheet(isPresented: $showDeposit) {
            DepositEditor(existing: editingDeposit).environmentObject(store)
        }
    }

    private var summaryCard: some View {
        FinzCard(padding: sizeClass == .regular ? FinzTheme.spaceL : FinzTheme.spaceXL, fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                Text("Net worth")
                    .font(.subheadline.weight(.medium))
                    .foregroundStyle(FinzTheme.secondaryText)
                MoneyText(
                    minor: displayedNetWorth,
                    currency: store.displayUSD ? "USD" : "INR",
                    font: .largeTitle,
                    weight: .bold
                )
                .frame(maxWidth: .infinity, alignment: .leading)
                UnhyphenatedText(
                    text: "Investments and deposits stay out of Safe-to-Spend.",
                    textStyle: .caption1,
                    weight: .regular,
                    color: UIColor(FinzTheme.secondaryText),
                    lineLimit: 3
                )
                Picker("Display", selection: $store.displayUSD) {
                    Text("INR").tag(false)
                    Text("USD").tag(true)
                }
                .pickerStyle(.segmented)
                if let pnl = store.portfolio?.pnlInrMinor {
                    let shown = store.displayUSD ? (store.portfolio?.pnlUsdMinor ?? 0) : pnl
                    HStack {
                        Text("Holdings gain / loss")
                            .font(.subheadline)
                            .foregroundStyle(FinzTheme.secondaryText)
                        Spacer()
                        MoneyText(
                            minor: shown,
                            currency: store.displayUSD ? "USD" : "INR",
                            signed: true,
                            font: .subheadline,
                            color: shown >= 0 ? FinzTheme.positive : FinzTheme.negative
                        )
                    }
                }
                if sizeClass == .regular {
                    breakdownRows
                }
            }
        }
    }

    private var breakdownCard: some View {
        FinzCard {
            breakdownRows
        }
    }

    private var breakdownRows: some View {
        VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
            SectionLabel(title: "Breakdown")
            detailRow("Assets", assetMinor)
            detailRow("Liabilities", store.netWorth?.liabilitiesMinor ?? 0)
            detailRow("Liquid", liquidMinor)
            detailRow("Locked", lockedMinor)
            if let fx = store.netWorth?.fxUsdinrMicros ?? store.fx?.rateMicros {
                HStack {
                    Text("USDINR")
                        .font(.subheadline)
                        .foregroundStyle(FinzTheme.secondaryText)
                    Spacer()
                    Text(MoneyFormat.fxRate(micros: fx))
                        .font(.subheadline.weight(.semibold))
                        .monospacedDigit()
                        .foregroundStyle(FinzTheme.primaryText)
                }
                .frame(minHeight: FinzTheme.minTarget)
            }
        }
    }

    private func detailRow(_ title: String, _ minor: Int64) -> some View {
        HStack {
            Text(title)
                .font(.subheadline)
                .foregroundStyle(FinzTheme.secondaryText)
            Spacer()
            MoneyText(
                minor: store.displayUSD ? usdFromINR(minor) : minor,
                currency: store.displayUSD ? "USD" : "INR",
                font: .subheadline
            )
        }
        .frame(minHeight: FinzTheme.minTarget)
    }

    private var assetMinor: Int64 {
        liquidMinor + lockedMinor
    }

    private var liquidMinor: Int64 {
        (store.netWorth?.banksMinor ?? 0) + (store.netWorth?.cashMinor ?? 0)
    }

    private var lockedMinor: Int64 {
        (store.netWorth?.depositsMinor ?? 0)
            + (store.netWorth?.indianStocksMinor ?? 0)
            + (store.netWorth?.usStocksInrMinor ?? 0)
    }

    private var displayedNetWorth: Int64 {
        let inr = store.netWorth?.netWorthMinor ?? 0
        return store.displayUSD ? usdFromINR(inr) : inr
    }

    @ViewBuilder
    private var allocationChart: some View {
        let slices = allocation
        FinzCard(fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                SectionLabel(title: "Allocation")
                if slices.isEmpty {
                    EmptyState(title: "No allocation yet", detail: "Accounts, deposits, and holdings make up this split.", systemImage: "chart.pie")
                } else if sizeClass == .regular || typeSize.isAccessibilitySize {
                    Chart(slices) { slice in
                        SectorMark(
                            angle: .value("Value", Double(slice.amount) / 100.0),
                            innerRadius: .ratio(0.58),
                            angularInset: 1.5
                        )
                        .foregroundStyle(by: .value("Bucket", slice.name))
                    }
                    .chartForegroundStyleScale(
                        domain: slices.map(\.name),
                        range: allocationColors(slices.count)
                    )
                    .chartLegend(.hidden)
                    .frame(minHeight: sizeClass == .regular ? 200 : 180)
                    .accessibilityLabel("Net worth allocation")
                    allocationRows(slices)
                } else {
                    HStack(alignment: .center, spacing: FinzTheme.spaceL) {
                        Chart(slices) { slice in
                            SectorMark(
                                angle: .value("Value", Double(slice.amount) / 100.0),
                                innerRadius: .ratio(0.58),
                                angularInset: 1.5
                            )
                            .foregroundStyle(by: .value("Bucket", slice.name))
                        }
                        .chartForegroundStyleScale(
                            domain: slices.map(\.name),
                            range: allocationColors(slices.count)
                        )
                        .chartLegend(.hidden)
                        .frame(width: 112, height: 112)
                        .accessibilityLabel("Net worth allocation")
                        VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
                            ForEach(Array(slices.enumerated()), id: \.element.id) { index, slice in
                                HStack(spacing: FinzTheme.spaceS) {
                                    Circle()
                                        .fill(allocationColors(slices.count)[index])
                                        .frame(width: 8, height: 8)
                                    Text(slice.name)
                                        .font(.caption)
                                        .foregroundStyle(FinzTheme.primaryText)
                                        .lineLimit(1)
                                    Spacer(minLength: 4)
                                    MoneyText(minor: slice.amount, font: .caption)
                                }
                            }
                        }
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .top)
    }

    @ViewBuilder
    private func allocationRows(_ slices: [AllocationSlice]) -> some View {
        ForEach(slices) { slice in
            HStack {
                Text(slice.name)
                    .font(.subheadline)
                    .foregroundStyle(FinzTheme.primaryText)
                Spacer()
                MoneyText(minor: slice.amount, font: .subheadline)
            }
        }
    }

    private var allocation: [AllocationSlice] {
        [
            AllocationSlice(name: "Banks", amount: store.netWorth?.banksMinor ?? 0),
            AllocationSlice(name: "Cash", amount: store.netWorth?.cashMinor ?? 0),
            AllocationSlice(name: "Deposits", amount: store.netWorth?.depositsMinor ?? 0),
            AllocationSlice(name: "Indian stocks", amount: store.netWorth?.indianStocksMinor ?? 0),
            AllocationSlice(name: "US stocks", amount: store.netWorth?.usStocksInrMinor ?? 0)
        ].filter { $0.amount > 0 }
    }

    private var accountsCard: some View {
        FinzCard(fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                SectionLabel(title: "Accounts")
                if store.accounts.isEmpty {
                    EmptyState(title: "No accounts", detail: "Add a bank, cash, card, or brokerage account.", systemImage: "building.columns")
                } else {
                    ForEach(store.accounts) { account in
                        Button {
                            editingAccount = account
                            showAccount = true
                        } label: {
                            HStack(alignment: .center) {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(account.displayName)
                                        .font(.body.weight(.medium))
                                        .foregroundStyle(FinzTheme.primaryText)
                                        .lineLimit(2)
                                    Text("\(account.accountType.label) · \(account.institution ?? "")")
                                        .font(.caption)
                                        .foregroundStyle(FinzTheme.secondaryText)
                                        .lineLimit(1)
                                    if account.includeInSafeToSpend == true {
                                        Text("In Safe-to-Spend")
                                            .font(.caption)
                                            .foregroundStyle(FinzTheme.accent)
                                    }
                                }
                                Spacer(minLength: FinzTheme.spaceS)
                                MoneyText(
                                    minor: account.balanceMinor ?? 0,
                                    currency: account.currency ?? "INR",
                                    font: .subheadline
                                )
                            }
                            .frame(minHeight: FinzTheme.minTarget)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .top)
    }

    private var depositsColumn: some View {
        FinzCard(fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                SectionLabel(title: "FD / RD")
                if store.deposits.isEmpty {
                    EmptyState(title: "No deposits", detail: "Locked FDs and RDs appear here with accrued value.", systemImage: "lock")
                } else {
                    ForEach(store.deposits) { deposit in
                        Button {
                            editingDeposit = deposit
                            showDeposit = true
                        } label: {
                            VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
                                HStack {
                                    VStack(alignment: .leading, spacing: 2) {
                                        Text(deposit.institution ?? "Deposit")
                                            .font(.body.weight(.medium))
                                            .foregroundStyle(FinzTheme.primaryText)
                                        Text("\(deposit.depositType.label) · \(deposit.isClosed ? "Closed" : "Matures \(IST.displayDate(deposit.maturityDate))")")
                                            .font(.caption)
                                            .foregroundStyle(FinzTheme.secondaryText)
                                    }
                                    Spacer()
                                    MoneyText(minor: deposit.accruedValueMinor ?? 0, font: .subheadline)
                                }
                                ProgressTrack(value: depositProgress(deposit))
                            }
                            .frame(minHeight: FinzTheme.minTarget)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .top)
    }

    private var holdingsCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                SectionLabel(title: "Holdings")
                Text("Zerodha, INDmoney, and Vested stay out of Safe-to-Spend.")
                    .font(.caption)
                    .foregroundStyle(FinzTheme.secondaryText)
                if store.holdings.isEmpty {
                    EmptyState(title: "No holdings", detail: "Add a holding or sync a broker from Settings.", systemImage: "chart.line.uptrend.xyaxis")
                } else {
                    ForEach(groupedHoldings, id: \.broker) { group in
                        Text(group.label)
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(FinzTheme.secondaryText)
                        ForEach(group.items) { holding in
                            Button {
                                editingHolding = holding
                                showHolding = true
                            } label: {
                                HStack {
                                    VStack(alignment: .leading, spacing: 2) {
                                        Text(holding.symbol ?? "Holding")
                                            .font(.body.weight(.medium))
                                            .foregroundStyle(FinzTheme.primaryText)
                                        Text("\(holding.brokerKind.label) · \(holding.market ?? "") · qty \(quantityText(holding.quantity))")
                                            .font(.caption)
                                            .foregroundStyle(FinzTheme.secondaryText)
                                    }
                                    Spacer()
                                    VStack(alignment: .trailing, spacing: 2) {
                                        holdingValueText(holding)
                                        pnlText(holding)
                                    }
                                }
                                .frame(minHeight: FinzTheme.minTarget)
                            }
                            .buttonStyle(.plain)
                        }
                    }
                }
            }
        }
    }

    private var groupedHoldings: [(broker: String, label: String, items: [Holding])] {
        let order = ["zerodha", "indmoney", "vested", "manual"]
        return order.compactMap { key in
            let items = store.holdings.filter { ($0.broker ?? "manual") == key }
            guard !items.isEmpty else { return nil }
            return (key, Broker(rawValue: key)?.label ?? key, items)
        }
    }

    @ViewBuilder
    private func holdingValueText(_ holding: Holding) -> some View {
        if store.displayUSD {
            let usd = (holding.currency ?? "INR").uppercased() == "USD"
                ? (holding.marketValueMinor ?? 0)
                : usdFromINR(holding.marketValueInrMinor ?? 0)
            MoneyText(minor: usd, currency: "USD", font: .subheadline)
        } else {
            MoneyText(minor: holding.marketValueInrMinor ?? holding.marketValueMinor ?? 0, font: .subheadline)
        }
    }

    @ViewBuilder
    private func pnlText(_ holding: Holding) -> some View {
        let pnl = store.displayUSD
            ? ((holding.currency ?? "").uppercased() == "USD" ? (holding.pnlMinor ?? 0) : usdFromINR(holding.pnlInrMinor ?? 0))
            : (holding.pnlInrMinor ?? holding.pnlMinor ?? 0)
        MoneyText(
            minor: pnl,
            currency: store.displayUSD ? "USD" : "INR",
            signed: true,
            font: .caption,
            color: pnl >= 0 ? FinzTheme.positive : FinzTheme.negative
        )
    }

    private func usdFromINR(_ inr: Int64) -> Int64 {
        let rate = store.fx?.rateMicros ?? store.netWorth?.fxUsdinrMicros ?? 83_500_000
        guard rate != 0 else { return 0 }
        return (inr * 1_000_000) / rate
    }

    private func depositProgress(_ deposit: Deposit) -> Double {
        let maturity = Double(deposit.maturityValueMinor ?? 0)
        guard maturity > 0 else { return 0 }
        return min(1, Double(deposit.accruedValueMinor ?? 0) / maturity)
    }

    private func allocationColors(_ count: Int) -> [Color] {
        let palette: [Color] = [
            FinzTheme.accent,
            Color(uiColor: UIColor { trait in
                trait.userInterfaceStyle == .dark
                    ? UIColor(red: 0.55, green: 0.62, blue: 0.70, alpha: 1)
                    : UIColor(red: 0.42, green: 0.48, blue: 0.55, alpha: 1)
            }),
            Color(uiColor: UIColor { trait in
                trait.userInterfaceStyle == .dark
                    ? UIColor(red: 0.45, green: 0.72, blue: 0.86, alpha: 1)
                    : UIColor(red: 0.18, green: 0.46, blue: 0.62, alpha: 1)
            }),
            Color(uiColor: UIColor { trait in
                trait.userInterfaceStyle == .dark
                    ? UIColor(red: 0.78, green: 0.70, blue: 0.52, alpha: 1)
                    : UIColor(red: 0.48, green: 0.40, blue: 0.24, alpha: 1)
            }),
            Color(uiColor: UIColor { trait in
                trait.userInterfaceStyle == .dark
                    ? UIColor(red: 0.62, green: 0.58, blue: 0.82, alpha: 1)
                    : UIColor(red: 0.36, green: 0.32, blue: 0.58, alpha: 1)
            })
        ]
        return Array(palette.prefix(max(count, 1)))
    }

    private func quantityText(_ quantity: Double?) -> String {
        let value = quantity ?? 0
        if value == value.rounded() { return String(Int(value)) }
        return String(format: "%.2f", value)
    }
}

private struct AllocationSlice: Identifiable {
    var id: String { name }
    let name: String
    let amount: Int64
}

struct AccountEditor: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    var existing: Account?
    @State private var name = ""
    @State private var type: AccountType = .bank
    @State private var institution = ""
    @State private var currency = "INR"
    @State private var balance = ""
    @State private var include = true
    @State private var notes = ""

    var body: some View {
        NavigationStack {
            Form {
                TextField("Name", text: $name)
                Picker("Type", selection: $type) {
                    ForEach(AccountType.allCases) { Text($0.label).tag($0) }
                }
                TextField("Institution", text: $institution)
                Picker("Currency", selection: $currency) {
                    Text("INR").tag("INR")
                    Text("USD").tag("USD")
                }
                TextField("Balance", text: $balance).keyboardType(.decimalPad)
                Toggle("Include in Safe-to-Spend", isOn: $include)
                TextField("Notes", text: $notes)
                if existing != nil {
                    Button("Delete account", role: .destructive) {
                        Task {
                            if let id = existing?.id { await store.deleteAccount(id) }
                            dismiss()
                        }
                    }
                }
            }
            .navigationTitle(existing == nil ? "New account" : "Edit account")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Close") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) { Button("Save") { Task { await save() } } }
            }
            .onAppear {
                guard let existing else { return }
                name = existing.name ?? ""
                type = existing.accountType
                institution = existing.institution ?? ""
                currency = existing.currency ?? "INR"
                balance = majorAmount(existing.balanceMinor ?? 0)
                include = existing.includeInSafeToSpend ?? false
                notes = existing.notes ?? ""
            }
        }
    }

    private func save() async {
        let write = AccountWrite(
            name: name,
            type: type.rawValue,
            institution: institution,
            currency: currency,
            balanceMinor: MoneyFormat.parseMajorToMinor(balance) ?? 0,
            includeInSafeToSpend: include,
            statementDay: existing?.statementDay,
            dueDay: existing?.dueDay,
            notes: notes
        )
        await store.saveAccount(write, existingId: existing?.id)
        dismiss()
    }
}

struct HoldingEditor: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    var existing: Holding?
    @State private var broker: Broker = .zerodha
    @State private var symbol = ""
    @State private var market: Market = .india
    @State private var quantity = ""
    @State private var avg = ""
    @State private var latest = ""
    @State private var currency = "INR"

    var body: some View {
        NavigationStack {
            Form {
                Picker("Broker", selection: $broker) {
                    ForEach(Broker.allCases) { Text($0.label).tag($0) }
                }
                TextField("Symbol", text: $symbol)
                Picker("Market", selection: $market) {
                    ForEach(Market.allCases) { Text($0.rawValue).tag($0) }
                }
                .onChange(of: market) { _, newValue in
                    currency = newValue == .us ? "USD" : "INR"
                }
                TextField("Quantity", text: $quantity).keyboardType(.decimalPad)
                TextField("Avg buy price", text: $avg).keyboardType(.decimalPad)
                TextField("Latest price", text: $latest).keyboardType(.decimalPad)
                if existing != nil {
                    Button("Delete holding", role: .destructive) {
                        Task {
                            if let id = existing?.id { await store.deleteHolding(id) }
                            dismiss()
                        }
                    }
                }
            }
            .navigationTitle(existing == nil ? "New holding" : "Edit holding")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Close") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) { Button("Save") { Task { await save() } } }
            }
            .onAppear {
                guard let existing else { return }
                broker = existing.brokerKind
                symbol = existing.symbol ?? ""
                market = Market(rawValue: existing.market ?? "IN") ?? .india
                quantity = String(existing.quantity ?? 0)
                avg = majorAmount(existing.avgBuyPriceMinor ?? 0)
                latest = majorAmount(existing.latestPriceMinor ?? 0)
                currency = existing.currency ?? "INR"
            }
        }
    }

    private func save() async {
        let write = HoldingWrite(
            broker: broker.rawValue,
            symbol: symbol,
            market: market.rawValue,
            quantity: Double(quantity) ?? 0,
            avgBuyPriceMinor: MoneyFormat.parseMajorToMinor(avg) ?? 0,
            currency: currency,
            latestPriceMinor: MoneyFormat.parseMajorToMinor(latest)
        )
        await store.saveHolding(write, existingId: existing?.id)
        dismiss()
    }
}

private func majorAmount(_ minor: Int64) -> String {
    if minor % 100 == 0 { return String(minor / 100) }
    return String(format: "%.2f", Double(minor) / 100.0)
}
