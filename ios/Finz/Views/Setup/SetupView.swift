import SwiftUI

struct SetupView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.colorScheme) private var scheme
    @State private var testing = false
    @State private var result = ""

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    Text("Connect Finz to your own server. Balances stay on that server. This app never links a bank account.")
                        .font(.footnote)
                        .foregroundStyle(.secondary)
                }
                Section("Server") {
                    TextField("https://finz.example.com", text: $store.baseURLString)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                        .keyboardType(.URL)
                    SecureField("API token", text: $store.apiToken)
                }
                Section {
                    Button(testing ? "Testing…" : "Test connection") {
                        Task { await test() }
                    }
                    .disabled(testing)
                    Button("Save and continue") {
                        Task { await save() }
                    }
                    .disabled(store.apiToken.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                    if !result.isEmpty {
                        Text(result).font(.footnote)
                    }
                }
                Section("Demo") {
                    Button("Use demo data on this device") {
                        store.enableDemo()
                    }
                    Text("Demo data is sample figures only. It is never mixed with a live server.")
                        .font(.footnote)
                        .foregroundStyle(.secondary)
                }
            }
            .navigationTitle("Set up Finz")
            .scrollContentBackground(.hidden)
            .background(FinzTheme.background(scheme).ignoresSafeArea())
        }
    }

    private func test() async {
        testing = true
        result = await store.testConnection()
        testing = false
    }

    private func save() async {
        testing = true
        let message = await store.completeSetup()
        result = message
        testing = false
    }
}
