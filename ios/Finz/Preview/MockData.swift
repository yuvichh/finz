import Foundation

enum MockData {
    static let hdfc = "acc-hdfc"
    static let icici = "acc-icici"
    static let cash = "acc-cash"
    static let card = "acc-card"
    static let zerodha = "acc-zerodha"

    static func snapshot() -> MockSnapshot {
        let month = IST.monthString()
        let today = IST.todayString()
        let accounts: [Account] = [
            Account(id: hdfc, name: "HDFC Salary", type: "bank", institution: "HDFC Bank", currency: "INR", balanceMinor: 18_450_000, includeInSafeToSpend: true, notes: "Primary salary account"),
            Account(id: icici, name: "ICICI Savings", type: "bank", institution: "ICICI Bank", currency: "INR", balanceMinor: 6_220_050, includeInSafeToSpend: true),
            Account(id: cash, name: "Household cash wallet for weekend spends", type: "cash", institution: "Cash", currency: "INR", balanceMinor: 340_050, includeInSafeToSpend: true),
            Account(id: card, name: "HDFC Millennia", type: "credit_card", institution: "HDFC Bank", currency: "INR", balanceMinor: -1_245_000, includeInSafeToSpend: false, statementDay: 12, dueDay: 2),
            Account(id: zerodha, name: "Zerodha", type: "brokerage", institution: "Zerodha", currency: "INR", balanceMinor: 0, includeInSafeToSpend: false, notes: "Holdings tracked separately")
        ]

        let transactions: [Transaction] = [
            Transaction(id: "txn-1", accountId: hdfc, amountMinor: -185_000, type: "expense", category: "Groceries", note: "Nature's Basket", occurredOn: day(month, 21)),
            Transaction(id: "txn-2", accountId: hdfc, amountMinor: -42_000, type: "expense", category: "Transport", note: "Metro + auto", occurredOn: day(month, 21)),
            Transaction(id: "txn-3", accountId: cash, amountMinor: -18_000, type: "expense", category: "Food", note: "Filter coffee", occurredOn: day(month, 20)),
            Transaction(id: "txn-4", accountId: hdfc, amountMinor: -2_400_000, type: "expense", category: "Rent", note: "December rent", occurredOn: day(month, 3)),
            Transaction(id: "txn-5", accountId: hdfc, amountMinor: 18_500_000, type: "income", category: "Salary", note: "November salary", occurredOn: day(month, 1)),
            Transaction(id: "txn-6", accountId: icici, amountMinor: -799_00, type: "expense", category: "Utilities", note: "Airtel fiber", occurredOn: day(month, 8)),
            Transaction(id: "txn-7", accountId: card, amountMinor: -1_250_00, type: "expense", category: "Shopping", note: "Uniqlo", occurredOn: day(month, 14)),
            Transaction(id: "txn-8", accountId: hdfc, amountMinor: -3_450_00, type: "expense", category: "EMI", note: "Home loan EMI", occurredOn: day(month, 5)),
            Transaction(id: "txn-9", accountId: icici, amountMinor: -560_00, type: "expense", category: "Health", note: "Pharmacy", occurredOn: day(month, 11)),
            Transaction(id: "txn-10", accountId: hdfc, amountMinor: -220_00, type: "expense", category: "Entertainment", note: "Cinema", occurredOn: today),
            Transaction(id: "txn-11", accountId: hdfc, amountMinor: -1_250_75, type: "expense", category: "Food", note: "The extremely long neighbourhood bakery and coffee counter", occurredOn: today),
            Transaction(id: "txn-12", accountId: icici, amountMinor: 270_00, type: "income", category: "Deposit interest", note: "HDFC FD interest", occurredOn: day(month, 18)),
            Transaction(id: "txn-13", accountId: icici, amountMinor: 20_000_00, type: "transfer", category: "Deposit principal", note: "HDFC FD principal returned", occurredOn: day(month, 18)),
            Transaction(id: "txn-14", accountId: hdfc, amountMinor: -100_00, type: "adjustment", category: "Miscellaneous / Unaccounted", note: "Bank check-in correction", occurredOn: day(month, 19))
        ]

        let commitments: [Commitment] = [
            Commitment(id: "cmt-rent", name: "Rent", kind: "bill", amountMinor: 2_400_000, dueDay: 3, accountId: hdfc, category: "Rent", active: true, paidThisMonth: true),
            Commitment(id: "cmt-emi", name: "Home loan EMI", kind: "emi", amountMinor: 3_450_00, dueDay: 5, remainingInstallments: 142, accountId: hdfc, category: "EMI", active: true, paidThisMonth: true),
            Commitment(id: "cmt-fiber", name: "Airtel fiber", kind: "bill", amountMinor: 799_00, dueDay: 8, accountId: icici, category: "Utilities", active: true, paidThisMonth: true),
            Commitment(id: "cmt-sip", name: "Index SIP", kind: "bill", amountMinor: 1_500_000, dueDay: 30, accountId: hdfc, category: "Transfer", active: true, paidThisMonth: false),
            Commitment(id: "cmt-card", name: "Millennia card bill for the long statement cycle", kind: "bill", amountMinor: 1_245_000, dueDay: 31, accountId: hdfc, category: "Transfer", active: true, paidThisMonth: false)
        ]

        let goals: [SavingsGoal] = [
            SavingsGoal(id: "goal-emergency", name: "Emergency fund", targetAmountMinor: 50_000_000, currentSavedMinor: 28_400_000, targetDate: "2027-06-30", monthlyContributionMinor: 2_000_000),
            SavingsGoal(id: "goal-japan", name: "Japan trip", targetAmountMinor: 18_000_000, currentSavedMinor: 6_250_000, targetDate: "2027-03-15", monthlyContributionMinor: 1_200_000)
        ]

        let deposits: [Deposit] = [
            Deposit(id: "dep-fd1", institution: "HDFC Bank", type: "fd", principalMinor: 20_000_000, annualRateBps: 710, compoundingPerYear: 4, startDate: "2026-04-01", maturityDate: "2027-04-01", accruedValueMinor: 21_048_000, maturityValueMinor: 21_456_000, currency: "INR"),
            Deposit(id: "dep-rd1", institution: "ICICI Bank", type: "rd", principalMinor: 0, monthlyInstallmentMinor: 1_000_000, annualRateBps: 680, compoundingPerYear: 4, startDate: "2026-01-05", maturityDate: "2027-01-05", accruedValueMinor: 12_186_000, maturityValueMinor: 12_430_000, currency: "INR")
        ]

        let holdings: [Holding] = [
            Holding(id: "h-nifty", broker: "zerodha", symbol: "NIFTYBEES", market: "IN", quantity: 120, avgBuyPriceMinor: 24_850, currency: "INR", latestPriceMinor: 26_140, marketValueMinor: 3_136_800, marketValueInrMinor: 3_136_800, costBasisMinor: 2_982_000, pnlMinor: 154_800, pnlInrMinor: 154_800),
            Holding(id: "h-infy", broker: "zerodha", symbol: "INFY", market: "IN", quantity: 40, avgBuyPriceMinor: 148_500, currency: "INR", latestPriceMinor: 162_200, marketValueMinor: 6_488_000, marketValueInrMinor: 6_488_000, costBasisMinor: 5_940_000, pnlMinor: 548_000, pnlInrMinor: 548_000),
            Holding(id: "h-ppfas", broker: "indmoney", symbol: "PPFAS", market: "IN", quantity: 85.42, avgBuyPriceMinor: 7_820, currency: "INR", latestPriceMinor: 8_410, marketValueMinor: 718_382, marketValueInrMinor: 718_382, costBasisMinor: 667_984, pnlMinor: 50_398, pnlInrMinor: 50_398),
            Holding(id: "h-voo", broker: "vested", symbol: "VOO", market: "US", quantity: 6.5, avgBuyPriceMinor: 48_200, currency: "USD", latestPriceMinor: 52_450, marketValueMinor: 340_925, marketValueInrMinor: 28_467_238, costBasisMinor: 313_300, pnlMinor: 27_625, pnlInrMinor: 2_306_688)
        ]

        return MockSnapshot(
            accounts: accounts,
            transactions: transactions,
            commitments: commitments,
            goals: goals,
            deposits: deposits,
            holdings: holdings,
            floor: FloorState(
                currentFloorMinor: 8_000_000,
                history: [
                    FloorHistoryItem(id: "fl-1", date: "2026-10-01", previousAmountMinor: 6_000_000, newAmountMinor: 7_000_000, reason: "Raised after bonus"),
                    FloorHistoryItem(id: "fl-2", date: "2026-12-01", previousAmountMinor: 7_000_000, newAmountMinor: 8_000_000, reason: "Keep two months of rent aside")
                ]
            ),
            fx: FXRate(pair: "USDINR", rateMicros: 83_500_000, asOf: today),
            settings: AppSettingsPayload(paydayDay: 1, timezone: "Asia/Kolkata", currentFloorMinor: 8_000_000)
        )
    }

    private static func day(_ month: String, _ day: Int) -> String {
        String(format: "%@-%02d", month, day)
    }
}

struct MockSnapshot {
    var accounts: [Account]
    var transactions: [Transaction]
    var commitments: [Commitment]
    var goals: [SavingsGoal]
    var deposits: [Deposit]
    var holdings: [Holding]
    var floor: FloorState
    var fx: FXRate
    var settings: AppSettingsPayload
}

final class MockEngine {
    var snapshot: MockSnapshot

    init(snapshot: MockSnapshot = MockData.snapshot()) {
        self.snapshot = snapshot
    }

    func dashboard() -> Dashboard {
        let liquid = snapshot.accounts
            .filter { ($0.includeInSafeToSpend ?? false) && ($0.accountType == .bank || $0.accountType == .cash) }
            .reduce(Int64(0)) { $0 + ($1.balanceMinor ?? 0) }
        let floor = snapshot.floor.currentFloorMinor ?? 0
        let sts = liquid - floor
        let payday = snapshot.settings.paydayDay ?? 1
        let runway = paydayRunway(paydayDay: payday, safeToSpend: sts)
        let month = IST.monthString()
        let monthTx = snapshot.transactions.filter { ($0.occurredOn ?? "").hasPrefix(month) }
        let income = monthTx.filter { $0.txnType == .income }.reduce(Int64(0)) { $0 + abs($1.amountMinor ?? 0) }
        let expense = monthTx.filter { $0.txnType == .expense }.reduce(Int64(0)) { $0 + abs($1.amountMinor ?? 0) }
        let recent = snapshot.transactions.sorted { ($0.occurredOn ?? "") > ($1.occurredOn ?? "") }.prefix(8)
        let todayDay = IST.calendar.component(.day, from: Date())
        let dues = snapshot.commitments.filter {
            ($0.active ?? true) && !($0.paidThisMonth ?? false) && ($0.dueDay ?? 1) >= todayDay
        }.map {
            UpcomingDue(id: $0.id, name: $0.name, kind: $0.kind, amountMinor: $0.amountMinor, dueDay: $0.dueDay, paid: $0.paidThisMonth)
        }
        return Dashboard(
            asOf: ISO8601DateFormatter().string(from: Date()),
            timezone: "Asia/Kolkata",
            safeToSpendMinor: sts,
            currentFloorMinor: floor,
            liquidIncludedMinor: liquid,
            paydayDay: payday,
            paydayRunway: runway,
            monthSpend: MonthSpend(month: month, incomeMinor: income, expenseMinor: expense, netMinor: income - expense),
            upcomingDues: dues,
            recentTransactions: Array(recent)
        )
    }

    func netWorth() -> NetWorth {
        let banks = snapshot.accounts.filter { $0.accountType == .bank }.reduce(Int64(0)) { $0 + ($1.balanceMinor ?? 0) }
        let cash = snapshot.accounts.filter { $0.accountType == .cash }.reduce(Int64(0)) { $0 + ($1.balanceMinor ?? 0) }
        let liabilities = snapshot.accounts.filter { $0.accountType == .creditCard }.reduce(Int64(0)) { $0 + abs(min(0, $1.balanceMinor ?? 0)) }
        let deposits = snapshot.deposits.reduce(Int64(0)) { $0 + ($1.accruedValueMinor ?? $1.principalMinor ?? 0) }
        let indian = snapshot.holdings.filter { ($0.market ?? "IN") == "IN" }.reduce(Int64(0)) { $0 + ($1.marketValueInrMinor ?? $1.marketValueMinor ?? 0) }
        let us = snapshot.holdings.filter { ($0.market ?? "") == "US" }.reduce(Int64(0)) { $0 + ($1.marketValueInrMinor ?? 0) }
        let assets = banks + cash + deposits + indian + us
        return NetWorth(
            asOf: ISO8601DateFormatter().string(from: Date()),
            fxUsdinrMicros: snapshot.fx.rateMicros,
            banksMinor: banks,
            cashMinor: cash,
            depositsMinor: deposits,
            indianStocksMinor: indian,
            usStocksInrMinor: us,
            liabilitiesMinor: liabilities,
            totalAssetsMinor: assets,
            netWorthMinor: assets - liabilities
        )
    }

    func previewCheckin(_ request: CheckinRequest) -> CheckinPreview {
        var rows: [CheckinAccountPreview] = []
        var total: Int64 = 0
        for item in request.balances {
            guard let account = snapshot.accounts.first(where: { $0.id == item.accountId }) else { continue }
            let previous = account.balanceMinor ?? 0
            let reported = item.reportedBalanceMinor
            let drop = previous - reported
            let logged = snapshot.transactions.filter { $0.accountId == account.id }
            let spend = logged.filter { $0.txnType == .expense }.reduce(Int64(0)) { $0 + abs($1.amountMinor ?? 0) }
            let income = logged.filter { $0.txnType == .income }.reduce(Int64(0)) { $0 + abs($1.amountMinor ?? 0) }
            let net = logged.reduce(Int64(0)) { $0 + $1.signedAmount }
            let unaccounted = (reported - previous) - net
            total += unaccounted
            let suggestion: SuggestedAdjustment? = unaccounted == 0 ? nil : SuggestedAdjustment(
                amountMinor: unaccounted,
                type: "adjustment",
                category: "Miscellaneous / Unaccounted",
                note: "Bank check-in miscellaneous / unaccounted"
            )
            rows.append(
                CheckinAccountPreview(
                    accountId: account.id,
                    accountName: account.name,
                    previousBalanceMinor: previous,
                    reportedBalanceMinor: reported,
                    dropMinor: drop,
                    loggedSpendMinor: spend,
                    loggedIncomeMinor: income,
                    unaccountedMinor: unaccounted,
                    suggestedAdjustment: suggestion
                )
            )
        }
        return CheckinPreview(accounts: rows, totalUnaccountedMinor: total, floorChange: request.floorChange)
    }

    func commitCheckin(_ request: CheckinRequest) -> CheckinPreview {
        let preview = previewCheckin(request)
        for row in preview.accounts ?? [] {
            if let id = row.accountId, let idx = snapshot.accounts.firstIndex(where: { $0.id == id }) {
                snapshot.accounts[idx].balanceMinor = row.reportedBalanceMinor
            }
            if let suggestion = row.suggestedAdjustment, let accountId = row.accountId {
                snapshot.transactions.insert(
                    Transaction(
                        accountId: accountId,
                        amountMinor: suggestion.amountMinor,
                        type: suggestion.type,
                        category: suggestion.category,
                        note: suggestion.note,
                        occurredOn: IST.todayString()
                    ),
                    at: 0
                )
            }
        }
        if let change = request.floorChange {
            applyFloor(FloorWrite(newAmountMinor: change.newAmountMinor, reason: change.reason, date: IST.todayString()))
        }
        return preview
    }

    func applyFloor(_ write: FloorWrite) {
        let previous = snapshot.floor.currentFloorMinor ?? 0
        snapshot.floor.currentFloorMinor = write.newAmountMinor
        snapshot.settings.currentFloorMinor = write.newAmountMinor
        var history = snapshot.floor.history ?? []
        history.insert(
            FloorHistoryItem(date: write.date ?? IST.todayString(), previousAmountMinor: previous, newAmountMinor: write.newAmountMinor, reason: write.reason),
            at: 0
        )
        snapshot.floor.history = history
    }

    func affordability(amount: Int64) -> AffordabilityResult {
        let dash = dashboard()
        let sts = dash.safeToSpendMinor ?? 0
        let post = sts - amount
        let days = max(dash.paydayRunway?.daysRemaining ?? 1, 1)
        let currentPerDay = dash.paydayRunway?.perDayMinor ?? 0
        let newPerDay = post / Int64(days)
        let verdict: String
        if post < 0 { verdict = "breaks_floor" }
        else if post < sts / 4 { verdict = "tight" }
        else { verdict = "safe" }
        return AffordabilityResult(
            amountMinor: amount,
            safeToSpendMinor: sts,
            postPurchaseSafeToSpendMinor: post,
            breaksFloor: post < 0,
            daysRemaining: days,
            currentPerDayMinor: currentPerDay,
            newPerDayMinor: newPerDay,
            verdict: verdict
        )
    }

    func closeDeposit(_ id: String, creditAccountId: String?) {
        guard let idx = snapshot.deposits.firstIndex(where: { $0.id == id }) else { return }
        var deposit = snapshot.deposits[idx]
        if deposit.isClosed { return }
        let value = deposit.accruedValueMinor ?? deposit.principalMinor ?? 0
        deposit.status = "closed"
        deposit.closedOn = IST.todayString()
        deposit.closedValueMinor = value
        snapshot.deposits[idx] = deposit
        guard let accountId = creditAccountId, !accountId.isEmpty, value != 0 else { return }
        var principal = deposit.principalMinor ?? 0
        if deposit.depositType == .rd, principal <= 0 {
            principal = (deposit.monthlyInstallmentMinor ?? 0) * 12
        }
        if principal < 0 { principal = 0 }
        if principal > value { principal = value }
        let interest = value - principal
        if principal > 0 {
            _ = applyTransaction(TransactionWrite(
                accountId: accountId,
                amountMinor: principal,
                type: "transfer",
                category: "Deposit principal",
                note: "\(deposit.institution ?? "Deposit") \(deposit.depositType.label) closed",
                occurredOn: IST.todayString(),
                clientId: "deposit-close-\(deposit.id)"
            ))
        }
        if interest > 0 {
            _ = applyTransaction(TransactionWrite(
                accountId: accountId,
                amountMinor: interest,
                type: "income",
                category: "Deposit interest",
                note: "\(deposit.institution ?? "Deposit") interest",
                occurredOn: IST.todayString(),
                clientId: "deposit-interest-\(deposit.id)"
            ))
        }
    }

    func applyTransaction(_ write: TransactionWrite, existingId: String? = nil) -> Transaction {
        let signed: Int64
        switch TransactionType(rawValue: write.type) ?? .expense {
        case .expense: signed = -abs(write.amountMinor)
        case .income: signed = abs(write.amountMinor)
        default: signed = write.amountMinor
        }
        if let existingId, let idx = snapshot.transactions.firstIndex(where: { $0.id == existingId }) {
            reverseBalance(snapshot.transactions[idx])
            snapshot.transactions[idx].accountId = write.accountId
            snapshot.transactions[idx].amountMinor = signed
            snapshot.transactions[idx].type = write.type
            snapshot.transactions[idx].category = write.category
            snapshot.transactions[idx].note = write.note
            snapshot.transactions[idx].occurredOn = write.occurredOn
            applyBalance(snapshot.transactions[idx])
            return snapshot.transactions[idx]
        }
        let txn = Transaction(
            accountId: write.accountId,
            amountMinor: signed,
            type: write.type,
            category: write.category,
            note: write.note,
            occurredOn: write.occurredOn
        )
        snapshot.transactions.insert(txn, at: 0)
        applyBalance(txn)
        return txn
    }

    func deleteTransaction(id: String) {
        if let idx = snapshot.transactions.firstIndex(where: { $0.id == id }) {
            reverseBalance(snapshot.transactions[idx])
            snapshot.transactions.remove(at: idx)
        }
    }

    private func applyBalance(_ txn: Transaction) {
        guard let id = txn.accountId, let idx = snapshot.accounts.firstIndex(where: { $0.id == id }) else { return }
        snapshot.accounts[idx].balanceMinor = (snapshot.accounts[idx].balanceMinor ?? 0) + txn.signedAmount
    }

    private func reverseBalance(_ txn: Transaction) {
        guard let id = txn.accountId, let idx = snapshot.accounts.firstIndex(where: { $0.id == id }) else { return }
        snapshot.accounts[idx].balanceMinor = (snapshot.accounts[idx].balanceMinor ?? 0) - txn.signedAmount
    }

    private func paydayRunway(paydayDay: Int, safeToSpend: Int64) -> PaydayRunway {
        let cal = IST.calendar
        let now = Date()
        let comps = cal.dateComponents([.year, .month, .day], from: now)
        let year = comps.year ?? 2026
        let month = comps.month ?? 12
        let day = comps.day ?? 1
        let last = IST.daysInMonth(year: year, month: month)
        let clamped = min(max(paydayDay, 1), last)
        var next = cal.date(from: DateComponents(year: year, month: month, day: clamped)) ?? now
        if day >= clamped {
            next = cal.date(byAdding: .month, value: 1, to: next) ?? next
        }
        let days = max(cal.dateComponents([.day], from: cal.startOfDay(for: now), to: next).day ?? 1, 1)
        return PaydayRunway(
            daysRemaining: days,
            perDayMinor: safeToSpend / Int64(days),
            nextPayday: IST.dateString(from: next)
        )
    }
}
