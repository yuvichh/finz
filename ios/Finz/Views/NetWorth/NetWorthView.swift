import SwiftUI

struct NetWorthView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.colorScheme) private var scheme
    @State private var showAccount = false
    @State private var showHolding = false
    @State private var editingAccount: Account?
    @State private var editingHolding: Holding?
    @State private var editingDeposit: Deposit?
    @State private var showDeposit = false
    @State private var selectedHolding: Holding.ID?
    @State private var selectedDeposit: Deposit.ID?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                summaryCard
                if sizeClass == .regular {
                    HStack(alignment: .top, spacing: 16) {
                        accountsCard
                        depositsColumn
                    }
                    holdingsCard
                } else {
                    accountsCard
                    depositsColumn
                    holdingsCard
                }
            }
            .padding()
        }
        .background(FinzTheme.background(scheme).ignoresSafeArea())
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Menu {
                    Button("Add account") { editingAccount = nil; showAccount = true }
                    Button("Add holding") { editingHolding = nil; showHolding = true }
                    Button("Add FD / RD") { editingDeposit = nil; showDeposit = true }
                    Button("Refresh Quotes & FX") { Task { await store.refreshQuotesAndFX() } }
                } label: {
                    Image(systemName: "plus")
                }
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
        FinzCard(padding: 20) {
            VStack(alignment: .leading, spacing: 10) {
                Text("Net worth")
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
                MoneyText(minor: store.netWorth?.netWorthMinor ?? 0, font: .system(size: 36, weight: .semibold, design: .rounded))
                Text("Investments stay separate from Safe-to-Spend.")
                    .font(.caption)
                    .foregroundStyle(.secondary)
                Picker("Display", selection: $store.displayUSD) {
                    Text("INR").tag(false)
                    Text("USD").tag(true)
                }
                .pickerStyle(.segmented)
                if let pnl = store.portfolio?.pnlInrMinor {
                    Text("Live P&L \(store.displayUSD ? MoneyFormat.usd(minor: store.portfolio?.pnlUsdMinor ?? 0, signed: true) : MoneyFormat.inr(minor: pnl, signed: true))")
                        .font(.subheadline.weight(.semibold))
                        .foregroundStyle((pnl >= 0) ? FinzTheme.positive : FinzTheme.negative)
                }
                LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], spacing: 10) {
                    metric("Banks", store.netWorth?.banksMinor)
                    metric("Cash", store.netWorth?.cashMinor)
                    metric("Deposits", store.netWorth?.depositsMinor)
                    metric("Indian stocks", store.netWorth?.indianStocksMinor)
                    metric("US stocks (INR)", store.netWorth?.usStocksInrMinor)
                    metric("Liabilities", store.netWorth?.liabilitiesMinor)
                }
                if let fx = store.netWorth?.fxUsdinrMicros ?? store.fx?.rateMicros {
                    Text("USDINR \(MoneyFormat.fxRate(micros: fx))")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }
            }
        }
    }

    private var accountsCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: 10) {
                HStack {
                    SectionLabel(title: "Accounts")
                    Spacer()
                    Button("Add") { editingAccount = nil; showAccount = true }
                        .font(.caption.weight(.semibold))
                }
                ForEach(store.accounts) { account in
                    HStack {
                        VStack(alignment: .leading, spacing: 2) {
                            Text(account.displayName).font(.body.weight(.medium))
                            Text("\(account.accountType.label) · \(account.institution ?? "")")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                            if account.includeInSafeToSpend == true {
                                Text("In Safe-to-Spend")
                                    .font(.caption2)
                                    .foregroundStyle(FinzTheme.gold)
                            }
                        }
                        Spacer()
                        MoneyText(
                            minor: account.balanceMinor ?? 0,
                            currency: account.currency ?? "INR",
                            font: .subheadline
                        )
                    }
                    .contentShape(Rectangle())
                    .onTapGesture {
                        editingAccount = account
                        showAccount = true
                    }
                }
            }
        }
    }

    private var depositsColumn: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: 10) {
                SectionLabel(title: "FD / RD")
                HStack {
                    Spacer()
                    Button("Add") { editingDeposit = nil; showDeposit = true }
                        .font(.caption.weight(.semibold))
                }
                if sizeClass == .regular {
                    Table(store.deposits, selection: $selectedDeposit) {
                        TableColumn("Institution") { Text($0.institution ?? "—") }
                        TableColumn("Type") { Text($0.depositType.label) }
                        TableColumn("Accrued") { MoneyText(minor: $0.accruedValueMinor ?? 0, font: .caption) }
                        TableColumn("Maturity") { MoneyText(minor: $0.maturityValueMinor ?? 0, font: .caption) }
                    }
                    .frame(minHeight: 160)
                    .onChange(of: selectedDeposit) { _, id in
                        if let id, let deposit = store.deposits.first(where: { $0.id == id }) {
                            editingDeposit = deposit
                            showDeposit = true
                            selectedDeposit = nil
                        }
                    }
                } else {
                    ForEach(store.deposits) { deposit in
                        HStack {
                            VStack(alignment: .leading) {
                                Text(deposit.institution ?? "Deposit")
                                Text(deposit.depositType.label).font(.caption).foregroundStyle(.secondary)
                            }
                            Spacer()
                            MoneyText(minor: deposit.accruedValueMinor ?? 0, font: .subheadline)
                        }
                        .onTapGesture {
                            editingDeposit = deposit
                            showDeposit = true
                        }
                    }
                }
            }
        }
    }

    private var holdingsCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: 10) {
                HStack {
                    SectionLabel(title: "Holdings")
                    Spacer()
                    Button("Add") { editingHolding = nil; showHolding = true }
                        .font(.caption.weight(.semibold))
                }
                Text("Zerodha, INDmoney, and Vested stay out of Safe-to-Spend.")
                    .font(.caption)
                    .foregroundStyle(.secondary)
                Button("Refresh Quotes & FX") {
                    Task { await store.refreshQuotesAndFX() }
                }
                .font(.caption.weight(.semibold))
                if sizeClass == .regular {
                    Table(store.holdings, selection: $selectedHolding) {
                        TableColumn("Broker") { Text($0.brokerKind.label) }
                        TableColumn("Symbol") { Text($0.symbol ?? "—") }
                        TableColumn("Market") { Text($0.market ?? "—") }
                        TableColumn("Qty") { Text(String(format: "%.2f", $0.quantity ?? 0)) }
                        TableColumn("Value") {
                            holdingValueText($0)
                        }
                        TableColumn("P&L") {
                            pnlText($0)
                        }
                    }
                    .frame(minHeight: 220)
                    .onChange(of: selectedHolding) { _, id in
                        if let id, let holding = store.holdings.first(where: { $0.id == id }) {
                            editingHolding = holding
                            showHolding = true
                        }
                    }
                } else {
                    ForEach(groupedHoldings, id: \.broker) { group in
                        Text(group.label)
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(.secondary)
                        ForEach(group.items) { holding in
                            HStack {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(holding.symbol ?? "Holding").font(.body.weight(.medium))
                                    Text("\(holding.brokerKind.label) · \(holding.market ?? "")")
                                        .font(.caption)
                                        .foregroundStyle(.secondary)
                                }
                                Spacer()
                                VStack(alignment: .trailing) {
                                    holdingValueText(holding)
                                    pnlText(holding)
                                }
                            }
                            .onTapGesture {
                                editingHolding = holding
                                showHolding = true
                            }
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
            MoneyText(minor: usd, currency: "USD", font: .caption)
        } else {
            MoneyText(minor: holding.marketValueInrMinor ?? holding.marketValueMinor ?? 0, font: .caption)
        }
    }

    @ViewBuilder
    private func pnlText(_ holding: Holding) -> some View {
        let pnl = store.displayUSD
            ? ((holding.currency ?? "").uppercased() == "USD" ? (holding.pnlMinor ?? 0) : usdFromINR(holding.pnlInrMinor ?? 0))
            : (holding.pnlInrMinor ?? holding.pnlMinor ?? 0)
        MoneyText(minor: pnl, currency: store.displayUSD ? "USD" : "INR", signed: true, font: .caption2)
            .foregroundStyle(pnl >= 0 ? FinzTheme.positive : FinzTheme.negative)
    }

    private func usdFromINR(_ inr: Int64) -> Int64 {
        let rate = store.fx?.rateMicros ?? store.netWorth?.fxUsdinrMicros ?? 83_500_000
        guard rate != 0 else { return 0 }
        return (inr * 1_000_000) / rate
    }

    private func metric(_ title: String, _ value: Int64?) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(title).font(.caption).foregroundStyle(.secondary)
            MoneyText(minor: value ?? 0, font: .subheadline)
        }
    }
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
                balance = String(format: "%.2f", Double(existing.balanceMinor ?? 0) / 100)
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
                avg = String(format: "%.2f", Double(existing.avgBuyPriceMinor ?? 0) / 100)
                latest = String(format: "%.2f", Double(existing.latestPriceMinor ?? 0) / 100)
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
