import Foundation

enum APIError: LocalizedError {
    case invalidURL
    case unauthorized
    case http(Int, String)
    case decoding(String)
    case transport(String)

    var errorDescription: String? {
        switch self {
        case .invalidURL: return "The backend URL is invalid."
        case .unauthorized: return "The API token was rejected."
        case .http(let code, let body): return "Server error \(code): \(body)"
        case .decoding(let message): return "Could not read the server response. \(message)"
        case .transport(let message): return message
        }
    }
}

struct APIClient {
    var baseURL: URL
    var token: String
    var session: URLSession = {
        let config = URLSessionConfiguration.ephemeral
        config.timeoutIntervalForRequest = 20
        config.timeoutIntervalForResource = 30
        config.waitsForConnectivity = false
        return URLSession(configuration: config)
    }()

    private var decoder: JSONDecoder {
        let d = JSONDecoder()
        d.keyDecodingStrategy = .convertFromSnakeCase
        return d
    }

    private var encoder: JSONEncoder {
        let e = JSONEncoder()
        e.keyEncodingStrategy = .convertToSnakeCase
        return e
    }

    func health() async throws {
        _ = try await raw(method: "GET", path: "/healthz", authorized: false)
    }

    func ready() async throws {
        _ = try await raw(method: "GET", path: "/readyz", authorized: false)
    }

    func dashboardAuthorized() async throws -> Dashboard {
        try await get("/v1/dashboard")
    }

    func dashboard() async throws -> Dashboard {
        try await get("/v1/dashboard")
    }

    func accounts() async throws -> [Account] {
        try await list("/v1/accounts")
    }

    func createAccount(_ body: AccountWrite) async throws -> Account {
        try await send("POST", "/v1/accounts", body: body)
    }

    func updateAccount(id: String, _ body: AccountWrite) async throws -> Account {
        try await send("PATCH", "/v1/accounts/\(id)", body: body)
    }

    func deleteAccount(id: String) async throws {
        try await sendEmpty("DELETE", "/v1/accounts/\(id)")
    }

    func transactions(month: String?, accountId: String?, category: String?, type: String?) async throws -> [Transaction] {
        var query: [String: String] = [:]
        if let month, !month.isEmpty { query["month"] = month }
        if let accountId, !accountId.isEmpty { query["account_id"] = accountId }
        if let category, !category.isEmpty { query["category"] = category }
        if let type, !type.isEmpty { query["type"] = type }
        return try await list("/v1/transactions", query: query)
    }

    func createTransaction(_ body: TransactionWrite) async throws -> Transaction {
        try await send("POST", "/v1/transactions", body: body)
    }

    func updateTransaction(id: String, _ body: TransactionWrite) async throws -> Transaction {
        try await send("PATCH", "/v1/transactions/\(id)", body: body)
    }

    func deleteTransaction(id: String) async throws {
        try await sendEmpty("DELETE", "/v1/transactions/\(id)")
    }

    func previewCheckin(_ body: CheckinRequest) async throws -> CheckinPreview {
        try await send("POST", "/v1/checkins/preview", body: body)
    }

    func commitCheckin(_ body: CheckinRequest) async throws {
        try await sendEmpty("POST", "/v1/checkins", body: body)
    }

    func floor() async throws -> FloorState {
        try await get("/v1/floor")
    }

    func updateFloor(_ body: FloorWrite) async throws -> FloorState {
        try await sendEmpty("POST", "/v1/floor", body: body)
        return try await floor()
    }

    func affordability(_ body: AffordabilityRequest) async throws -> AffordabilityResult {
        try await send("POST", "/v1/affordability-check", body: body)
    }

    func commitments(month: String?) async throws -> [Commitment] {
        var query: [String: String] = [:]
        if let month { query["month"] = month }
        return try await list("/v1/commitments", query: query)
    }

    func createCommitment(_ body: CommitmentWrite) async throws -> Commitment {
        try await send("POST", "/v1/commitments", body: body)
    }

    func updateCommitment(id: String, _ body: CommitmentWrite) async throws -> Commitment {
        try await send("PATCH", "/v1/commitments/\(id)", body: body)
    }

    func deleteCommitment(id: String) async throws {
        try await sendEmpty("DELETE", "/v1/commitments/\(id)")
    }

    func payCommitment(id: String, month: String) async throws {
        try await sendEmpty("POST", "/v1/commitments/\(id)/pay", body: PayCommitmentRequest(month: month))
    }

    func savingsGoals() async throws -> [SavingsGoal] {
        try await list("/v1/savings-goals")
    }

    func createSavingsGoal(_ body: SavingsGoalWrite) async throws -> SavingsGoal {
        try await send("POST", "/v1/savings-goals", body: body)
    }

    func updateSavingsGoal(id: String, _ body: SavingsGoalWrite) async throws -> SavingsGoal {
        try await send("PATCH", "/v1/savings-goals/\(id)", body: body)
    }

    func contributeSavingsGoal(id: String, amountMinor: Int64) async throws -> SavingsGoal {
        struct Body: Codable { var amountMinor: Int64 }
        return try await send("POST", "/v1/savings-goals/\(id)/contribute", body: Body(amountMinor: amountMinor))
    }

    func deleteSavingsGoal(id: String) async throws {
        try await sendEmpty("DELETE", "/v1/savings-goals/\(id)")
    }

    func deposits() async throws -> [Deposit] {
        try await list("/v1/deposits")
    }

    func createDeposit(_ body: DepositWrite) async throws -> Deposit {
        try await send("POST", "/v1/deposits", body: body)
    }

    func updateDeposit(id: String, _ body: DepositWrite) async throws -> Deposit {
        try await send("PATCH", "/v1/deposits/\(id)", body: body)
    }

    func closeDeposit(id: String, closedValueMinor: Int64?, creditAccountId: String?) async throws -> Deposit {
        struct Body: Codable {
            var closedValueMinor: Int64?
            var creditAccountId: String?
        }
        return try await send("POST", "/v1/deposits/\(id)/close", body: Body(closedValueMinor: closedValueMinor, creditAccountId: creditAccountId))
    }

    func deleteDeposit(id: String) async throws {
        try await sendEmpty("DELETE", "/v1/deposits/\(id)")
    }

    func holdings() async throws -> [Holding] {
        try await list("/v1/holdings")
    }

    func createHolding(_ body: HoldingWrite) async throws -> Holding {
        try await send("POST", "/v1/holdings", body: body)
    }

    func updateHolding(id: String, _ body: HoldingWrite) async throws -> Holding {
        try await send("PATCH", "/v1/holdings/\(id)", body: body)
    }

    func deleteHolding(id: String) async throws {
        try await sendEmpty("DELETE", "/v1/holdings/\(id)")
    }

    func fxRates() async throws -> FXRate {
        try await get("/v1/fx-rates")
    }

    func updateFXRates(_ body: FXRate) async throws -> FXRate {
        try await send("PUT", "/v1/fx-rates", body: body)
    }

    func netWorth() async throws -> NetWorth {
        try await get("/v1/net-worth")
    }

    func settings() async throws -> AppSettingsPayload {
        try await get("/v1/settings")
    }

    func updateSettings(_ body: AppSettingsPayload) async throws -> AppSettingsPayload {
        try await send("PATCH", "/v1/settings", body: body)
    }

    func seed() async throws {
        try await sendEmpty("POST", "/v1/dev/seed")
    }

    func brokerStatus() async throws -> BrokerStatusResponse {
        try await get("/v1/brokers")
    }

    func saveZerodhaCredentials(apiKey: String, apiSecret: String) async throws -> ZerodhaStatus {
        try await send("PUT", "/v1/brokers/zerodha/credentials", body: ZerodhaCredentialsRequest(apiKey: apiKey, apiSecret: apiSecret))
    }

    func zerodhaLoginURL() async throws -> LoginURLResponse {
        try await get("/v1/brokers/zerodha/login-url")
    }

    func zerodhaCallback(requestToken: String?, accessToken: String?) async throws -> ZerodhaStatus {
        try await send("POST", "/v1/brokers/zerodha/callback", body: ZerodhaCallbackRequest(requestToken: requestToken, accessToken: accessToken))
    }

    func syncZerodha() async throws -> BrokerSyncResult {
        try await send("POST", "/v1/brokers/zerodha/sync", body: EmptyBody())
    }

    func saveIndmoneyToken(_ token: String) async throws -> IndmoneyStatus {
        try await send("PUT", "/v1/brokers/indmoney/credentials", body: IndmoneyCredentialsRequest(accessToken: token))
    }

    func syncIndmoney() async throws -> BrokerSyncResult {
        try await send("POST", "/v1/brokers/indmoney/sync", body: EmptyBody())
    }

    func importVested(csv: String, commit: Bool) async throws -> BrokerSyncResult {
        struct Wrap: Codable { var result: BrokerSyncResult? }
        let wrap: Wrap = try await send("POST", "/v1/brokers/vested/import", body: VestedImportRequest(csv: csv, commit: commit))
        return wrap.result ?? BrokerSyncResult()
    }

    func refreshMarket() async throws -> MarketRefreshResult {
        try await send("POST", "/v1/market/refresh", body: EmptyBody())
    }

    func previewCSV(_ csv: String, accountId: String?) async throws -> CSVPreviewResponse {
        try await send("POST", "/v1/imports/csv/preview", body: CSVImportRequest(csv: csv, accountId: accountId))
    }

    func commitCSV(_ csv: String, accountId: String?) async throws -> CSVCommitResponse {
        try await send("POST", "/v1/imports/csv/commit", body: CSVImportRequest(csv: csv, accountId: accountId))
    }

    func parseAlert(_ text: String, accountId: String?, commit: Bool) async throws -> AlertResult {
        try await send("POST", "/v1/imports/email-alert", body: AlertRequest(text: text, accountId: accountId, commit: commit))
    }

    func portfolioBreakdown() async throws -> PortfolioBreakdown {
        try await get("/v1/portfolio/breakdown")
    }

    private func list<T: Decodable>(_ path: String, query: [String: String] = [:]) async throws -> [T] {
        let data = try await raw(method: "GET", path: path, query: query)
        do {
            return try decoder.decode(ListResponse<T>.self, from: data).items
        } catch {
            throw APIError.decoding(error.localizedDescription)
        }
    }

    private func get<T: Decodable>(_ path: String, query: [String: String] = [:]) async throws -> T {
        let data = try await raw(method: "GET", path: path, query: query)
        return try decode(data)
    }

    private func send<Body: Encodable, T: Decodable>(_ method: String, _ path: String, body: Body) async throws -> T {
        let payload = try encoder.encode(body)
        let data = try await raw(method: method, path: path, body: payload)
        if data.isEmpty, T.self == EmptyJSON.self {
            return EmptyJSON() as! T
        }
        if data.isEmpty {
            return try decode(Data("{}".utf8))
        }
        return try decode(data)
    }

    private func sendEmpty(_ method: String, _ path: String) async throws {
        _ = try await raw(method: method, path: path)
    }

    private func sendEmpty<Body: Encodable>(_ method: String, _ path: String, body: Body) async throws {
        let payload = try encoder.encode(body)
        _ = try await raw(method: method, path: path, body: payload)
    }

    private func decode<T: Decodable>(_ data: Data) throws -> T {
        do {
            return try decoder.decode(T.self, from: data)
        } catch {
            throw APIError.decoding(error.localizedDescription)
        }
    }

    private func raw(
        method: String,
        path: String,
        query: [String: String] = [:],
        body: Data? = nil,
        authorized: Bool = true
    ) async throws -> Data {
        guard var components = URLComponents(url: baseURL, resolvingAgainstBaseURL: false) else {
            throw APIError.invalidURL
        }
        let basePath = components.path.trimmingCharacters(in: CharacterSet(charactersIn: "/"))
        let joined = ([basePath] + path.split(separator: "/").map(String.init)).filter { !$0.isEmpty }.joined(separator: "/")
        components.path = "/" + joined
        if !query.isEmpty {
            components.queryItems = query.map { URLQueryItem(name: $0.key, value: $0.value) }
        }
        guard let url = components.url else { throw APIError.invalidURL }

        var request = URLRequest(url: url)
        request.httpMethod = method
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        if authorized, !token.isEmpty {
            request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        if let body {
            request.httpBody = body
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        }

        do {
            let (data, response) = try await session.data(for: request)
            guard let http = response as? HTTPURLResponse else {
                throw APIError.transport("Unexpected response from the server.")
            }
            if http.statusCode == 401 { throw APIError.unauthorized }
            guard (200..<300).contains(http.statusCode) else {
                let text = String(data: data, encoding: .utf8) ?? ""
                throw APIError.http(http.statusCode, text)
            }
            return data
        } catch let error as APIError {
            throw error
        } catch {
            throw APIError.transport(error.localizedDescription)
        }
    }
}

private struct EmptyJSON: Codable {}
private struct EmptyBody: Codable {}
