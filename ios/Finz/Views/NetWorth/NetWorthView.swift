import SwiftUI

struct NetWorthView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.colorScheme) private var scheme
    @State private var showAccount = false
    @State private var showHolding = false
    @State private var editingAccount: Account?
    @State private var editingHolding: Holding?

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
                if sizeClass == .regular {
                    Table(store.deposits) {
                        TableColumn("Institution") { Text($0.institution ?? "—") }
                        TableColumn("Type") { Text($0.depositType.label) }
                        TableColumn("Accrued") { MoneyText(minor: $0.accruedValueMinor ?? 0, font: .caption) }
                        TableColumn("Maturity") { MoneyText(minor: $0.maturityValueMinor ?? 0, font: .caption) }
                    }
                    .frame(minHeight: 160)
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
                if sizeClass == .regular {
                    Table(store.holdings) {
                        TableColumn("Broker") { Text($0.brokerKind.label) }
                        TableColumn("Symbol") { Text($0.symbol ?? "—") }
                        TableColumn("Market") { Text($0.market ?? "—") }
                        TableColumn("Qty") { Text(String(format: "%.2f", $0.quantity ?? 0)) }
                        TableColumn("Value") {
                            MoneyText(minor: $0.marketValueMinor ?? 0, currency: $0.currency ?? "INR", font: .caption)
                        }
                        TableColumn("INR") { MoneyText(minor: $0.marketValueInrMinor ?? 0, font: .caption) }
                    }
                    .frame(minHeight: 220)
                } else {
                    ForEach(store.holdings) { holding in
                        HStack {
                            VStack(alignment: .leading, spacing: 2) {
                                Text(holding.symbol ?? "Holding").font(.body.weight(.medium))
                                Text("\(holding.brokerKind.label) · \(holding.market ?? "")")
                                    .font(.caption)
                                    .foregroundStyle(.secondary)
                            }
                            Spacer()
                            VStack(alignment: .trailing) {
                                MoneyText(minor: holding.marketValueMinor ?? 0, currency: holding.currency ?? "INR", font: .subheadline)
                                MoneyText(minor: holding.marketValueInrMinor ?? 0, font: .caption)
                                    .foregroundStyle(.secondary)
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
