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

    var showsQuickAdd: Bool {
        self == .home || self == .spends
    }
}

struct RootView: View {
    @EnvironmentObject private var store: FinzStore
    @Environment(\.horizontalSizeClass) private var sizeClass
    @State private var section: AppSection = .home
    @State private var padSection: AppSection? = .home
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
        .background(FinzTheme.canvas.ignoresSafeArea())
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
        TabView(selection: $section) {
            ForEach(AppSection.allCases) { item in
                NavigationStack {
                    sectionView(item)
                        .navigationTitle(item.title)
                        .toolbar { toolbarItems(for: item) }
                }
                .tabItem {
                    Label(item.title, systemImage: item.icon)
                }
                .tag(item)
            }
        }
    }

    private var padLayout: some View {
        NavigationSplitView {
            List(AppSection.allCases, selection: $padSection) { item in
                Label(item.title, systemImage: item.icon)
                    .tag(item)
            }
            .tint(FinzTheme.accentFill)
            .navigationTitle("Finz")
            .safeAreaInset(edge: .bottom) {
                VStack(alignment: .leading, spacing: FinzTheme.spaceXS) {
                    Text("Safe to spend")
                        .font(.caption)
                        .foregroundStyle(FinzTheme.secondaryText)
                    MoneyText(minor: store.dashboard?.safeToSpendMinor ?? 0, font: .title3)
                    if store.usingMock {
                        Text("Demo data")
                            .font(.caption)
                            .foregroundStyle(FinzTheme.warning)
                    } else if store.showingCachedData {
                        Text("Last synced data")
                            .font(.caption)
                            .foregroundStyle(FinzTheme.warning)
                    }
                }
                .padding()
                .frame(maxWidth: .infinity, alignment: .leading)
            }
        } detail: {
            NavigationStack {
                sectionView(padSection ?? .home)
                    .navigationTitle((padSection ?? .home).title)
                    .toolbar { toolbarItems(for: padSection ?? .home) }
            }
            .id(padSection ?? .home)
        }
        .navigationSplitViewStyle(.balanced)
    }

    @ToolbarContentBuilder
    private func toolbarItems(for item: AppSection) -> some ToolbarContent {
        if item.showsQuickAdd {
            ToolbarItem(placement: .topBarTrailing) {
                Button {
                    showQuickAdd = true
                } label: {
                    Label("Add spend", systemImage: "plus")
                }
                .accessibilityLabel("Add spend")
            }
        }
        ToolbarItem(placement: .topBarLeading) {
            if store.isLoading {
                ProgressView()
            }
        }
    }

    @ViewBuilder
    private func sectionView(_ item: AppSection) -> some View {
        switch item {
        case .home:
            HomeView(onEdit: { editing = $0 })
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
