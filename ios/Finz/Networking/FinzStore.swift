import Foundation
import SwiftUI

@MainActor
final class FinzStore: ObservableObject {
    @Published var baseURLString: String
    @Published var apiToken: String
    @Published var forceMock: Bool
    @Published var needsSetup = true
    @Published var showingCachedData = false
    @Published var lastSyncedAt: Date?
    @Published var pendingSpendCount = 0

    @Published var usingMock = false
    @Published var isLoading = false
    @Published var statusMessage: String?
    @Published var lastError: String?

    @Published var dashboard: Dashboard?
    @Published var accounts: [Account] = []
    @Published var transactions: [Transaction] = []
    @Published var commitments: [Commitment] = []
    @Published var goals: [SavingsGoal] = []
    @Published var deposits: [Deposit] = []
    @Published var holdings: [Holding] = []
    @Published var floor: FloorState?
    @Published var netWorth: NetWorth?
    @Published var fx: FXRate?
    @Published var remoteSettings: AppSettingsPayload?
    @Published var brokerStatus: BrokerStatusResponse?
    @Published var portfolio: PortfolioBreakdown?
    @Published var displayUSD = false

    @Published var selectedMonth: String = IST.monthString()
    @Published var searchText = ""
    @Published var categoryFilter: String?
    @Published var typeFilter: String?

    private var mock = MockEngine()
    private let defaults = UserDefaults.standard

    init() {
        baseURLString = defaults.string(forKey: "finz.baseURL") ?? "http://127.0.0.1:8080"
        if let stored = KeychainStore.get(account: "apiToken"), !stored.isEmpty {
            apiToken = stored
        } else if let legacy = defaults.string(forKey: "finz.token"), !legacy.isEmpty {
            apiToken = legacy
            KeychainStore.set(legacy, account: "apiToken")
            defaults.removeObject(forKey: "finz.token")
        } else {
            apiToken = ""
        }
        forceMock = defaults.bool(forKey: "finz.forceMock")
        needsSetup = !forceMock && apiToken.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        pendingSpendCount = PendingSpendQueue.load().count
        if forceMock {
            applyMock()
        } else if let cached = SnapshotCache.load() {
            applyCache(cached)
        }
    }

    var client: APIClient? {
        guard let url = URL(string: baseURLString.trimmingCharacters(in: .whitespacesAndNewlines)),
              url.scheme != nil else { return nil }
        return APIClient(baseURL: url, token: apiToken)
    }

    var spendAccounts: [Account] {
        accounts.filter { $0.accountType == .bank || $0.accountType == .cash }
    }

    var filteredTransactions: [Transaction] {
        transactions.filter { txn in
            if let categoryFilter, !categoryFilter.isEmpty, txn.category != categoryFilter { return false }
            if let typeFilter, !typeFilter.isEmpty, txn.type != typeFilter { return false }
            if searchText.isEmpty { return true }
            let hay = "\(txn.category ?? "") \(txn.note ?? "") \(accountName(txn.accountId))".lowercased()
            return hay.contains(searchText.lowercased())
        }
        .sorted { ($0.occurredOn ?? "") > ($1.occurredOn ?? "") }
    }

    func persistSettings() {
        defaults.set(baseURLString, forKey: "finz.baseURL")
        defaults.set(forceMock, forKey: "finz.forceMock")
        defaults.removeObject(forKey: "finz.token")
        let token = apiToken.trimmingCharacters(in: .whitespacesAndNewlines)
        if token.isEmpty {
            KeychainStore.delete(account: "apiToken")
        } else if !KeychainStore.set(token, account: "apiToken") {
            lastError = "Could not save the API token in the Keychain."
        }
    }

    func accountName(_ id: String?) -> String {
        accounts.first(where: { $0.id == id })?.displayName ?? "Account"
    }

    func bootstrap() async {
        persistSettings()
        if forceMock {
            applyMock()
            needsSetup = false
            statusMessage = "Demo data is on. These figures are samples, not your money."
            return
        }
        if needsSetup { return }
        await refreshAll()
    }

    func enableDemo() {
        forceMock = true
        needsSetup = false
        persistSettings()
        applyMock()
        statusMessage = "Demo data is on. These figures are samples, not your money."
    }

    func completeSetup() async -> String {
        persistSettings()
        let token = apiToken.trimmingCharacters(in: .whitespacesAndNewlines)
        if KeychainStore.get(account: "apiToken") != token {
            return "Could not save the API token in the Keychain."
        }
        let message = await testConnection()
        if message.hasPrefix("Connected") {
            needsSetup = false
            forceMock = false
            persistSettings()
            await refreshAll()
        }
        return message
    }

    func refreshAll() async {
        isLoading = true
        lastError = nil
        defer { isLoading = false }

        if forceMock {
            applyMock()
            return
        }

        guard let client else {
            showSyncFailure(APIError.invalidURL)
            return
        }

        do {
            try await client.health()
            _ = try await client.dashboardAuthorized()
            await flushPendingSpends()
            async let dash = client.dashboard()
            async let acc = client.accounts()
            async let tx = client.transactions(month: selectedMonth, accountId: nil, category: nil, type: nil)
            async let cmt = client.commitments(month: selectedMonth)
            async let g = client.savingsGoals()
            async let d = client.deposits()
            async let h = client.holdings()
            async let fl = client.floor()
            async let nw = client.netWorth()
            async let fxRate = client.fxRates()
            async let st = client.settings()
            async let br = client.brokerStatus()
            async let pb = client.portfolioBreakdown()

            dashboard = try await dash
            accounts = try await acc
            transactions = try await tx
            commitments = try await cmt
            goals = try await g
            deposits = try await d
            holdings = try await h
            floor = try await fl
            netWorth = try await nw
            fx = try await fxRate
            remoteSettings = try await st
            brokerStatus = try? await br
            portfolio = try? await pb
            usingMock = false
            showingCachedData = false
            lastSyncedAt = Date()
            statusMessage = pendingSpendCount > 0 ? "\(pendingSpendCount) spend(s) waiting to sync." : nil
            persistCache()
        } catch {
            showSyncFailure(error)
        }
    }

    func refreshTransactions() async {
        if usingMock {
            transactions = mock.snapshot.transactions.filter { ($0.occurredOn ?? "").hasPrefix(selectedMonth) }
            return
        }
        guard let client else { return }
        do {
            transactions = try await client.transactions(month: selectedMonth, accountId: nil, category: categoryFilter, type: typeFilter)
        } catch {
            lastError = error.localizedDescription
        }
    }

    func saveTransaction(_ write: TransactionWrite, existingId: String?) async -> Bool {
        var payload = write
        if existingId == nil, payload.clientId == nil || payload.clientId?.isEmpty == true {
            payload.clientId = UUID().uuidString
        }
        if existingId != nil {
            payload.clientId = nil
        }
        if usingMock {
            _ = mock.applyTransaction(payload, existingId: existingId)
            applyMock()
            return true
        }
        guard let client else {
            lastError = "Connect to the backend to save a spend."
            return false
        }
        do {
            if let existingId {
                _ = try await client.updateTransaction(id: existingId, payload)
            } else {
                _ = try await client.createTransaction(payload)
            }
            if let clientId = payload.clientId {
                PendingSpendQueue.remove(id: clientId)
                pendingSpendCount = PendingSpendQueue.load().count
            }
            await refreshAll()
            return true
        } catch {
            if existingId == nil, isRetryable(error), let clientId = payload.clientId {
                PendingSpendQueue.enqueue(PendingSpend(id: clientId, write: payload))
                pendingSpendCount = PendingSpendQueue.load().count
                lastError = "Could not reach the server. The spend is saved on this device and will retry."
                statusMessage = lastError
                return true
            }
            lastError = error.localizedDescription
            return false
        }
    }

    private func flushPendingSpends() async {
        guard let client, !usingMock else { return }
        for item in PendingSpendQueue.load() {
            do {
                _ = try await client.createTransaction(item.write)
                PendingSpendQueue.remove(id: item.id)
            } catch {
                lastError = error.localizedDescription
                break
            }
        }
        pendingSpendCount = PendingSpendQueue.load().count
    }

    private func isRetryable(_ error: Error) -> Bool {
        if case APIError.transport = error { return true }
        if case APIError.http(let code, _) = error { return code >= 500 }
        return false
    }

    func deleteTransaction(_ id: String) async {
        if usingMock {
            mock.deleteTransaction(id: id)
            applyMock()
            return
        }
        guard let client else { return }
        do {
            try await client.deleteTransaction(id: id)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func previewCheckin(_ request: CheckinRequest) async -> CheckinPreview? {
        if usingMock { return mock.previewCheckin(request) }
        guard let client else { return nil }
        do {
            return try await client.previewCheckin(request)
        } catch {
            lastError = error.localizedDescription
            return nil
        }
    }

    func commitCheckin(_ request: CheckinRequest) async {
        if usingMock {
            _ = mock.commitCheckin(request)
            applyMock()
            return
        }
        guard let client else { return }
        do {
            try await client.commitCheckin(request)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func updateFloor(amount: Int64, reason: String) async {
        let write = FloorWrite(newAmountMinor: amount, reason: reason, date: IST.todayString())
        if usingMock {
            mock.applyFloor(write)
            applyMock()
            return
        }
        guard let client else { return }
        do {
            floor = try await client.updateFloor(write)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func checkAffordability(amount: Int64, accountId: String?) async -> AffordabilityResult? {
        if usingMock { return mock.affordability(amount: amount) }
        guard let client else { return nil }
        do {
            return try await client.affordability(AffordabilityRequest(amountMinor: amount, accountId: accountId))
        } catch {
            lastError = error.localizedDescription
            return nil
        }
    }

    func payCommitment(_ id: String) async {
        if usingMock {
            if let idx = mock.snapshot.commitments.firstIndex(where: { $0.id == id }) {
                mock.snapshot.commitments[idx].paidThisMonth = true
            }
            applyMock()
            return
        }
        guard let client else { return }
        do {
            try await client.payCommitment(id: id, month: selectedMonth)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func saveAccount(_ write: AccountWrite, existingId: String?) async {
        if usingMock {
            if let existingId, let idx = mock.snapshot.accounts.firstIndex(where: { $0.id == existingId }) {
                mock.snapshot.accounts[idx].name = write.name
                mock.snapshot.accounts[idx].type = write.type
                mock.snapshot.accounts[idx].institution = write.institution
                mock.snapshot.accounts[idx].currency = write.currency
                mock.snapshot.accounts[idx].balanceMinor = write.balanceMinor
                mock.snapshot.accounts[idx].includeInSafeToSpend = write.includeInSafeToSpend
                mock.snapshot.accounts[idx].statementDay = write.statementDay
                mock.snapshot.accounts[idx].dueDay = write.dueDay
                mock.snapshot.accounts[idx].notes = write.notes
            } else {
                mock.snapshot.accounts.append(
                    Account(
                        name: write.name,
                        type: write.type,
                        institution: write.institution,
                        currency: write.currency,
                        balanceMinor: write.balanceMinor,
                        includeInSafeToSpend: write.includeInSafeToSpend,
                        statementDay: write.statementDay,
                        dueDay: write.dueDay,
                        notes: write.notes
                    )
                )
            }
            applyMock()
            return
        }
        guard let client else { return }
        do {
            if let existingId {
                _ = try await client.updateAccount(id: existingId, write)
            } else {
                _ = try await client.createAccount(write)
            }
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func deleteAccount(_ id: String) async {
        if usingMock {
            mock.snapshot.accounts.removeAll { $0.id == id }
            applyMock()
            return
        }
        guard let client else { return }
        do {
            try await client.deleteAccount(id: id)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func saveCommitment(_ write: CommitmentWrite, existingId: String?) async {
        if usingMock {
            if let existingId, let idx = mock.snapshot.commitments.firstIndex(where: { $0.id == existingId }) {
                mock.snapshot.commitments[idx].name = write.name
                mock.snapshot.commitments[idx].kind = write.kind
                mock.snapshot.commitments[idx].amountMinor = write.amountMinor
                mock.snapshot.commitments[idx].dueDay = write.dueDay
                mock.snapshot.commitments[idx].remainingInstallments = write.remainingInstallments
                mock.snapshot.commitments[idx].accountId = write.accountId
                mock.snapshot.commitments[idx].category = write.category
                mock.snapshot.commitments[idx].active = write.active
            } else {
                mock.snapshot.commitments.append(
                    Commitment(
                        name: write.name,
                        kind: write.kind,
                        amountMinor: write.amountMinor,
                        dueDay: write.dueDay,
                        remainingInstallments: write.remainingInstallments,
                        accountId: write.accountId,
                        category: write.category,
                        active: write.active,
                        paidThisMonth: false
                    )
                )
            }
            applyMock()
            return
        }
        guard let client else { return }
        do {
            if let existingId {
                _ = try await client.updateCommitment(id: existingId, write)
            } else {
                _ = try await client.createCommitment(write)
            }
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func saveGoal(_ write: SavingsGoalWrite, existingId: String?) async {
        if usingMock {
            if let existingId, let idx = mock.snapshot.goals.firstIndex(where: { $0.id == existingId }) {
                mock.snapshot.goals[idx].name = write.name
                mock.snapshot.goals[idx].targetAmountMinor = write.targetAmountMinor
                mock.snapshot.goals[idx].currentSavedMinor = write.currentSavedMinor
                mock.snapshot.goals[idx].targetDate = write.targetDate
                mock.snapshot.goals[idx].monthlyContributionMinor = write.monthlyContributionMinor
            } else {
                mock.snapshot.goals.append(
                    SavingsGoal(
                        name: write.name,
                        targetAmountMinor: write.targetAmountMinor,
                        currentSavedMinor: write.currentSavedMinor,
                        targetDate: write.targetDate,
                        monthlyContributionMinor: write.monthlyContributionMinor
                    )
                )
            }
            applyMock()
            return
        }
        guard let client else { return }
        do {
            if let existingId {
                _ = try await client.updateSavingsGoal(id: existingId, write)
            } else {
                _ = try await client.createSavingsGoal(write)
            }
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func saveDeposit(_ write: DepositWrite, existingId: String?) async {
        if usingMock {
            if let existingId, let idx = mock.snapshot.deposits.firstIndex(where: { $0.id == existingId }) {
                mock.snapshot.deposits[idx].institution = write.institution
                mock.snapshot.deposits[idx].type = write.type
                mock.snapshot.deposits[idx].principalMinor = write.principalMinor
                mock.snapshot.deposits[idx].monthlyInstallmentMinor = write.monthlyInstallmentMinor
                mock.snapshot.deposits[idx].annualRateBps = write.annualRateBps
                mock.snapshot.deposits[idx].compoundingPerYear = write.compoundingPerYear
                mock.snapshot.deposits[idx].startDate = write.startDate
                mock.snapshot.deposits[idx].maturityDate = write.maturityDate
                mock.snapshot.deposits[idx].currency = write.currency
            } else {
                mock.snapshot.deposits.append(
                    Deposit(
                        institution: write.institution,
                        type: write.type,
                        principalMinor: write.principalMinor,
                        monthlyInstallmentMinor: write.monthlyInstallmentMinor,
                        annualRateBps: write.annualRateBps,
                        compoundingPerYear: write.compoundingPerYear,
                        startDate: write.startDate,
                        maturityDate: write.maturityDate,
                        accruedValueMinor: write.principalMinor,
                        maturityValueMinor: write.principalMinor,
                        currency: write.currency
                    )
                )
            }
            applyMock()
            return
        }
        guard let client else { return }
        do {
            if let existingId {
                _ = try await client.updateDeposit(id: existingId, write)
            } else {
                _ = try await client.createDeposit(write)
            }
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func saveHolding(_ write: HoldingWrite, existingId: String?) async {
        let qty = write.quantity
        let price = write.latestPriceMinor ?? write.avgBuyPriceMinor
        let mv = Int64((qty * Double(price)).rounded())
        let inr: Int64
        if write.currency.uppercased() == "USD" {
            let rate = mock.snapshot.fx.rateMicros ?? fx?.rateMicros ?? 83_500_000
            inr = (mv * rate + 500_000) / 1_000_000
        } else {
            inr = mv
        }
        if usingMock {
            if let existingId, let idx = mock.snapshot.holdings.firstIndex(where: { $0.id == existingId }) {
                mock.snapshot.holdings[idx].broker = write.broker
                mock.snapshot.holdings[idx].symbol = write.symbol
                mock.snapshot.holdings[idx].market = write.market
                mock.snapshot.holdings[idx].quantity = write.quantity
                mock.snapshot.holdings[idx].avgBuyPriceMinor = write.avgBuyPriceMinor
                mock.snapshot.holdings[idx].currency = write.currency
                mock.snapshot.holdings[idx].latestPriceMinor = price
                mock.snapshot.holdings[idx].marketValueMinor = mv
                mock.snapshot.holdings[idx].marketValueInrMinor = inr
            } else {
                mock.snapshot.holdings.append(
                    Holding(
                        broker: write.broker,
                        symbol: write.symbol,
                        market: write.market,
                        quantity: write.quantity,
                        avgBuyPriceMinor: write.avgBuyPriceMinor,
                        currency: write.currency,
                        latestPriceMinor: price,
                        marketValueMinor: mv,
                        marketValueInrMinor: inr
                    )
                )
            }
            applyMock()
            return
        }
        guard let client else { return }
        do {
            if let existingId {
                _ = try await client.updateHolding(id: existingId, write)
            } else {
                _ = try await client.createHolding(write)
            }
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func updateRemoteSettings(paydayDay: Int) async {
        if usingMock {
            mock.snapshot.settings.paydayDay = paydayDay
            applyMock()
            return
        }
        guard let client else { return }
        do {
            remoteSettings = try await client.updateSettings(AppSettingsPayload(paydayDay: paydayDay, timezone: "Asia/Kolkata", currentFloorMinor: remoteSettings?.currentFloorMinor))
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func updateFX(rateMicros: Int64) async {
        let body = FXRate(pair: "USDINR", rateMicros: rateMicros, asOf: IST.todayString())
        if usingMock {
            mock.snapshot.fx = body
            applyMock()
            return
        }
        guard let client else { return }
        do {
            fx = try await client.updateFXRates(body)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func deleteHolding(_ id: String) async {
        if usingMock {
            mock.snapshot.holdings.removeAll { $0.id == id }
            applyMock()
            return
        }
        guard let client else { return }
        do {
            try await client.deleteHolding(id: id)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func deleteDeposit(_ id: String) async {
        if usingMock {
            mock.snapshot.deposits.removeAll { $0.id == id }
            applyMock()
            return
        }
        guard let client else { return }
        do {
            try await client.deleteDeposit(id: id)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func saveZerodhaCredentials(apiKey: String, apiSecret: String) async {
        guard let client, !usingMock else {
            lastError = "Connect to the backend to save broker credentials."
            return
        }
        do {
            _ = try await client.saveZerodhaCredentials(apiKey: apiKey, apiSecret: apiSecret)
            brokerStatus = try await client.brokerStatus()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func zerodhaLoginURL() async -> String? {
        guard let client, !usingMock else { return nil }
        do {
            return try await client.zerodhaLoginURL().loginUrl
        } catch {
            lastError = error.localizedDescription
            return nil
        }
    }

    func submitZerodhaToken(requestToken: String?, accessToken: String?) async {
        guard let client, !usingMock else { return }
        do {
            _ = try await client.zerodhaCallback(requestToken: requestToken, accessToken: accessToken)
            brokerStatus = try await client.brokerStatus()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func syncBroker(_ broker: String) async {
        guard let client, !usingMock else {
            lastError = "Connect to the backend to sync brokers."
            return
        }
        do {
            if broker == "zerodha" {
                _ = try await client.syncZerodha()
            } else {
                _ = try await client.syncIndmoney()
            }
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func saveIndmoneyToken(_ token: String) async {
        guard let client, !usingMock else { return }
        do {
            _ = try await client.saveIndmoneyToken(token)
            brokerStatus = try await client.brokerStatus()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func importVestedCSV(_ csv: String) async {
        guard let client, !usingMock else { return }
        do {
            _ = try await client.importVested(csv: csv, commit: true)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func refreshQuotesAndFX() async {
        guard let client, !usingMock else {
            lastError = "Connect to the backend to refresh quotes."
            return
        }
        do {
            _ = try await client.refreshMarket()
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func previewCSV(_ csv: String, accountId: String?) async -> CSVPreviewResponse? {
        guard let client, !usingMock else { return nil }
        do {
            return try await client.previewCSV(csv, accountId: accountId)
        } catch {
            lastError = error.localizedDescription
            return nil
        }
    }

    func commitCSV(_ csv: String, accountId: String?) async -> CSVCommitResponse? {
        guard let client, !usingMock else { return nil }
        do {
            let result = try await client.commitCSV(csv, accountId: accountId)
            await refreshAll()
            return result
        } catch {
            lastError = error.localizedDescription
            return nil
        }
    }

    func parseBankAlert(_ text: String, commit: Bool) async -> AlertResult? {
        guard let client, !usingMock else { return nil }
        do {
            let result = try await client.parseAlert(text, accountId: nil, commit: commit)
            if commit { await refreshAll() }
            return result
        } catch {
            lastError = error.localizedDescription
            return nil
        }
    }

    func seedBackend() async {
        guard let client else { return }
        do {
            try await client.seed()
            forceMock = false
            needsSetup = false
            persistSettings()
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func testConnection() async -> String {
        persistSettings()
        guard let client else { return "Invalid URL" }
        do {
            try await client.health()
            try await client.ready()
            _ = try await client.dashboardAuthorized()
            return "Connected. Token accepted."
        } catch {
            return error.localizedDescription
        }
    }

    func contributeGoal(_ id: String, amountMinor: Int64) async {
        if usingMock {
            if let idx = mock.snapshot.goals.firstIndex(where: { $0.id == id }) {
                mock.snapshot.goals[idx].currentSavedMinor = (mock.snapshot.goals[idx].currentSavedMinor ?? 0) + amountMinor
            }
            applyMock()
            return
        }
        guard let client else { return }
        do {
            _ = try await client.contributeSavingsGoal(id: id, amountMinor: amountMinor)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    func closeDeposit(_ id: String, creditAccountId: String?) async {
        if usingMock {
            mock.closeDeposit(id, creditAccountId: creditAccountId)
            applyMock()
            return
        }
        guard let client else { return }
        do {
            _ = try await client.closeDeposit(id: id, closedValueMinor: nil, creditAccountId: creditAccountId)
            await refreshAll()
        } catch {
            lastError = error.localizedDescription
        }
    }

    private func showSyncFailure(_ error: Error) {
        usingMock = false
        lastError = error.localizedDescription
        let unreachable: Bool
        if case APIError.transport = error {
            unreachable = true
        } else {
            unreachable = false
        }
        if dashboard != nil || !accounts.isEmpty {
            showingCachedData = true
            let stamp = lastSyncedAt.map { $0.formatted(date: .abbreviated, time: .shortened) } ?? "an earlier sync"
            if unreachable {
                statusMessage = "Server unreachable. Showing last synced data from \(stamp)."
            } else {
                statusMessage = "Could not refresh. Showing last synced data from \(stamp)."
            }
        } else {
            showingCachedData = false
            dashboard = nil
            statusMessage = unreachable ? "Server unreachable. No live balances to show." : error.localizedDescription
        }
    }

    private func persistCache() {
        SnapshotCache.save(
            CachedSnapshot(
                savedAt: lastSyncedAt ?? Date(),
                dashboard: dashboard,
                accounts: accounts,
                transactions: transactions,
                commitments: commitments,
                goals: goals,
                deposits: deposits,
                holdings: holdings,
                floor: floor,
                netWorth: netWorth,
                fx: fx,
                settings: remoteSettings,
                portfolio: portfolio
            )
        )
    }

    private func applyCache(_ cached: CachedSnapshot) {
        usingMock = false
        showingCachedData = true
        lastSyncedAt = cached.savedAt
        dashboard = cached.dashboard
        accounts = cached.accounts
        transactions = cached.transactions
        commitments = cached.commitments
        goals = cached.goals
        deposits = cached.deposits
        holdings = cached.holdings
        floor = cached.floor
        netWorth = cached.netWorth
        fx = cached.fx
        remoteSettings = cached.settings
        portfolio = cached.portfolio
        statusMessage = "Showing last synced data from \(cached.savedAt.formatted(date: .abbreviated, time: .shortened))."
    }

    private func applyMock() {
        usingMock = true
        showingCachedData = false
        accounts = mock.snapshot.accounts
        transactions = mock.snapshot.transactions.filter { selectedMonth.isEmpty || ($0.occurredOn ?? "").hasPrefix(selectedMonth) }
        commitments = mock.snapshot.commitments
        goals = mock.snapshot.goals
        deposits = mock.snapshot.deposits
        holdings = mock.snapshot.holdings
        floor = mock.snapshot.floor
        fx = mock.snapshot.fx
        remoteSettings = mock.snapshot.settings
        dashboard = mock.dashboard()
        netWorth = mock.netWorth()
        let pnlInr = holdings.reduce(Int64(0)) { $0 + ($1.pnlInrMinor ?? $1.pnlMinor ?? 0) }
        let rate = fx?.rateMicros ?? 83_500_000
        let pnlUsd = rate == 0 ? 0 : (pnlInr * 1_000_000) / rate
        let stocks = (netWorth?.indianStocksMinor ?? 0) + (netWorth?.usStocksInrMinor ?? 0)
        portfolio = PortfolioBreakdown(totalInrMinor: stocks, totalUsdMinor: rate == 0 ? 0 : (stocks * 1_000_000) / rate, pnlInrMinor: pnlInr, pnlUsdMinor: pnlUsd, byBroker: nil)
        brokerStatus = nil
    }
}
