import SwiftUI

struct SetupView: View {
    @EnvironmentObject private var store: FinzStore
    @State private var testing = false
    @State private var result = ""

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: FinzTheme.spaceL) {
                    FinzCard(padding: FinzTheme.spaceXL) {
                        VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                            Text("Connect your server")
                                .font(.title2.weight(.semibold))
                                .foregroundStyle(FinzTheme.primaryText)
                            Text("Balances stay on the server you run. Finz never links a bank account.")
                                .font(.subheadline)
                                .foregroundStyle(FinzTheme.secondaryText)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                    }

                    FinzCard {
                        VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                            SectionLabel(title: "Server")
                            TextField("https://finz.example.com", text: $store.baseURLString)
                                .textInputAutocapitalization(.never)
                                .autocorrectionDisabled()
                                .keyboardType(.URL)
                                .textFieldStyle(.roundedBorder)
                            SecureField("API token", text: $store.apiToken)
                                .textFieldStyle(.roundedBorder)
                            Button(testing ? "Testing…" : "Test connection") {
                                Task { await test() }
                            }
                            .disabled(testing)
                            .frame(minHeight: FinzTheme.minTarget, alignment: .leading)
                            Button("Save and continue") {
                                Task { await save() }
                            }
                            .buttonStyle(.borderedProminent)
                            .disabled(store.apiToken.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                            .frame(minHeight: FinzTheme.minTarget)
                            if !result.isEmpty {
                                StatusBanner(text: result, tone: result.lowercased().contains("fail") || result.lowercased().contains("error") ? .warning : .success)
                            }
                        }
                    }

                    FinzCard {
                        VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                            SectionLabel(title: "Demo")
                            Button("Use demo data on this device") {
                                store.enableDemo()
                            }
                            .frame(minHeight: FinzTheme.minTarget, alignment: .leading)
                            Text("Demo data is sample figures only. It is never mixed with a live server.")
                                .font(.footnote)
                                .foregroundStyle(FinzTheme.secondaryText)
                        }
                    }
                }
                .padding(FinzTheme.spaceL)
            }
            .finzScreen()
            .navigationTitle("Set up Finz")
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
