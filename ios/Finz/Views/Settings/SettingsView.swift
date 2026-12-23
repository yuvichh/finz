import SwiftUI

struct SettingsView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.colorScheme) private var scheme
    @State private var connectionResult = ""
    @State private var payday = 30
    @State private var fxRate = "83.50"
    @State private var showCSV = false
    @State private var showAlert = false

    var body: some View {
        Form {
            Section("Backend") {
                TextField("Base URL", text: $store.baseURLString)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .keyboardType(.URL)
                SecureField("Bearer API token", text: $store.apiToken)
                Toggle("Offline / mock preview", isOn: $store.forceMock)
                Text("Simulator default is http://127.0.0.1:8080. If the backend is unreachable, Finz falls back to mock data.")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
                Button("Save and reconnect") {
                    store.persistSettings()
                    Task { await store.bootstrap() }
                }
                Button("Test connection") {
                    Task { connectionResult = await store.testConnection() }
                }
                if !connectionResult.isEmpty {
                    Text(connectionResult).font(.footnote)
                }
                Button("Seed demo data on backend") {
                    Task { await store.seedBackend() }
                }
            }

            Section("Status") {
                LabeledContent("Mode", value: store.usingMock ? "Mock preview" : "Live backend")
                if let error = store.lastError {
                    Text(error).font(.footnote).foregroundStyle(.secondary)
                }
            }

            Section("Money calendar") {
                Stepper("Payday day \(payday)", value: $payday, in: 1...31)
                Button("Save payday") {
                    Task { await store.updateRemoteSettings(paydayDay: payday) }
                }
                LabeledContent("Timezone", value: store.remoteSettings?.timezone ?? "Asia/Kolkata")
            }

            Section("Brokers & imports") {
                NavigationLink("Broker connections & market sync") {
                    BrokerConnectionsView()
                }
                Button("Refresh Quotes & FX") {
                    Task { await store.refreshQuotesAndFX() }
                }
                Button("Import Spendee / bank CSV") { showCSV = true }
                Button("Paste Bank Alert") { showAlert = true }
            }

            Section("USDINR") {
                TextField("Rate", text: $fxRate)
                    .keyboardType(.decimalPad)
                Button("Update FX rate") {
                    if let value = Double(fxRate) {
                        Task { await store.updateFX(rateMicros: Int64((value * 1_000_000).rounded())) }
                    }
                }
                Text("Stored as micros. 83.50 is 83500000.")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
            }

            Section("About") {
                LabeledContent("App", value: "Finz")
                LabeledContent("Money", value: "Integer paise / cents")
                LabeledContent("Headline", value: "Safe-to-Spend")
            }
        }
        .scrollContentBackground(.hidden)
        .background(FinzTheme.background(scheme).ignoresSafeArea())
        .onAppear {
            payday = store.remoteSettings?.paydayDay ?? store.dashboard?.paydayDay ?? 30
            fxRate = MoneyFormat.fxRate(micros: store.fx?.rateMicros)
        }
        .sheet(isPresented: $showCSV) {
            CSVImportSheet().environmentObject(store)
        }
        .sheet(isPresented: $showAlert) {
            BankAlertSheet().environmentObject(store)
        }
    }
}
