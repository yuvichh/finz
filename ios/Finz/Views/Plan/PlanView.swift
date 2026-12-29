import SwiftUI

struct PlanView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.horizontalSizeClass) private var sizeClass
    @State private var showCommitment = false
    @State private var showGoal = false
    @State private var showDeposit = false
    @State private var editingCommitment: Commitment?
    @State private var editingGoal: SavingsGoal?
    @State private var editingDeposit: Deposit?
    @State private var contributingGoal: SavingsGoal?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: FinzTheme.spaceL) {
                if store.commitments.isEmpty && store.goals.isEmpty && store.deposits.isEmpty && !store.isLoading {
                    FinzCard {
                        EmptyState(
                            title: "Nothing planned yet",
                            detail: "Add a bill, savings goal, or FD/RD from the toolbar.",
                            systemImage: "checklist"
                        )
                    }
                } else if sizeClass == .regular {
                    EqualHeightRow {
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
            .padding(FinzTheme.spaceL)
            .padding(.bottom, FinzTheme.spaceXL)
        }
        .finzScreen()
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Menu {
                    Button("Add commitment") { editingCommitment = nil; showCommitment = true }
                    Button("Add savings goal") { editingGoal = nil; showGoal = true }
                    Button("Add FD / RD") { editingDeposit = nil; showDeposit = true }
                } label: {
                    Label("Add", systemImage: "plus")
                }
                .accessibilityLabel("Add plan item")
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
        FinzCard(fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                SectionLabel(title: "Commitments & EMIs")
                if store.commitments.isEmpty {
                    EmptyState(title: "No commitments", detail: "Bills and EMIs you add will list here with due days.", systemImage: "calendar")
                } else {
                    ForEach(store.commitments) { item in
                        commitmentRow(item)
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .top)
    }

    private func commitmentRow(_ item: Commitment) -> some View {
        HStack(alignment: .center, spacing: FinzTheme.spaceM) {
            Button {
                Task { await store.payCommitment(item.id) }
            } label: {
                Image(systemName: item.isPaidThisMonth ? "checkmark.circle.fill" : "circle")
                    .font(.title3)
                    .foregroundStyle(item.isPaidThisMonth ? FinzTheme.positive : FinzTheme.secondaryText)
                    .frame(width: FinzTheme.minTarget, height: FinzTheme.minTarget)
            }
            .buttonStyle(.plain)
            .accessibilityLabel(item.isPaidThisMonth ? "Paid this month" : "Mark paid")
            Button {
                editingCommitment = item
                showCommitment = true
            } label: {
                HStack(alignment: .center) {
                    VStack(alignment: .leading, spacing: 2) {
                        UnhyphenatedText(
                            text: item.name ?? "Commitment",
                            textStyle: .body,
                            weight: .medium,
                            color: UIColor(FinzTheme.primaryText),
                            lineLimit: 3
                        )
                        Text(commitmentSubtitle(item))
                            .font(.caption)
                            .foregroundStyle(FinzTheme.secondaryText)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                    Spacer(minLength: FinzTheme.spaceS)
                    MoneyText(minor: item.amountMinor ?? 0, font: .subheadline)
                }
            }
            .buttonStyle(.plain)
        }
        .frame(minHeight: FinzTheme.minTarget)
    }

    private func commitmentSubtitle(_ item: Commitment) -> String {
        var parts = ["\(item.commitmentKind.label)", "due day \(item.dueDay ?? 1)"]
        if let left = item.remainingInstallments {
            parts.append(left == 1 ? "1 EMI left" : "\(left) EMIs left")
        }
        if item.isPaidThisMonth {
            parts.append("paid")
        }
        return parts.joined(separator: " · ")
    }

    private var goalsCard: some View {
        FinzCard(fillHeight: sizeClass == .regular) {
            VStack(alignment: .leading, spacing: FinzTheme.spaceL) {
                SectionLabel(title: "Savings goals")
                if store.goals.isEmpty {
                    EmptyState(title: "No goals", detail: "Track a target amount and date. Contributions update the goal only.", systemImage: "flag")
                } else {
                    ForEach(store.goals) { goal in
                        goalRow(goal)
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .top)
    }

    private func goalRow(_ goal: SavingsGoal) -> some View {
        VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
            Button {
                editingGoal = goal
                showGoal = true
            } label: {
                VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
                    HStack {
                        Text(goal.name ?? "Goal")
                            .font(.body.weight(.medium))
                            .foregroundStyle(FinzTheme.primaryText)
                            .lineLimit(2)
                        Spacer()
                        Text("\(Int((goal.progress * 100).rounded()))%")
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(FinzTheme.accent)
                            .monospacedDigit()
                    }
                    ProgressTrack(value: goal.progress)
                    VStack(alignment: .leading, spacing: 2) {
                        Text("\(MoneyFormat.inr(minor: goal.currentSavedMinor ?? 0)) of \(MoneyFormat.inr(minor: goal.targetAmountMinor ?? 0))")
                            .font(.caption)
                            .foregroundStyle(FinzTheme.primaryText)
                            .monospacedDigit()
                            .fixedSize(horizontal: false, vertical: true)
                        Text(IST.displayDate(goal.targetDate))
                            .font(.caption)
                            .foregroundStyle(FinzTheme.secondaryText)
                    }
                }
            }
            .buttonStyle(.plain)
            Button("Contribute") { contributingGoal = goal }
                .font(.subheadline.weight(.semibold))
                .frame(minHeight: FinzTheme.minTarget, alignment: .leading)
        }
    }

    private var depositsCard: some View {
        FinzCard {
            VStack(alignment: .leading, spacing: FinzTheme.spaceM) {
                SectionLabel(title: "FDs & RDs")
                if store.deposits.isEmpty {
                    EmptyState(title: "No deposits", detail: "Add an FD or RD to track accrued value and maturity.", systemImage: "lock")
                } else if sizeClass == .regular {
                    LazyVGrid(columns: [GridItem(.flexible(), spacing: FinzTheme.spaceL), GridItem(.flexible(), spacing: FinzTheme.spaceL)], spacing: FinzTheme.spaceL) {
                        ForEach(store.deposits) { deposit in
                            Button {
                                editingDeposit = deposit
                                showDeposit = true
                            } label: {
                                depositRow(deposit)
                            }
                            .buttonStyle(.plain)
                        }
                    }
                } else {
                    ForEach(store.deposits) { deposit in
                        Button {
                            editingDeposit = deposit
                            showDeposit = true
                        } label: {
                            depositRow(deposit)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
    }

    private func depositRow(_ deposit: Deposit) -> some View {
        VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
            HStack {
                Text("\(deposit.institution ?? "Deposit") · \(deposit.depositType.label)")
                    .font(.body.weight(.medium))
                    .foregroundStyle(FinzTheme.primaryText)
                    .lineLimit(2)
                Spacer()
                Text(MoneyFormat.bpsPercent(deposit.annualRateBps))
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(FinzTheme.secondaryText)
                    .monospacedDigit()
            }
            ProgressTrack(value: depositProgress(deposit), tint: deposit.isClosed ? FinzTheme.secondaryText : FinzTheme.accent)
            HStack {
                VStack(alignment: .leading, spacing: 2) {
                    Text("Accrued").font(.caption).foregroundStyle(FinzTheme.secondaryText)
                    MoneyText(minor: deposit.accruedValueMinor ?? 0, font: .subheadline)
                }
                Spacer()
                VStack(alignment: .trailing, spacing: 2) {
                    Text("Maturity").font(.caption).foregroundStyle(FinzTheme.secondaryText)
                    MoneyText(minor: deposit.maturityValueMinor ?? 0, font: .subheadline)
                }
            }
            Text(deposit.isClosed ? "Closed \(IST.displayDate(deposit.closedOn))" : "Matures \(IST.displayDate(deposit.maturityDate))")
                .font(.caption)
                .foregroundStyle(FinzTheme.secondaryText)
        }
        .padding(.vertical, FinzTheme.spaceXS)
        .frame(minHeight: FinzTheme.minTarget)
    }

    private func depositProgress(_ deposit: Deposit) -> Double {
        let maturity = Double(deposit.maturityValueMinor ?? 0)
        guard maturity > 0 else { return 0 }
        return min(1, Double(deposit.accruedValueMinor ?? 0) / maturity)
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
                amount = majorString(existing.amountMinor ?? 0)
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
                    .environment(\.timeZone, IST.timeZone)
            }
            .navigationTitle(existing == nil ? "New goal" : "Edit goal")
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Close") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) { Button("Save") { Task { await save() } } }
            }
            .onAppear {
                guard let existing else { return }
                name = existing.name ?? ""
                target = majorString(existing.targetAmountMinor ?? 0)
                saved = majorString(existing.currentSavedMinor ?? 0)
                monthly = majorString(existing.monthlyContributionMinor ?? 0)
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
                    .foregroundStyle(FinzTheme.secondaryText)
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
                    .environment(\.timeZone, IST.timeZone)
                DatePicker("Maturity", selection: $maturity, displayedComponents: .date)
                    .environment(\.timeZone, IST.timeZone)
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
                principal = majorString(existing.principalMinor ?? 0)
                installment = majorString(existing.monthlyInstallmentMinor ?? 0)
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

private func majorString(_ minor: Int64) -> String {
    if minor % 100 == 0 { return String(minor / 100) }
    return String(format: "%.2f", Double(minor) / 100.0)
}
