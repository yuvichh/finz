import AppIntents
import Foundation

struct QuickAddExpenseIntent: AppIntent {
    static var title: LocalizedStringResource = "Quick Add Expense"
    static var description = IntentDescription("Log an expense in Finz in a couple of seconds.")
    static var openAppWhenRun = false

    @Parameter(title: "Amount")
    var amount: Double

    @Parameter(title: "Category", default: "Food")
    var category: String

    @Parameter(title: "Note")
    var note: String?

    func perform() async throws -> some IntentResult & ProvidesDialog {
        let client = try IntentAPI.client()
        let accounts = try await client.accounts()
        guard let account = accounts.first(where: { $0.accountType == .bank || $0.accountType == .cash }) ?? accounts.first else {
            return .result(dialog: "No Finz account is available.")
        }
        let minor = Int64((amount * 100.0).rounded())
        _ = try await client.createTransaction(
            TransactionWrite(
                accountId: account.id,
                amountMinor: minor,
                type: "expense",
                category: category,
                note: note,
                occurredOn: IST.todayString()
            )
        )
        return .result(dialog: "Logged \(MoneyFormat.inr(minor: minor)) for \(category).")
    }
}

struct CheckSafeToSpendIntent: AppIntent {
    static var title: LocalizedStringResource = "Check Safe-to-Spend"
    static var description = IntentDescription("Read the current Safe-to-Spend amount from Finz.")
    static var openAppWhenRun = false

    func perform() async throws -> some IntentResult & ProvidesDialog {
        let client = try IntentAPI.client()
        let dash = try await client.dashboard()
        let amount = dash.safeToSpendMinor ?? 0
        return .result(dialog: "Safe to spend is \(MoneyFormat.inr(minor: amount)).")
    }
}

struct FinzShortcuts: AppShortcutsProvider {
    static var appShortcuts: [AppShortcut] {
        AppShortcut(
            intent: QuickAddExpenseIntent(),
            phrases: [
                "Log an expense in \(.applicationName)",
                "Quick add expense in \(.applicationName)"
            ],
            shortTitle: "Quick Add Expense",
            systemImageName: "plus.circle"
        )
        AppShortcut(
            intent: CheckSafeToSpendIntent(),
            phrases: [
                "Check Safe-to-Spend in \(.applicationName)",
                "What's safe to spend in \(.applicationName)"
            ],
            shortTitle: "Safe-to-Spend",
            systemImageName: "banknote"
        )
    }
}

enum IntentAPI {
    static func client() throws -> APIClient {
        let defaults = UserDefaults.standard
        let base = defaults.string(forKey: "finz.baseURL") ?? "http://127.0.0.1:8080"
        let token = KeychainStore.get(account: "apiToken") ?? ""
        guard let url = URL(string: base) else { throw APIError.invalidURL }
        if token.isEmpty { throw APIError.unauthorized }
        return APIClient(baseURL: url, token: token)
    }
}
