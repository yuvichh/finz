import SwiftUI

@main
struct FinzApp: App {
    @StateObject private var store = FinzStore()

    var body: some Scene {
        WindowGroup {
            Group {
                if store.needsSetup {
                    SetupView()
                } else {
                    RootView()
                }
            }
            .environmentObject(store)
            .tint(FinzTheme.gold)
            .task { await store.bootstrap() }
        }
    }
}
