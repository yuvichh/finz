import SwiftUI

@main
struct FinzApp: App {
    @StateObject private var store = FinzStore()
    @AppStorage("finz.appearance") private var appearance = AppearanceMode.system.rawValue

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
            .tint(FinzTheme.accent)
            .preferredColorScheme(AppearanceMode(rawValue: appearance)?.colorScheme)
            .task { await store.bootstrap() }
        }
    }
}
