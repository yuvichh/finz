import SwiftUI

struct QuickAddSheet: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss

    var existing: Transaction?

    @State private var digits = ""
    @State private var type: TransactionType = .expense
    @State private var category = "Food"
    @State private var accountId = ""
    @State private var note = ""
    @State private var occurredOn = Date()
    @State private var saving = false
    @State private var clientId = UUID().uuidString
    @State private var saveError: String?

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    Picker("Type", selection: $type) {
                        ForEach(TransactionType.allCases) { item in
                            Text(item.label).tag(item)
                        }
                    }
                    .pickerStyle(.segmented)

                    VStack(spacing: 6) {
                        Text(type == .income ? "Income" : "Amount")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                        Text(displayAmount)
                            .font(.system(size: 40, weight: .semibold, design: .rounded))
                            .monospacedDigit()
                            .minimumScaleFactor(0.5)
                    }
                    .frame(maxWidth: .infinity)

                    AmountKeypad(digits: $digits)

                    SectionLabel(title: "Category")
                    ScrollView(.horizontal, showsIndicators: false) {
                        HStack {
                            ForEach(SpendCategory.all, id: \.self) { item in
                                Button {
                                    category = item
                                    Task { await saveIfReady() }
                                } label: {
                                    Text(item)
                                        .font(.subheadline.weight(.medium))
                                        .padding(.horizontal, 12)
                                        .padding(.vertical, 8)
                                        .background(category == item ? FinzTheme.gold : Color.primary.opacity(0.06), in: Capsule())
                                        .foregroundStyle(category == item ? FinzTheme.ink : Color.primary)
                                }
                                .buttonStyle(.plain)
                            }
                        }
                    }

                    SectionLabel(title: "Paid from")
                    ScrollView(.horizontal, showsIndicators: false) {
                        HStack {
                            ForEach(store.spendAccounts) { account in
                                Button {
                                    accountId = account.id
                                } label: {
                                    Text(account.displayName)
                                        .font(.subheadline.weight(.medium))
                                        .padding(.horizontal, 12)
                                        .padding(.vertical, 8)
                                        .background(accountId == account.id ? FinzTheme.ink : Color.primary.opacity(0.06), in: Capsule())
                                        .foregroundStyle(accountId == account.id ? Color.white : Color.primary)
                                }
                                .buttonStyle(.plain)
                            }
                        }
                    }

                    TextField("Optional note", text: $note)
                        .textFieldStyle(.roundedBorder)

                    DatePicker("Date", selection: $occurredOn, displayedComponents: .date)
                        .environment(\.timeZone, IST.timeZone)

                    if let saveError {
                        Text(saveError)
                            .font(.footnote)
                            .foregroundStyle(FinzTheme.saffron)
                    }

                    Button {
                        Task { await save() }
                    } label: {
                        Text(existing == nil ? "Save" : "Update")
                            .font(.headline)
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 12)
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(!canSave || saving)
                }
                .padding()
            }
            .navigationTitle(existing == nil ? "Quick Add" : "Edit spend")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Close") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(existing == nil ? "Save" : "Update") {
                        Task { await save() }
                    }
                    .disabled(!canSave || saving)
                }
            }
            .onAppear(perform: hydrate)
        }
        .presentationDetents([.large])
        .modifier(QuickAddSheetSizing())
    }

    private var amountMinor: Int64 {
        MoneyFormat.parseMajorToMinor(digits) ?? 0
    }

    private var displayAmount: String {
        MoneyFormat.inr(minor: amountMinor)
    }

    private var canSave: Bool {
        amountMinor > 0 && !accountId.isEmpty
    }

    private func hydrate() {
        if accountId.isEmpty {
            accountId = store.spendAccounts.first?.id ?? store.accounts.first?.id ?? ""
        }
        guard let existing else { return }
        type = existing.txnType
        category = existing.category ?? "Other"
        accountId = existing.accountId ?? accountId
        note = existing.note ?? ""
        let absAmount = abs(existing.amountMinor ?? 0)
        digits = String(format: "%.2f", Double(absAmount) / 100.0)
        if let date = IST.parseDate(existing.occurredOn) {
            occurredOn = date
        }
    }

    private func saveIfReady() async {
        guard existing == nil, canSave else { return }
        await save()
    }

    private func save() async {
        guard canSave else { return }
        saving = true
        let write = TransactionWrite(
            accountId: accountId,
            amountMinor: amountMinor,
            type: type.rawValue,
            category: category,
            note: note.isEmpty ? nil : note,
            occurredOn: IST.dateString(from: occurredOn),
            clientId: existing == nil ? clientId : nil
        )
        let ok = await store.saveTransaction(write, existingId: existing?.id)
        saving = false
        if ok {
            dismiss()
        } else {
            saveError = store.lastError ?? "Could not save this spend."
        }
    }
}

struct TransactionDetailSheet: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    let transaction: Transaction
    @State private var editing = false
    @State private var confirmDelete = false

    private var current: Transaction {
        store.transactions.first(where: { $0.id == transaction.id }) ?? transaction
    }

    var body: some View {
        NavigationStack {
            List {
                Section {
                    HStack {
                        Text("Amount")
                        Spacer()
                        MoneyText(minor: current.signedAmount, signed: true)
                    }
                    labeled("Type", current.txnType.label)
                    labeled("Category", current.category ?? "—")
                    labeled("Account", store.accountName(current.accountId))
                    labeled("Date", IST.displayDate(current.occurredOn))
                    labeled("Note", current.note?.isEmpty == false ? current.note! : "—")
                }
                Section {
                    Button("Edit") { editing = true }
                    Button("Delete", role: .destructive) { confirmDelete = true }
                }
            }
            .navigationTitle("Transaction")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Close") { dismiss() }
                }
            }
            .sheet(isPresented: $editing) {
                QuickAddSheet(existing: current)
                    .environmentObject(store)
            }
            .confirmationDialog("Delete this transaction?", isPresented: $confirmDelete, titleVisibility: .visible) {
                Button("Delete", role: .destructive) {
                    Task {
                        await store.deleteTransaction(current.id)
                        dismiss()
                    }
                }
            }
        }
    }

    private func labeled(_ title: String, _ value: String) -> some View {
        HStack {
            Text(title)
            Spacer()
            Text(value).foregroundStyle(.secondary)
        }
    }
}

private struct QuickAddSheetSizing: ViewModifier {
    func body(content: Content) -> some View {
        if #available(iOS 18.0, *) {
            content.presentationSizing(.page)
        } else {
            content
        }
    }
}
