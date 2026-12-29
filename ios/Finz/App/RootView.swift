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
    @Environment(\.dynamicTypeSize) private var typeSize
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

    private var tabBarHeight: CGFloat {
        typeSize.isAccessibilitySize ? 64 : 78
    }

    private var phoneLayout: some View {
        GeometryReader { geo in
            VStack(spacing: 0) {
                NavigationStack {
                    sectionView(section ?? .home)
                        .navigationTitle((section ?? .home).title)
                        .toolbar { toolbarItems(for: section ?? .home) }
                }
                .id(section ?? .home)
                .frame(width: geo.size.width, height: max(0, geo.size.height - tabBarHeight - geo.safeAreaInsets.bottom))
                .clipped()
                phoneTabBar
                    .frame(height: tabBarHeight)
                    .padding(.bottom, geo.safeAreaInsets.bottom)
                    .background(FinzTheme.surface)
            }
            .frame(width: geo.size.width, height: geo.size.height, alignment: .top)
        }
        .ignoresSafeArea(edges: .bottom)
    }

    private var phoneTabBar: some View {
        HStack(spacing: 0) {
            ForEach(AppSection.allCases) { item in
                Button {
                    section = item
                } label: {
                    VStack(spacing: 4) {
                        Image(systemName: item.icon)
                            .font(typeSize.isAccessibilitySize ? .title3.weight(.semibold) : .body.weight(.semibold))
                        if !typeSize.isAccessibilitySize {
                            Text(item.title)
                                .font(.caption2.weight(.medium))
                                .lineLimit(1)
                                .minimumScaleFactor(0.8)
                        }
                    }
                    .foregroundStyle((section ?? .home) == item ? FinzTheme.accent : FinzTheme.secondaryText)
                    .frame(maxWidth: .infinity, minHeight: FinzTheme.minTarget)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(item.title)
                .accessibilityAddTraits((section ?? .home) == item ? .isSelected : [])
            }
        }
        .padding(.horizontal, FinzTheme.spaceS)
        .padding(.top, FinzTheme.spaceS)
        .padding(.bottom, FinzTheme.spaceXS)
        .background(FinzTheme.surface)
        .overlay(alignment: .top) {
            Rectangle()
                .fill(FinzTheme.hairline)
                .frame(height: 1)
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
                sectionView(section ?? .home)
                    .navigationTitle((section ?? .home).title)
                    .toolbar { toolbarItems(for: section ?? .home) }
            }
            .id(section ?? .home)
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
