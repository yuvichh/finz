import SwiftUI

struct SettingsView: View {
    @EnvironmentObject private var store: FinzStore
    @AppStorage("finz.appearance") private var appearance = AppearanceMode.system.rawValue
    @State private var connectionResult = ""
    @State private var payday = 30
    @State private var fxRate = "83.50"
    @State private var showCSV = false
    @State private var showAlert = false

    var body: some View {
        Form {
            Section("Appearance") {
                Picker("Theme", selection: $appearance) {
                    ForEach(AppearanceMode.allCases) { mode in
                        Text(mode.title).tag(mode.rawValue)
                    }
                }
                .pickerStyle(.segmented)
                .accessibilityLabel("Appearance")
            }

            Section("Backend") {
                TextField("Base URL", text: $store.baseURLString)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .keyboardType(.URL)
                SecureField("Bearer API token", text: $store.apiToken)
                Toggle("Demo data on this device", isOn: $store.forceMock)
                    .onChange(of: store.forceMock) { _, enabled in
                        if enabled {
                            store.enableDemo()
                        } else {
                            store.needsSetup = store.apiToken.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
                            Task { await store.bootstrap() }
                        }
                    }
                Text("Use an HTTPS URL for a hosted server. Simulator can use http://127.0.0.1:8080. If the server is unreachable, Finz shows an error or last synced data, never sample balances as real money. There is no bank-link connection; balances are entered or checked in by you.")
                    .font(.footnote)
                    .foregroundStyle(FinzTheme.secondaryText)
                Button("Save and reconnect") {
                    store.persistSettings()
                    store.needsSetup = false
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
                LabeledContent("Mode", value: store.usingMock ? "Demo data" : (store.showingCachedData ? "Last synced" : "Live backend"))
                if let synced = store.lastSyncedAt {
                    LabeledContent("Last synced", value: synced.formatted(date: .abbreviated, time: .shortened))
                }
                if store.pendingSpendCount > 0 {
                    LabeledContent("Pending spends", value: "\(store.pendingSpendCount)")
                }
                if let error = store.lastError {
                    Text(error).font(.footnote).foregroundStyle(FinzTheme.secondaryText)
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
                Button("Refresh quotes & FX") {
                    Task { await store.refreshQuotesAndFX() }
                }
                Button("Import Spendee / bank CSV") { showCSV = true }
                Button("Paste bank alert") { showAlert = true }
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
                    .foregroundStyle(FinzTheme.secondaryText)
            }

            Section("About") {
                LabeledContent("App", value: "Finz")
                LabeledContent("Money", value: "Integer paise / cents")
                LabeledContent("Headline", value: "Safe-to-Spend")
            }
        }
        .scrollContentBackground(.hidden)
        .finzScreen()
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
