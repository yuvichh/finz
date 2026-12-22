import SwiftUI

enum FinzTheme {
    static let ink = Color(red: 0.07, green: 0.09, blue: 0.12)
    static let inkSoft = Color(red: 0.16, green: 0.19, blue: 0.24)
    static let paper = Color(red: 0.96, green: 0.94, blue: 0.90)
    static let paperCard = Color(red: 0.99, green: 0.98, blue: 0.95)
    static let gold = Color(red: 0.77, green: 0.52, blue: 0.11)
    static let goldSoft = Color(red: 0.83, green: 0.64, blue: 0.29)
    static let saffron = Color(red: 0.78, green: 0.42, blue: 0.16)
    static let positive = Color(red: 0.22, green: 0.52, blue: 0.38)
    static let negative = Color(red: 0.70, green: 0.28, blue: 0.24)
    static let tight = Color(red: 0.78, green: 0.52, blue: 0.16)

    static func background(_ scheme: ColorScheme) -> Color {
        scheme == .dark ? Color(red: 0.06, green: 0.07, blue: 0.09) : paper
    }

    static func card(_ scheme: ColorScheme) -> Color {
        scheme == .dark ? Color(red: 0.11, green: 0.13, blue: 0.16) : paperCard
    }

    static func hairline(_ scheme: ColorScheme) -> Color {
        scheme == .dark ? Color.white.opacity(0.08) : Color.black.opacity(0.06)
    }

    static func primaryText(_ scheme: ColorScheme) -> Color {
        scheme == .dark ? Color(red: 0.95, green: 0.93, blue: 0.88) : ink
    }

    static func secondaryText(_ scheme: ColorScheme) -> Color {
        scheme == .dark ? Color.white.opacity(0.62) : inkSoft.opacity(0.78)
    }
}

struct FinzCard<Content: View>: View {
    @Environment(\.colorScheme) private var scheme
    var padding: CGFloat = 16
    @ViewBuilder var content: () -> Content

    var body: some View {
        content()
            .padding(padding)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(FinzTheme.card(scheme), in: RoundedRectangle(cornerRadius: 18, style: .continuous))
            .overlay(
                RoundedRectangle(cornerRadius: 18, style: .continuous)
                    .stroke(FinzTheme.hairline(scheme), lineWidth: 1)
            )
    }
}

struct MoneyText: View {
    let minor: Int64
    var currency: String = "INR"
    var signed: Bool = false
    var font: Font = .body
    var weight: Font.Weight = .semibold

    var body: some View {
        Text(MoneyFormat.string(minor: minor, currency: currency, signed: signed))
            .font(font.weight(weight))
            .monospacedDigit()
            .minimumScaleFactor(0.6)
            .lineLimit(1)
    }
}

struct StatusBanner: View {
    let text: String
    var tone: Tone = .info

    enum Tone { case info, warning, success }

    var body: some View {
        HStack(spacing: 8) {
            Image(systemName: icon)
            Text(text)
                .font(.footnote)
            Spacer(minLength: 0)
        }
        .foregroundStyle(color)
        .padding(12)
        .background(color.opacity(0.12), in: RoundedRectangle(cornerRadius: 12, style: .continuous))
    }

    private var icon: String {
        switch tone {
        case .info: return "info.circle"
        case .warning: return "wifi.slash"
        case .success: return "checkmark.circle"
        }
    }

    private var color: Color {
        switch tone {
        case .info: return FinzTheme.gold
        case .warning: return FinzTheme.saffron
        case .success: return FinzTheme.positive
        }
    }
}

struct SectionLabel: View {
    let title: String
    var body: some View {
        Text(title.uppercased())
            .font(.caption.weight(.semibold))
            .tracking(0.8)
            .foregroundStyle(.secondary)
    }
}
