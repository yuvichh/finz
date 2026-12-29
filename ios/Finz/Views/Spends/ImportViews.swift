import SwiftUI
import UniformTypeIdentifiers

struct CSVImportSheet: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    @State private var showImporter = false
    @State private var csvText = ""
    @State private var preview: CSVPreviewResponse?
    @State private var accountId = ""
    @State private var message = ""

    var body: some View {
        NavigationStack {
            Form {
                Picker("Account", selection: $accountId) {
                    Text("Auto").tag("")
                    ForEach(store.spendAccounts) { account in
                        Text(account.displayName).tag(account.id)
                    }
                }
                Button("Choose CSV file") { showImporter = true }
                if let preview {
                    LabeledContent("Format", value: preview.format ?? "—")
                    LabeledContent("New rows", value: "\(preview.newCount ?? 0)")
                    LabeledContent("Duplicates", value: "\(preview.duplicateCount ?? 0)")
                    ForEach(preview.rows ?? []) { row in
                        VStack(alignment: .leading, spacing: 2) {
                            Text(row.note ?? "Row")
                            Text("\(row.occurredOn ?? "") · \(MoneyFormat.inr(minor: row.amountMinor ?? 0, signed: true))")
                                .font(.caption)
                                .foregroundStyle(FinzTheme.secondaryText)
                            if row.duplicate == true {
                                Text("Already imported")
                                    .font(.caption)
                                    .foregroundStyle(FinzTheme.warning)
                            }
                        }
                    }
                    Button("Commit import") {
                        Task {
                            let result = await store.commitCSV(csvText, accountId: accountId.isEmpty ? nil : accountId)
                            message = "Imported \(result?.imported?.count ?? 0), skipped \(result?.skippedDupes ?? 0) duplicates."
                        }
                    }
                }
                if !message.isEmpty {
                    Text(message).font(.footnote)
                }
            }
            .navigationTitle("Import CSV")
            .toolbar { ToolbarItem(placement: .cancellationAction) { Button("Close") { dismiss() } } }
            .fileImporter(isPresented: $showImporter, allowedContentTypes: [.commaSeparatedText, .plainText, .data]) { result in
                switch result {
                case .success(let url):
                    guard url.startAccessingSecurityScopedResource() else { return }
                    defer { url.stopAccessingSecurityScopedResource() }
                    csvText = (try? String(contentsOf: url, encoding: .utf8)) ?? ""
                    Task {
                        preview = await store.previewCSV(csvText, accountId: accountId.isEmpty ? nil : accountId)
                    }
                case .failure(let error):
                    message = error.localizedDescription
                }
            }
            .onAppear {
                if accountId.isEmpty { accountId = store.spendAccounts.first?.id ?? "" }
            }
        }
    }
}

struct BankAlertSheet: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    @State private var text = ""
    @State private var result: AlertResult?
    @State private var message = ""

    var body: some View {
        NavigationStack {
            Form {
                TextEditor(text: $text)
                    .frame(minHeight: 140)
                Button("Preview alert") {
                    Task { result = await store.parseBankAlert(text, commit: false) }
                }
                if let parsed = result?.parsed {
                    LabeledContent("Amount", value: MoneyFormat.inr(minor: parsed.amountMinor ?? 0, signed: true))
                    LabeledContent("Direction", value: parsed.direction ?? "—")
                    LabeledContent("Merchant", value: parsed.merchant ?? "—")
                    LabeledContent("UPI VPA", value: parsed.upiVpa ?? "—")
                    LabeledContent("Date", value: parsed.occurredOn ?? "—")
                    LabeledContent("Account hint", value: parsed.accountHint ?? "—")
                    LabeledContent("Category", value: parsed.category ?? "—")
                    if parsed.duplicate == true {
                        Text("This alert was already imported.")
                            .foregroundStyle(FinzTheme.warning)
                    }
                    Button("Log transaction") {
                        Task {
                            result = await store.parseBankAlert(text, commit: true)
                            message = result?.committed == true ? "Transaction logged." : (store.lastError ?? "Not committed.")
                        }
                    }
                }
                if !message.isEmpty { Text(message).font(.footnote) }
            }
            .navigationTitle("Paste bank alert")
            .toolbar { ToolbarItem(placement: .cancellationAction) { Button("Close") { dismiss() } } }
        }
    }
}
