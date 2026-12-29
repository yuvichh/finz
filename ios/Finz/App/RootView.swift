import SwiftUI
import UIKit

enum AppSection: String, CaseIterable, Identifiable, Hashable {
    case home, spends, plan, netWorth, settings

    var id: String { rawValue }

    var title: String {
        switch self {
        case .home: return "Home"
        case .spends: return "Spends"
        case .plan: return "Plan"
        case .netWorth: return "Net Worth"
        case .settings: return "Settings"
        }
    }

    var icon: String {
        switch self {
        case .home: return "house.fill"
        case .spends: return "list.bullet.rectangle"
        case .plan: return "checklist"
        case .netWorth: return "chart.pie.fill"
        case .settings: return "gearshape.fill"
        }
    }
}

struct RootView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.colorScheme) private var scheme
    @State private var section: AppSection? = .home
    @State private var showQuickAdd = false
    @State private var editing: Transaction?

    private var usesSplitView: Bool {
        sizeClass == .regular && UIDevice.current.userInterfaceIdiom == .pad
    }

    var body: some View {
        Group {
            if usesSplitView {
                padLayout
            } else {
                phoneLayout
            }
        }
        .background(FinzTheme.background(scheme).ignoresSafeArea())
        .sheet(isPresented: $showQuickAdd) {
            QuickAddSheet(existing: nil)
                .environmentObject(store)
        }
        .sheet(item: $editing) { txn in
            TransactionDetailSheet(transaction: txn)
                .environmentObject(store)
        }
    }

    private var phoneLayout: some View {
        TabView(selection: phoneSection) {
            ForEach(AppSection.allCases) { item in
                NavigationStack {
                    sectionView(item)
                        .navigationTitle(item.title)
                        .toolbar { toolbarItems }
                }
                .tabItem { Label(item.title, systemImage: item.icon) }
                .tag(item)
            }
        }
        .overlay(alignment: .bottomTrailing) {
            if (section ?? .home) != .settings {
                quickAddButton
                    .padding(.trailing, 20)
                    .padding(.bottom, 64)
            }
        }
    }

    private var padLayout: some View {
        NavigationSplitView {
            List(AppSection.allCases, selection: $section) { item in
                Label(item.title, systemImage: item.icon)
                    .tag(item)
            }
            .navigationTitle("Finz")
            .safeAreaInset(edge: .bottom) {
                VStack(alignment: .leading, spacing: 8) {
                    Text("Safe to spend")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                    MoneyText(minor: store.dashboard?.safeToSpendMinor ?? 0, font: .title3)
                    if store.usingMock {
                        Text("Demo data")
                            .font(.caption2)
                            .foregroundStyle(FinzTheme.saffron)
                    } else if store.showingCachedData {
                        Text("Last synced data")
                            .font(.caption2)
                            .foregroundStyle(FinzTheme.saffron)
                    }
                }
                .padding()
                .frame(maxWidth: .infinity, alignment: .leading)
            }
        } detail: {
            NavigationStack {
                sectionView(section ?? .home)
                    .navigationTitle((section ?? .home).title)
                    .toolbar { toolbarItems }
            }
        }
        .navigationSplitViewStyle(.balanced)
    }

    @ToolbarContentBuilder
    private var toolbarItems: some ToolbarContent {
        ToolbarItem(placement: .topBarTrailing) {
            Button {
                showQuickAdd = true
            } label: {
                Label("Quick Add", systemImage: "plus.circle.fill")
            }
        }
        ToolbarItem(placement: .topBarLeading) {
            if store.isLoading {
                ProgressView()
            }
        }
    }

    private var phoneSection: Binding<AppSection> {
        Binding(
            get: { section ?? .home },
            set: { section = $0 }
        )
    }

    private var quickAddButton: some View {
        Button {
            showQuickAdd = true
        } label: {
            Image(systemName: "plus")
                .font(.title2.weight(.bold))
                .foregroundStyle(FinzTheme.ink)
                .frame(width: 58, height: 58)
                .background(FinzTheme.gold, in: Circle())
                .shadow(color: FinzTheme.gold.opacity(0.35), radius: 10, y: 4)
        }
        .accessibilityLabel("Quick Add")
    }

    @ViewBuilder
    private func sectionView(_ item: AppSection) -> some View {
        switch item {
        case .home:
            HomeView(onEdit: { editing = $0 }, onQuickAdd: { showQuickAdd = true })
        case .spends:
            SpendsView(onEdit: { editing = $0 })
        case .plan:
            PlanView()
        case .netWorth:
            NetWorthView()
        case .settings:
            SettingsView()
        }
    }
}
