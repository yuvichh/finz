import Foundation

enum AccountType: String, Codable, CaseIterable, Identifiable {
    case bank, cash, creditCard = "credit_card", brokerage
    var id: String { rawValue }
    var label: String {
        switch self {
        case .bank: return "Bank"
        case .cash: return "Cash"
        case .creditCard: return "Credit card"
        case .brokerage: return "Brokerage"
        }
    }
}

enum TransactionType: String, Codable, CaseIterable, Identifiable {
    case expense, income, transfer, adjustment
    var id: String { rawValue }
    var label: String {
        switch self {
        case .adjustment: return "Correction"
        default: return rawValue.capitalized
        }
    }
}

enum CommitmentKind: String, Codable, CaseIterable, Identifiable {
    case bill, emi
    var id: String { rawValue }
    var label: String { self == .emi ? "EMI" : "Bill" }
}

enum DepositType: String, Codable, CaseIterable, Identifiable {
    case fd, rd
    var id: String { rawValue }
    var label: String { rawValue.uppercased() }
}

enum Broker: String, Codable, CaseIterable, Identifiable {
    case zerodha, indmoney, vested, manual
    var id: String { rawValue }
    var label: String {
        switch self {
        case .zerodha: return "Zerodha"
        case .indmoney: return "INDmoney"
        case .vested: return "Vested"
        case .manual: return "Manual"
        }
    }
}

enum Market: String, Codable, CaseIterable, Identifiable {
    case india = "IN"
    case us = "US"
    var id: String { rawValue }
}

enum AffordabilityVerdict: String, Codable {
    case safe, tight
    case breaksFloor = "breaks_floor"
}

struct ListResponse<T: Decodable>: Decodable {
    let items: [T]

    init(items: [T]) { self.items = items }

    init(from decoder: Decoder) throws {
        if let array = try? decoder.singleValueContainer().decode([T].self) {
            items = array
            return
        }
        let container = try decoder.container(keyedBy: CodingKeys.self)
        items = try container.decodeIfPresent([T].self, forKey: .items) ?? []
    }

    private enum CodingKeys: String, CodingKey { case items }
}

struct Dashboard: Codable, Equatable {
    var asOf: String?
    var timezone: String?
    var safeToSpendMinor: Int64?
    var currentFloorMinor: Int64?
    var liquidIncludedMinor: Int64?
    var paydayDay: Int?
    var paydayRunway: PaydayRunway?
    var monthSpend: MonthSpend?
    var upcomingDues: [UpcomingDue]?
    var recentTransactions: [Transaction]?
}

struct PaydayRunway: Codable, Equatable {
    var daysRemaining: Int?
    var perDayMinor: Int64?
    var nextPayday: String?
}

struct MonthSpend: Codable, Equatable {
    var month: String?
    var incomeMinor: Int64?
    var expenseMinor: Int64?
    var netMinor: Int64?
}

struct UpcomingDue: Codable, Equatable, Identifiable {
    var id: String
    var name: String?
    var kind: String?
    var amountMinor: Int64?
    var dueDay: Int?
    var paid: Bool?
    var paidThisMonth: Bool?

    init(id: String, name: String? = nil, kind: String? = nil, amountMinor: Int64? = nil, dueDay: Int? = nil, paid: Bool? = nil) {
        self.id = id
        self.name = name
        self.kind = kind
        self.amountMinor = amountMinor
        self.dueDay = dueDay
        self.paid = paid
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = (try? c.decodeIfPresent(String.self, forKey: .id)) ?? UUID().uuidString
        name = try? c.decodeIfPresent(String.self, forKey: .name)
        kind = try? c.decodeIfPresent(String.self, forKey: .kind)
        amountMinor = try? c.decodeIfPresent(Int64.self, forKey: .amountMinor)
        dueDay = try? c.decodeIfPresent(Int.self, forKey: .dueDay)
        paid = try? c.decodeIfPresent(Bool.self, forKey: .paid)
        paidThisMonth = try? c.decodeIfPresent(Bool.self, forKey: .paidThisMonth)
        if paid == nil { paid = paidThisMonth }
    }
}

struct Account: Codable, Equatable, Identifiable, Hashable {
    var id: String
    var name: String?
    var type: String?
    var institution: String?
    var currency: String?
    var balanceMinor: Int64?
    var includeInSafeToSpend: Bool?
    var statementDay: Int?
    var dueDay: Int?
    var notes: String?

    var displayName: String { name ?? "Account" }
    var accountType: AccountType { AccountType(rawValue: type ?? "") ?? .bank }
    var isINR: Bool { (currency ?? "INR").uppercased() != "USD" }

    init(
        id: String = UUID().uuidString,
        name: String? = nil,
        type: String? = "bank",
        institution: String? = nil,
        currency: String? = "INR",
        balanceMinor: Int64? = 0,
        includeInSafeToSpend: Bool? = true,
        statementDay: Int? = nil,
        dueDay: Int? = nil,
        notes: String? = nil
    ) {
        self.id = id
        self.name = name
        self.type = type
        self.institution = institution
        self.currency = currency
        self.balanceMinor = balanceMinor
        self.includeInSafeToSpend = includeInSafeToSpend
        self.statementDay = statementDay
        self.dueDay = dueDay
        self.notes = notes
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = (try? c.decodeIfPresent(String.self, forKey: .id)) ?? UUID().uuidString
        name = try? c.decodeIfPresent(String.self, forKey: .name)
        type = try? c.decodeIfPresent(String.self, forKey: .type)
        institution = try? c.decodeIfPresent(String.self, forKey: .institution)
        currency = try? c.decodeIfPresent(String.self, forKey: .currency)
        balanceMinor = try? c.decodeIfPresent(Int64.self, forKey: .balanceMinor)
        includeInSafeToSpend = try? c.decodeIfPresent(Bool.self, forKey: .includeInSafeToSpend)
        statementDay = try? c.decodeIfPresent(Int.self, forKey: .statementDay)
        dueDay = try? c.decodeIfPresent(Int.self, forKey: .dueDay)
        notes = try? c.decodeIfPresent(String.self, forKey: .notes)
    }
}

struct AccountWrite: Codable {
    var name: String
    var type: String
    var institution: String?
    var currency: String
    var balanceMinor: Int64
    var includeInSafeToSpend: Bool
    var statementDay: Int?
    var dueDay: Int?
    var notes: String?
}

struct Transaction: Codable, Equatable, Identifiable, Hashable {
    var id: String
    var accountId: String?
    var amountMinor: Int64?
    var type: String?
    var category: String?
    var note: String?
    var occurredOn: String?
    var createdAt: String?
    var updatedAt: String?

    var txnType: TransactionType { TransactionType(rawValue: type ?? "") ?? .expense }
    var signedAmount: Int64 {
        let raw = amountMinor ?? 0
        switch txnType {
        case .expense:
            return raw > 0 ? -raw : raw
        case .income:
            return raw < 0 ? -raw : raw
        default:
            return raw
        }
    }

    init(
        id: String = UUID().uuidString,
        accountId: String? = nil,
        amountMinor: Int64? = 0,
        type: String? = "expense",
        category: String? = nil,
        note: String? = nil,
        occurredOn: String? = nil,
        createdAt: String? = nil,
        updatedAt: String? = nil
    ) {
        self.id = id
        self.accountId = accountId
        self.amountMinor = amountMinor
        self.type = type
        self.category = category
        self.note = note
        self.occurredOn = occurredOn
        self.createdAt = createdAt
        self.updatedAt = updatedAt
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = (try? c.decodeIfPresent(String.self, forKey: .id)) ?? UUID().uuidString
        accountId = try? c.decodeIfPresent(String.self, forKey: .accountId)
        amountMinor = try? c.decodeIfPresent(Int64.self, forKey: .amountMinor)
        type = try? c.decodeIfPresent(String.self, forKey: .type)
        category = try? c.decodeIfPresent(String.self, forKey: .category)
        note = try? c.decodeIfPresent(String.self, forKey: .note)
        occurredOn = try? c.decodeIfPresent(String.self, forKey: .occurredOn)
        createdAt = try? c.decodeIfPresent(String.self, forKey: .createdAt)
        updatedAt = try? c.decodeIfPresent(String.self, forKey: .updatedAt)
    }
}

struct TransactionWrite: Codable {
    var accountId: String
    var amountMinor: Int64
    var type: String
    var category: String?
    var note: String?
    var occurredOn: String
    var clientId: String?
}

struct FloorState: Codable, Equatable {
    var currentFloorMinor: Int64?
    var history: [FloorHistoryItem]?
}

struct FloorHistoryItem: Codable, Equatable, Identifiable {
    var id: String
    var date: String?
    var previousAmountMinor: Int64?
    var newAmountMinor: Int64?
    var reason: String?

    init(id: String = UUID().uuidString, date: String? = nil, previousAmountMinor: Int64? = nil, newAmountMinor: Int64? = nil, reason: String? = nil) {
        self.id = id
        self.date = date
        self.previousAmountMinor = previousAmountMinor
        self.newAmountMinor = newAmountMinor
        self.reason = reason
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = (try? c.decodeIfPresent(String.self, forKey: .id)) ?? UUID().uuidString
        date = try? c.decodeIfPresent(String.self, forKey: .date)
        previousAmountMinor = try? c.decodeIfPresent(Int64.self, forKey: .previousAmountMinor)
        newAmountMinor = try? c.decodeIfPresent(Int64.self, forKey: .newAmountMinor)
        reason = try? c.decodeIfPresent(String.self, forKey: .reason)
    }
}

struct FloorWrite: Codable {
    var newAmountMinor: Int64
    var reason: String
    var date: String?
}

struct CheckinBalance: Codable {
    var accountId: String
    var reportedBalanceMinor: Int64
}

struct FloorChange: Codable, Equatable {
    var newAmountMinor: Int64
    var reason: String
}

struct CheckinRequest: Codable {
    var balances: [CheckinBalance]
    var floorChange: FloorChange?
}

struct CheckinPreview: Codable, Equatable {
    var accounts: [CheckinAccountPreview]?
    var totalUnaccountedMinor: Int64?
    var floorChange: FloorChange?
}

struct CheckinAccountPreview: Codable, Equatable, Identifiable {
    var accountId: String?
    var accountName: String?
    var previousBalanceMinor: Int64?
    var reportedBalanceMinor: Int64?
    var dropMinor: Int64?
    var loggedSpendMinor: Int64?
    var loggedIncomeMinor: Int64?
    var unaccountedMinor: Int64?
    var suggestedAdjustment: SuggestedAdjustment?

    var id: String { accountId ?? accountName ?? UUID().uuidString }
}

struct SuggestedAdjustment: Codable, Equatable {
    var amountMinor: Int64?
    var type: String?
    var category: String?
    var note: String?
}

struct AffordabilityRequest: Codable {
    var amountMinor: Int64
    var accountId: String?
}

struct AffordabilityResult: Codable, Equatable {
    var amountMinor: Int64?
    var safeToSpendMinor: Int64?
    var postPurchaseSafeToSpendMinor: Int64?
    var breaksFloor: Bool?
    var daysRemaining: Int?
    var currentPerDayMinor: Int64?
    var newPerDayMinor: Int64?
    var verdict: String?

    var parsedVerdict: AffordabilityVerdict {
        AffordabilityVerdict(rawValue: verdict ?? "") ?? ((breaksFloor ?? false) ? .breaksFloor : .safe)
    }
}

struct Commitment: Codable, Equatable, Identifiable, Hashable {
    var id: String
    var name: String?
    var kind: String?
    var amountMinor: Int64?
    var dueDay: Int?
    var remainingInstallments: Int?
    var accountId: String?
    var category: String?
    var active: Bool?
    var paidThisMonth: Bool?
    var paid: Bool?

    var commitmentKind: CommitmentKind { CommitmentKind(rawValue: kind ?? "") ?? .bill }
    var isPaidThisMonth: Bool { paidThisMonth ?? paid ?? false }

    init(
        id: String = UUID().uuidString,
        name: String? = nil,
        kind: String? = "bill",
        amountMinor: Int64? = 0,
        dueDay: Int? = 1,
        remainingInstallments: Int? = nil,
        accountId: String? = nil,
        category: String? = nil,
        active: Bool? = true,
        paidThisMonth: Bool? = false,
        paid: Bool? = nil
    ) {
        self.id = id
        self.name = name
        self.kind = kind
        self.amountMinor = amountMinor
        self.dueDay = dueDay
        self.remainingInstallments = remainingInstallments
        self.accountId = accountId
        self.category = category
        self.active = active
        self.paidThisMonth = paidThisMonth
        self.paid = paid
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = (try? c.decodeIfPresent(String.self, forKey: .id)) ?? UUID().uuidString
        name = try? c.decodeIfPresent(String.self, forKey: .name)
        kind = try? c.decodeIfPresent(String.self, forKey: .kind)
        amountMinor = try? c.decodeIfPresent(Int64.self, forKey: .amountMinor)
        dueDay = try? c.decodeIfPresent(Int.self, forKey: .dueDay)
        remainingInstallments = try? c.decodeIfPresent(Int.self, forKey: .remainingInstallments)
        accountId = try? c.decodeIfPresent(String.self, forKey: .accountId)
        category = try? c.decodeIfPresent(String.self, forKey: .category)
        active = try? c.decodeIfPresent(Bool.self, forKey: .active)
        paidThisMonth = try? c.decodeIfPresent(Bool.self, forKey: .paidThisMonth)
        paid = try? c.decodeIfPresent(Bool.self, forKey: .paid)
        if paidThisMonth == nil { paidThisMonth = paid }
    }

    private enum CodingKeys: String, CodingKey {
        case id, name, kind, amountMinor, dueDay, remainingInstallments, accountId, category, active, paidThisMonth, paid
    }
}

struct CommitmentWrite: Codable {
    var name: String
    var kind: String
    var amountMinor: Int64
    var dueDay: Int
    var remainingInstallments: Int?
    var accountId: String?
    var category: String?
    var active: Bool
}

struct PayCommitmentRequest: Codable {
    var month: String
}

struct SavingsGoal: Codable, Equatable, Identifiable, Hashable {
    var id: String
    var name: String?
    var targetAmountMinor: Int64?
    var currentSavedMinor: Int64?
    var targetDate: String?
    var monthlyContributionMinor: Int64?

    var progress: Double {
        let target = Double(targetAmountMinor ?? 0)
        guard target > 0 else { return 0 }
        return min(1, Double(currentSavedMinor ?? 0) / target)
    }

    init(
        id: String = UUID().uuidString,
        name: String? = nil,
        targetAmountMinor: Int64? = 0,
        currentSavedMinor: Int64? = 0,
        targetDate: String? = nil,
        monthlyContributionMinor: Int64? = 0
    ) {
        self.id = id
        self.name = name
        self.targetAmountMinor = targetAmountMinor
        self.currentSavedMinor = currentSavedMinor
        self.targetDate = targetDate
        self.monthlyContributionMinor = monthlyContributionMinor
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = (try? c.decodeIfPresent(String.self, forKey: .id)) ?? UUID().uuidString
        name = try? c.decodeIfPresent(String.self, forKey: .name)
        targetAmountMinor = try? c.decodeIfPresent(Int64.self, forKey: .targetAmountMinor)
        currentSavedMinor = try? c.decodeIfPresent(Int64.self, forKey: .currentSavedMinor)
        targetDate = try? c.decodeIfPresent(String.self, forKey: .targetDate)
        monthlyContributionMinor = try? c.decodeIfPresent(Int64.self, forKey: .monthlyContributionMinor)
    }
}

struct SavingsGoalWrite: Codable {
    var name: String
    var targetAmountMinor: Int64
    var currentSavedMinor: Int64
    var targetDate: String?
    var monthlyContributionMinor: Int64
}

struct Deposit: Codable, Equatable, Identifiable, Hashable {
    var id: String
    var institution: String?
    var type: String?
    var principalMinor: Int64?
    var monthlyInstallmentMinor: Int64?
    var annualRateBps: Int?
    var compoundingPerYear: Int?
    var startDate: String?
    var maturityDate: String?
    var accruedValueMinor: Int64?
    var maturityValueMinor: Int64?
    var currency: String?
    var status: String?
    var closedOn: String?
    var closedValueMinor: Int64?

    var depositType: DepositType { DepositType(rawValue: type ?? "") ?? .fd }
    var isClosed: Bool { status == "closed" }

    init(
        id: String = UUID().uuidString,
        institution: String? = nil,
        type: String? = "fd",
        principalMinor: Int64? = 0,
        monthlyInstallmentMinor: Int64? = nil,
        annualRateBps: Int? = 0,
        compoundingPerYear: Int? = 4,
        startDate: String? = nil,
        maturityDate: String? = nil,
        accruedValueMinor: Int64? = nil,
        maturityValueMinor: Int64? = nil,
        currency: String? = "INR",
        status: String? = "open",
        closedOn: String? = nil,
        closedValueMinor: Int64? = nil
    ) {
        self.id = id
        self.institution = institution
        self.type = type
        self.principalMinor = principalMinor
        self.monthlyInstallmentMinor = monthlyInstallmentMinor
        self.annualRateBps = annualRateBps
        self.compoundingPerYear = compoundingPerYear
        self.startDate = startDate
        self.maturityDate = maturityDate
        self.accruedValueMinor = accruedValueMinor
        self.maturityValueMinor = maturityValueMinor
        self.currency = currency
        self.status = status
        self.closedOn = closedOn
        self.closedValueMinor = closedValueMinor
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = (try? c.decodeIfPresent(String.self, forKey: .id)) ?? UUID().uuidString
        institution = try? c.decodeIfPresent(String.self, forKey: .institution)
        type = try? c.decodeIfPresent(String.self, forKey: .type)
        principalMinor = try? c.decodeIfPresent(Int64.self, forKey: .principalMinor)
        monthlyInstallmentMinor = try? c.decodeIfPresent(Int64.self, forKey: .monthlyInstallmentMinor)
        annualRateBps = try? c.decodeIfPresent(Int.self, forKey: .annualRateBps)
        compoundingPerYear = try? c.decodeIfPresent(Int.self, forKey: .compoundingPerYear)
        startDate = try? c.decodeIfPresent(String.self, forKey: .startDate)
        maturityDate = try? c.decodeIfPresent(String.self, forKey: .maturityDate)
        accruedValueMinor = try? c.decodeIfPresent(Int64.self, forKey: .accruedValueMinor)
        maturityValueMinor = try? c.decodeIfPresent(Int64.self, forKey: .maturityValueMinor)
        currency = try? c.decodeIfPresent(String.self, forKey: .currency)
        status = try? c.decodeIfPresent(String.self, forKey: .status)
        closedOn = try? c.decodeIfPresent(String.self, forKey: .closedOn)
        closedValueMinor = try? c.decodeIfPresent(Int64.self, forKey: .closedValueMinor)
    }
}

struct DepositWrite: Codable {
    var institution: String
    var type: String
    var principalMinor: Int64
    var monthlyInstallmentMinor: Int64?
    var annualRateBps: Int
    var compoundingPerYear: Int
    var startDate: String
    var maturityDate: String
    var currency: String
}

struct Holding: Codable, Equatable, Identifiable, Hashable {
    var id: String
    var broker: String?
    var symbol: String?
    var market: String?
    var quantity: Double?
    var avgBuyPriceMinor: Int64?
    var currency: String?
    var latestPriceMinor: Int64?
    var marketValueMinor: Int64?
    var marketValueInrMinor: Int64?
    var costBasisMinor: Int64?
    var pnlMinor: Int64?
    var pnlInrMinor: Int64?

    var brokerKind: Broker { Broker(rawValue: broker ?? "") ?? .manual }

    init(
        id: String = UUID().uuidString,
        broker: String? = "manual",
        symbol: String? = nil,
        market: String? = "IN",
        quantity: Double? = 0,
        avgBuyPriceMinor: Int64? = 0,
        currency: String? = "INR",
        latestPriceMinor: Int64? = nil,
        marketValueMinor: Int64? = nil,
        marketValueInrMinor: Int64? = nil,
        costBasisMinor: Int64? = nil,
        pnlMinor: Int64? = nil,
        pnlInrMinor: Int64? = nil
    ) {
        self.id = id
        self.broker = broker
        self.symbol = symbol
        self.market = market
        self.quantity = quantity
        self.avgBuyPriceMinor = avgBuyPriceMinor
        self.currency = currency
        self.latestPriceMinor = latestPriceMinor
        self.marketValueMinor = marketValueMinor
        self.marketValueInrMinor = marketValueInrMinor
        self.costBasisMinor = costBasisMinor
        self.pnlMinor = pnlMinor
        self.pnlInrMinor = pnlInrMinor
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = (try? c.decodeIfPresent(String.self, forKey: .id)) ?? UUID().uuidString
        broker = try? c.decodeIfPresent(String.self, forKey: .broker)
        symbol = try? c.decodeIfPresent(String.self, forKey: .symbol)
        market = try? c.decodeIfPresent(String.self, forKey: .market)
        quantity = try? c.decodeIfPresent(Double.self, forKey: .quantity)
        avgBuyPriceMinor = try? c.decodeIfPresent(Int64.self, forKey: .avgBuyPriceMinor)
        currency = try? c.decodeIfPresent(String.self, forKey: .currency)
        latestPriceMinor = try? c.decodeIfPresent(Int64.self, forKey: .latestPriceMinor)
        marketValueMinor = try? c.decodeIfPresent(Int64.self, forKey: .marketValueMinor)
        marketValueInrMinor = try? c.decodeIfPresent(Int64.self, forKey: .marketValueInrMinor)
        costBasisMinor = try? c.decodeIfPresent(Int64.self, forKey: .costBasisMinor)
        pnlMinor = try? c.decodeIfPresent(Int64.self, forKey: .pnlMinor)
        pnlInrMinor = try? c.decodeIfPresent(Int64.self, forKey: .pnlInrMinor)
    }
}

struct HoldingWrite: Codable {
    var broker: String
    var symbol: String
    var market: String
    var quantity: Double
    var avgBuyPriceMinor: Int64
    var currency: String
    var latestPriceMinor: Int64?
}

struct FXRate: Codable, Equatable {
    var pair: String?
    var rateMicros: Int64?
    var asOf: String?
}

struct NetWorth: Codable, Equatable {
    var asOf: String?
    var fxUsdinrMicros: Int64?
    var banksMinor: Int64?
    var cashMinor: Int64?
    var depositsMinor: Int64?
    var indianStocksMinor: Int64?
    var usStocksInrMinor: Int64?
    var liabilitiesMinor: Int64?
    var totalAssetsMinor: Int64?
    var netWorthMinor: Int64?
}

struct AppSettingsPayload: Codable, Equatable {
    var paydayDay: Int?
    var timezone: String?
    var currentFloorMinor: Int64?
}

struct HealthResponse: Codable {
    var status: String?
}

struct BrokerStatusResponse: Codable, Equatable {
    var zerodha: ZerodhaStatus?
    var indmoney: IndmoneyStatus?
}

struct ZerodhaStatus: Codable, Equatable {
    var configured: Bool?
    var hasApiKey: Bool?
    var hasApiSecret: Bool?
    var hasAccessToken: Bool?
    var apiKeyHint: String?
}

struct IndmoneyStatus: Codable, Equatable {
    var configured: Bool?
    var hasToken: Bool?
}

struct LoginURLResponse: Codable {
    var loginUrl: String?
}

struct BrokerSyncResult: Codable {
    var broker: String?
    var holdingsUpserted: Int?
    var positionsSeen: Int?
    var cashMinor: Int64?
}

struct MarketRefreshResult: Codable {
    var updated: Int?
    var failed: Int?
    var offline: Bool?
    var usedCache: Bool?
}

struct CSVPreviewResponse: Codable {
    var format: String?
    var rows: [CSVPreviewRow]?
    var newCount: Int?
    var duplicateCount: Int?
    var skipped: Int?
}

struct CSVPreviewRow: Codable, Identifiable {
    var occurredOn: String?
    var amountMinor: Int64?
    var type: String?
    var category: String?
    var note: String?
    var fingerprint: String?
    var duplicate: Bool?
    var id: String { fingerprint ?? UUID().uuidString }
}

struct CSVCommitResponse: Codable {
    var skippedDupes: Int?
    var imported: [Transaction]?
}

struct AlertParse: Codable {
    var amountMinor: Int64?
    var direction: String?
    var merchant: String?
    var upiVpa: String?
    var occurredOn: String?
    var accountHint: String?
    var category: String?
    var note: String?
    var bank: String?
    var duplicate: Bool?
}

struct AlertResult: Codable {
    var parsed: AlertParse?
    var committed: Bool?
    var transaction: Transaction?
}

struct PortfolioBreakdown: Codable {
    var totalInrMinor: Int64?
    var totalUsdMinor: Int64?
    var pnlInrMinor: Int64?
    var pnlUsdMinor: Int64?
    var byBroker: [PortfolioBrokerGroup]?
}

struct PortfolioBrokerGroup: Codable, Identifiable {
    var broker: String?
    var valueInrMinor: Int64?
    var pnlInrMinor: Int64?
    var id: String { broker ?? UUID().uuidString }
}

struct CSVImportRequest: Codable {
    var csv: String
    var accountId: String?
}

struct AlertRequest: Codable {
    var text: String
    var accountId: String?
    var commit: Bool
}

struct VestedImportRequest: Codable {
    var csv: String
    var commit: Bool
}

struct ZerodhaCredentialsRequest: Codable {
    var apiKey: String
    var apiSecret: String
}

struct ZerodhaCallbackRequest: Codable {
    var requestToken: String?
    var accessToken: String?
}

struct IndmoneyCredentialsRequest: Codable {
    var accessToken: String
}

enum SpendCategory {
    static let expense = [
        "Food", "Groceries", "Transport", "Rent", "Utilities",
        "Shopping", "Health", "Entertainment", "EMI",
        "Miscellaneous / Unaccounted", "Other"
    ]
    static let income = [
        "Salary", "Deposit interest", "Other"
    ]
    static let all = expense + ["Transfer", "Salary", "Deposit interest"]
}
