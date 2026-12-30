import SwiftUI
import UIKit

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
            VStack(spacing: 0) {
                VStack(spacing: FinzTheme.spaceM) {
                    Picker("Type", selection: $type) {
                        Text("Expense").tag(TransactionType.expense)
                        Text("Income").tag(TransactionType.income)
                    }
                    .pickerStyle(.segmented)

                    VStack(spacing: FinzTheme.spaceXS) {
                        Text(type == .income ? "Income" : "Amount")
                            .font(.caption)
                            .foregroundStyle(FinzTheme.secondaryText)
                        Text(displayAmount)
                            .font(.largeTitle.weight(.bold))
                            .monospacedDigit()
                            .minimumScaleFactor(0.6)
                            .foregroundStyle(FinzTheme.primaryText)
                            .accessibilityLabel("Amount \(displayAmount)")
                    }
                    .frame(maxWidth: .infinity)
                }
                .padding(.horizontal, FinzTheme.spaceL)
                .padding(.top, FinzTheme.spaceS)

                ScrollView {
                    VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
                        SectionLabel(title: "Category")
                        ChipWrapLayout(spacing: FinzTheme.spaceS) {
                            ForEach(categories, id: \.self) { item in
                                FilterChip(title: item, selected: category == item) {
                                    category = item
                                }
                            }
                        }

                        SectionLabel(title: type == .income ? "Received in" : "Paid from")
                        ScrollView(.horizontal, showsIndicators: false) {
                            HStack(spacing: FinzTheme.spaceS) {
                                ForEach(store.spendAccounts) { account in
                                    FilterChip(title: account.displayName, selected: accountId == account.id) {
                                        accountId = account.id
                                    }
                                    .accessibilityLabel(account.displayName)
                                }
                            }
                        }
                        .scrollBounceBehavior(.basedOnSize, axes: .horizontal)

                        TextField("Optional note", text: $note)
                            .textFieldStyle(.roundedBorder)
                        DatePicker("Date", selection: $occurredOn, displayedComponents: .date)
                            .environment(\.timeZone, IST.timeZone)

                        if let saveError {
                            StatusBanner(text: saveError, tone: .warning)
                        }
                    }
                    .padding(.horizontal, FinzTheme.spaceL)
                    .padding(.top, FinzTheme.spaceM)
                    .padding(.bottom, FinzTheme.spaceXL)
                }
                .safeAreaInset(edge: .bottom, spacing: FinzTheme.spaceL) {
                    VStack(spacing: FinzTheme.spaceS) {
                        Divider()
                        AmountKeypad(digits: $digits)
                            .padding(.horizontal, FinzTheme.spaceL)
                            .padding(.bottom, FinzTheme.spaceS)
                    }
                    .padding(.top, FinzTheme.spaceS)
                    .background(FinzTheme.canvas)
                }
            }
            .background(FinzTheme.canvas.ignoresSafeArea())
            .navigationTitle(existing == nil ? "Add spend" : "Edit spend")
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
            .onChange(of: type) { _, newType in
                let allowed = newType == .income ? SpendCategory.income : SpendCategory.expense
                if !allowed.contains(category) {
                    category = allowed.first ?? "Other"
                }
            }
        }
        .presentationDetents([.large])
        .modifier(QuickAddSheetSizing())
    }

    private var categories: [String] {
        type == .income ? SpendCategory.income : SpendCategory.expense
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
        type = existing.txnType == .income ? .income : .expense
        category = existing.category ?? (type == .income ? "Salary" : "Food")
        accountId = existing.accountId ?? accountId
        note = existing.note ?? ""
        let absAmount = abs(existing.amountMinor ?? 0)
        if absAmount % 100 == 0 {
            digits = String(absAmount / 100)
        } else {
            digits = String(format: "%.2f", Double(absAmount) / 100.0)
        }
        if let date = IST.parseDate(existing.occurredOn) {
            occurredOn = date
        }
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
            UINotificationFeedbackGenerator().notificationOccurred(.success)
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
            Text(value).foregroundStyle(FinzTheme.secondaryText)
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
