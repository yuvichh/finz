import SwiftUI
import UIKit
import UniformTypeIdentifiers

struct BrokerConnectionsView: View {
    @EnvironmentObject private var store: FinzStore
    @State private var apiKey = ""
    @State private var apiSecret = ""
    @State private var requestToken = ""
    @State private var accessToken = ""
    @State private var indmoneyToken = ""
    @State private var loginURL: URL?
    @State private var showVestedImporter = false
    @State private var message = ""

    var body: some View {
        Form {
            Section {
                Text("These screens connect brokerage accounts for holdings. Finz does not link bank accounts. Bank and cash balances are entered or checked in by you.")
                    .font(.footnote)
                    .foregroundStyle(FinzTheme.secondaryText)
            }

            Section("Zerodha Kite Connect Personal") {
                LabeledContent("Status", value: store.brokerStatus?.zerodha?.hasAccessToken == true ? "Session ready" : (store.brokerStatus?.zerodha?.configured == true ? "Needs daily login" : "Not configured"))
                if let hint = store.brokerStatus?.zerodha?.apiKeyHint, !hint.isEmpty {
                    LabeledContent("API key", value: hint)
                }
                TextField("API key", text: $apiKey)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                SecureField("API secret", text: $apiSecret)
                Button("Save API key & secret") {
                    Task {
                        await store.saveZerodhaCredentials(apiKey: apiKey, apiSecret: apiSecret)
                        message = store.lastError ?? "Zerodha credentials saved."
                    }
                }
                Button("Open Kite login") {
                    Task {
                        if let raw = await store.zerodhaLoginURL(), let url = URL(string: raw) {
                            loginURL = url
                            await UIApplication.shared.open(url)
                        } else {
                            message = store.lastError ?? "Save the API key first."
                        }
                    }
                }
                TextField("Request token from redirect", text: $requestToken)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                SecureField("Or paste today's access token", text: $accessToken)
                Button("Save daily session") {
                    Task {
                        await store.submitZerodhaToken(
                            requestToken: requestToken.isEmpty ? nil : requestToken,
                            accessToken: accessToken.isEmpty ? nil : accessToken
                        )
                        message = store.lastError ?? "Zerodha session stored."
                    }
                }
                Button("Sync Now") {
                    Task {
                        await store.syncBroker("zerodha")
                        message = store.lastError ?? "Zerodha holdings synced."
                    }
                }
            }

            Section("INDmoney") {
                LabeledContent("Status", value: store.brokerStatus?.indmoney?.configured == true ? "Token saved" : "Not configured")
                SecureField("Access token", text: $indmoneyToken)
                Button("Save token") {
                    Task {
                        await store.saveIndmoneyToken(indmoneyToken)
                        message = store.lastError ?? "INDmoney token saved."
                    }
                }
                Button("Sync Now") {
                    Task {
                        await store.syncBroker("indmoney")
                        message = store.lastError ?? "INDmoney holdings synced."
                    }
                }
            }

            Section("Vested Finance") {
                Button("Import Vested holdings CSV") { showVestedImporter = true }
                Text("CSV columns: symbol, quantity, average price in USD.")
                    .font(.footnote)
                    .foregroundStyle(FinzTheme.secondaryText)
            }

            Section("Market") {
                Button("Refresh Quotes & FX") {
                    Task {
                        await store.refreshQuotesAndFX()
                        message = store.lastError ?? "Quotes and USD/INR refreshed."
                    }
                }
            }

            if !message.isEmpty {
                Section { Text(message).font(.footnote) }
            }
        }
        .navigationTitle("Brokers & Market")
        .fileImporter(isPresented: $showVestedImporter, allowedContentTypes: [.commaSeparatedText, .plainText, .data]) { result in
            switch result {
            case .success(let url):
                guard url.startAccessingSecurityScopedResource() else { return }
                defer { url.stopAccessingSecurityScopedResource() }
                if let csv = try? String(contentsOf: url, encoding: .utf8) {
                    Task {
                        await store.importVestedCSV(csv)
                        message = store.lastError ?? "Vested holdings imported."
                    }
                }
            case .failure(let error):
                message = error.localizedDescription
            }
        }
    }
}
