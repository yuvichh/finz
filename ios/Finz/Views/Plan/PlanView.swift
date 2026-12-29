import SwiftUI

struct PlanView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.colorScheme) private var scheme
    @State private var showCommitment = false
    @State private var showGoal = false
    @State private var showDeposit = false
    @State private var editingCommitment: Commitment?
    @State private var editingGoal: SavingsGoal?
    @State private var editingDeposit: Deposit?
    @State private var contributingGoal: SavingsGoal?
    @State private var selectedDeposit: Deposit.ID?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                if sizeClass == .regular {
                    HStack(alignment: .top, spacing: 16) {
                        commitmentsCard
                        goalsCard
                    }
                    depositsCard
                } else {
                    commitmentsCard
                    goalsCard
                    depositsCard
                }
            }
            .padding()
        }
        .background(FinzTheme.background(scheme).ignoresSafeArea())
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Menu {
                    Button("Add commitment") { editingCommitment = nil; showCommitment = true }
                    Button("Add savings goal") { editingGoal = nil; showGoal = true }
                    Button("Add FD / RD") { editingDeposit = nil; showDeposit = true }
                } label: {
                    Image(systemName: "plus")
                }
            }
        }
        .sheet(isPresented: $showCommitment) {
            CommitmentEditor(existing: editingCommitment).environmentObject(store)
        }
        .sheet(isPresented: $showGoal) {
            GoalEditor(existing: editingGoal).environmentObject(store)
        }
        .sheet(item: $contributingGoal) { goal in
            GoalContributeSheet(goal: goal).environmentObject(store)
        }
        .sheet(isPresented: $showDeposit) {
            DepositEditor(existing: editingDeposit).environmentObject(store)
        }
    }

    private var commitmentsCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: 10) {
                HStack {
                    SectionLabel(title: "Commitments & EMIs")
                    Spacer()
                    Button("Add") { editingCommitment = nil; showCommitment = true }
                        .font(.caption.weight(.semibold))
                }
                ForEach(store.commitments) { item in
                    HStack(alignment: .top) {
                        Button {
                            Task { await store.payCommitment(item.id) }
                        } label: {
                            Image(systemName: (item.paidThisMonth ?? false) ? "checkmark.circle.fill" : "circle")
                                .foregroundStyle((item.paidThisMonth ?? false) ? FinzTheme.positive : .secondary)
                        }
                        .buttonStyle(.plain)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(item.name ?? "Commitment").font(.body.weight(.medium))
                            Text("\(item.commitmentKind.label) · due day \(item.dueDay ?? 1)")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                            if let left = item.remainingInstallments {
                                Text("\(left) installments left")
                                    .font(.caption2)
                                    .foregroundStyle(.secondary)
                            }
                        }
                        Spacer()
                        MoneyText(minor: item.amountMinor ?? 0, font: .subheadline)
                    }
                    .contentShape(Rectangle())
                    .onTapGesture {
                        editingCommitment = item
                        showCommitment = true
                    }
                }
            }
        }
    }

    private var goalsCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: 12) {
                HStack {
                    SectionLabel(title: "Savings goals")
                    Spacer()
                    Button("Add") { editingGoal = nil; showGoal = true }
                        .font(.caption.weight(.semibold))
                }
                ForEach(store.goals) { goal in
                    VStack(alignment: .leading, spacing: 6) {
                        HStack {
                            Text(goal.name ?? "Goal").font(.body.weight(.medium))
                            Spacer()
                            Text("\(Int((goal.progress * 100).rounded()))%")
                                .font(.caption.weight(.semibold))
                                .foregroundStyle(FinzTheme.gold)
                        }
                        ProgressView(value: goal.progress)
                            .tint(FinzTheme.gold)
                        HStack {
                            MoneyText(minor: goal.currentSavedMinor ?? 0, font: .caption)
                            Text("of")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                            MoneyText(minor: goal.targetAmountMinor ?? 0, font: .caption)
                            Spacer()
                            Text(IST.displayDate(goal.targetDate))
                                .font(.caption2)
                                .foregroundStyle(.secondary)
                        }
                        Button("Contribute") { contributingGoal = goal }
                            .font(.caption.weight(.semibold))
                    }
                    .onTapGesture {
                        editingGoal = goal
                        showGoal = true
                    }
                }
            }
        }
    }

    private var depositsCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: 10) {
                HStack {
                    SectionLabel(title: "FDs & RDs")
                    Spacer()
                    Button("Add") { editingDeposit = nil; showDeposit = true }
                        .font(.caption.weight(.semibold))
                }
                if sizeClass == .regular {
                    depositTable
                } else {
                    ForEach(store.deposits) { deposit in
                        depositRow(deposit)
                            .onTapGesture {
                                editingDeposit = deposit
                                showDeposit = true
                            }
                    }
                }
            }
        }
    }

    private var depositTable: some View {
        Table(store.deposits, selection: $selectedDeposit) {
            TableColumn("Institution") { Text($0.institution ?? "—") }
            TableColumn("Type") { Text($0.depositType.label) }
            TableColumn("Rate") { Text(MoneyFormat.bpsPercent($0.annualRateBps)) }
            TableColumn("Accrued") { MoneyText(minor: $0.accruedValueMinor ?? 0, font: .subheadline) }
            TableColumn("Maturity") { MoneyText(minor: $0.maturityValueMinor ?? 0, font: .subheadline) }
            TableColumn("Matures") { Text(IST.displayDate($0.maturityDate)) }
        }
        .frame(minHeight: 180)
        .onChange(of: selectedDeposit) { _, id in
            if let id, let deposit = store.deposits.first(where: { $0.id == id }) {
                editingDeposit = deposit
                showDeposit = true
                selectedDeposit = nil
            }
        }
    }

    private func depositRow(_ deposit: Deposit) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack {
                Text("\(deposit.institution ?? "Deposit") · \(deposit.depositType.label)")
                    .font(.body.weight(.medium))
                Spacer()
                Text(MoneyFormat.bpsPercent(deposit.annualRateBps))
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
            HStack {
                VStack(alignment: .leading) {
                    Text("Accrued").font(.caption2).foregroundStyle(.secondary)
                    MoneyText(minor: deposit.accruedValueMinor ?? 0, font: .subheadline)
                }
                Spacer()
                VStack(alignment: .trailing) {
                    Text("Maturity").font(.caption2).foregroundStyle(.secondary)
                    MoneyText(minor: deposit.maturityValueMinor ?? 0, font: .subheadline)
                }
            }
            Text(deposit.isClosed ? "Closed \(IST.displayDate(deposit.closedOn))" : "Matures \(IST.displayDate(deposit.maturityDate))")
                .font(.caption)
                .foregroundStyle(.secondary)
        }
        .padding(.vertical, 4)
    }
}

struct CommitmentEditor: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    var existing: Commitment?
    @State private var name = ""
    @State private var kind: CommitmentKind = .bill
    @State private var amount = ""
    @State private var dueDay = 1
    @State private var remaining = ""
    @State private var category = "Utilities"

    var body: some View {
        NavigationStack {
            Form {
                TextField("Name", text: $name)
                Picker("Kind", selection: $kind) {
                    ForEach(CommitmentKind.allCases) { Text($0.label).tag($0) }
                }
                TextField("Amount (₹)", text: $amount).keyboardType(.decimalPad)
                Stepper("Due day \(dueDay)", value: $dueDay, in: 1...31)
                if kind == .emi {
                    TextField("Remaining installments", text: $remaining).keyboardType(.numberPad)
                }
                TextField("Category", text: $category)
            }
            .navigationTitle(existing == nil ? "New commitment" : "Edit commitment")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Close") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Save") { Task { await save() } }
                }
            }
            .onAppear {
                guard let existing else { return }
                name = existing.name ?? ""
                kind = existing.commitmentKind
                amount = String(format: "%.2f", Double(existing.amountMinor ?? 0) / 100)
                dueDay = existing.dueDay ?? 1
                remaining = existing.remainingInstallments.map(String.init) ?? ""
                category = existing.category ?? ""
            }
        }
    }

    private func save() async {
        guard let minor = MoneyFormat.parseMajorToMinor(amount), !name.isEmpty else { return }
        let write = CommitmentWrite(
            name: name,
            kind: kind.rawValue,
            amountMinor: minor,
            dueDay: dueDay,
            remainingInstallments: Int(remaining),
            accountId: store.spendAccounts.first?.id,
            category: category,
            active: true
        )
        await store.saveCommitment(write, existingId: existing?.id)
        dismiss()
    }
}

struct GoalEditor: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    var existing: SavingsGoal?
    @State private var name = ""
    @State private var target = ""
    @State private var saved = ""
    @State private var monthly = ""
    @State private var date = Date()

    var body: some View {
        NavigationStack {
            Form {
                TextField("Name", text: $name)
                TextField("Target (₹)", text: $target).keyboardType(.decimalPad)
                TextField("Saved so far (₹)", text: $saved).keyboardType(.decimalPad)
                TextField("Monthly contribution (₹)", text: $monthly).keyboardType(.decimalPad)
                DatePicker("Target date", selection: $date, displayedComponents: .date)
            }
            .navigationTitle(existing == nil ? "New goal" : "Edit goal")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Close") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) { Button("Save") { Task { await save() } } }
            }
            .onAppear {
                guard let existing else { return }
                name = existing.name ?? ""
                target = String(format: "%.2f", Double(existing.targetAmountMinor ?? 0) / 100)
                saved = String(format: "%.2f", Double(existing.currentSavedMinor ?? 0) / 100)
                monthly = String(format: "%.2f", Double(existing.monthlyContributionMinor ?? 0) / 100)
                date = IST.parseDate(existing.targetDate) ?? Date()
            }
        }
    }

    private func save() async {
        guard let t = MoneyFormat.parseMajorToMinor(target), !name.isEmpty else { return }
        let write = SavingsGoalWrite(
            name: name,
            targetAmountMinor: t,
            currentSavedMinor: MoneyFormat.parseMajorToMinor(saved) ?? 0,
            targetDate: IST.dateString(from: date),
            monthlyContributionMinor: MoneyFormat.parseMajorToMinor(monthly) ?? 0
        )
        await store.saveGoal(write, existingId: existing?.id)
        dismiss()
    }
}

struct GoalContributeSheet: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    var goal: SavingsGoal
    @State private var amount = ""

    var body: some View {
        NavigationStack {
            Form {
                Text(goal.name ?? "Goal")
                TextField("Contribution (₹)", text: $amount)
                    .keyboardType(.decimalPad)
                Text("This updates the goal total. It does not move money between accounts.")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
            }
            .navigationTitle("Contribute")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Close") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Add") {
                        Task {
                            if let minor = MoneyFormat.parseMajorToMinor(amount) {
                                await store.contributeGoal(goal.id, amountMinor: minor)
                            }
                            dismiss()
                        }
                    }
                    .disabled(MoneyFormat.parseMajorToMinor(amount) == nil)
                }
            }
        }
    }
}

struct DepositEditor: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.dismiss) private var dismiss
    var existing: Deposit?
    @State private var institution = ""
    @State private var type: DepositType = .fd
    @State private var principal = ""
    @State private var installment = ""
    @State private var rate = "7.00"
    @State private var compounding = 4
    @State private var start = Date()
    @State private var maturity = Calendar.current.date(byAdding: .year, value: 1, to: Date()) ?? Date()

    var body: some View {
        NavigationStack {
            Form {
                TextField("Institution", text: $institution)
                Picker("Type", selection: $type) {
                    ForEach(DepositType.allCases) { Text($0.label).tag($0) }
                }
                TextField("Principal (₹)", text: $principal).keyboardType(.decimalPad)
                if type == .rd {
                    TextField("Monthly installment (₹)", text: $installment).keyboardType(.decimalPad)
                }
                TextField("Annual rate %", text: $rate).keyboardType(.decimalPad)
                Stepper("Compounding \(compounding)× / year", value: $compounding, in: 1...12)
                DatePicker("Start", selection: $start, displayedComponents: .date)
                DatePicker("Maturity", selection: $maturity, displayedComponents: .date)
                if existing != nil {
                    Button("Close deposit") {
                        Task {
                            if let id = existing?.id {
                                await store.closeDeposit(id, creditAccountId: store.spendAccounts.first?.id)
                            }
                            dismiss()
                        }
                    }
                    Button("Delete deposit", role: .destructive) {
                        Task {
                            if let id = existing?.id { await store.deleteDeposit(id) }
                            dismiss()
                        }
                    }
                }
            }
            .navigationTitle(existing == nil ? "New deposit" : "Edit deposit")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Close") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) { Button("Save") { Task { await save() } } }
            }
            .onAppear {
                guard let existing else { return }
                institution = existing.institution ?? ""
                type = existing.depositType
                principal = String(format: "%.2f", Double(existing.principalMinor ?? 0) / 100)
                installment = String(format: "%.2f", Double(existing.monthlyInstallmentMinor ?? 0) / 100)
                rate = String(format: "%.2f", Double(existing.annualRateBps ?? 0) / 100)
                compounding = existing.compoundingPerYear ?? 4
                start = IST.parseDate(existing.startDate) ?? Date()
                maturity = IST.parseDate(existing.maturityDate) ?? Date()
            }
        }
    }

    private func save() async {
        let bps = Int(((Double(rate) ?? 0) * 100).rounded())
        let write = DepositWrite(
            institution: institution,
            type: type.rawValue,
            principalMinor: MoneyFormat.parseMajorToMinor(principal) ?? 0,
            monthlyInstallmentMinor: type == .rd ? MoneyFormat.parseMajorToMinor(installment) : nil,
            annualRateBps: bps,
            compoundingPerYear: compounding,
            startDate: IST.dateString(from: start),
            maturityDate: IST.dateString(from: maturity),
            currency: "INR"
        )
        await store.saveDeposit(write, existingId: existing?.id)
        dismiss()
    }
}
