import SwiftUI
import UIKit

enum FinzTheme {
    static let accent = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.35, green: 0.78, blue: 0.74, alpha: 1)
            : UIColor(red: 0.07, green: 0.45, blue: 0.43, alpha: 1)
    })
    static let canvas = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.07, green: 0.08, blue: 0.09, alpha: 1)
            : UIColor(red: 0.95, green: 0.96, blue: 0.97, alpha: 1)
    })
    static let surface = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.12, green: 0.13, blue: 0.15, alpha: 1)
            : UIColor.white
    })
    static let surfaceRaised = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.16, green: 0.17, blue: 0.20, alpha: 1)
            : UIColor(red: 0.98, green: 0.98, blue: 0.99, alpha: 1)
    })
    static let hairline = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor.white.withAlphaComponent(0.10)
            : UIColor.black.withAlphaComponent(0.08)
    })
    static let primaryText = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.96, green: 0.97, blue: 0.98, alpha: 1)
            : UIColor(red: 0.08, green: 0.09, blue: 0.11, alpha: 1)
    })
    static let secondaryText = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.70, green: 0.73, blue: 0.76, alpha: 1)
            : UIColor(red: 0.35, green: 0.38, blue: 0.42, alpha: 1)
    })
    static let positive = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.40, green: 0.78, blue: 0.55, alpha: 1)
            : UIColor(red: 0.12, green: 0.50, blue: 0.32, alpha: 1)
    })
    static let negative = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.95, green: 0.48, blue: 0.45, alpha: 1)
            : UIColor(red: 0.72, green: 0.22, blue: 0.20, alpha: 1)
    })
    static let warning = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.95, green: 0.72, blue: 0.35, alpha: 1)
            : UIColor(red: 0.62, green: 0.40, blue: 0.08, alpha: 1)
    })
    static let onAccent = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.05, green: 0.10, blue: 0.10, alpha: 1)
            : UIColor.white
    })
    /// Filled controls. Dark mode uses a deeper teal so white labels meet WCAG AA.
    static let accentFill = Color(uiColor: UIColor { trait in
        trait.userInterfaceStyle == .dark
            ? UIColor(red: 0.055, green: 0.420, blue: 0.400, alpha: 1)
            : UIColor(red: 0.07, green: 0.45, blue: 0.43, alpha: 1)
    })
    static let onAccentFill = Color.white

    static let spaceXS: CGFloat = 4
    static let spaceS: CGFloat = 8
    static let spaceM: CGFloat = 12
    static let spaceL: CGFloat = 16
    static let spaceXL: CGFloat = 24
    static let radiusS: CGFloat = 10
    static let radiusM: CGFloat = 16
    static let radiusL: CGFloat = 22
    static let minTarget: CGFloat = 44
}

enum AppearanceMode: String, CaseIterable, Identifiable {
    case system, light, dark
    var id: String { rawValue }
    var title: String {
        switch self {
        case .system: return "System"
        case .light: return "Light"
        case .dark: return "Dark"
        }
    }
    var colorScheme: ColorScheme? {
        switch self {
        case .system: return nil
        case .light: return .light
        case .dark: return .dark
        }
    }
}

struct FinzCard<Content: View>: View {
    var padding: CGFloat = FinzTheme.spaceL
    var fillHeight: Bool = false
    @ViewBuilder var content: () -> Content

    var body: some View {
        content()
            .padding(padding)
            .frame(maxWidth: .infinity, maxHeight: fillHeight ? .infinity : nil, alignment: .topLeading)
            .background(FinzTheme.surface, in: RoundedRectangle(cornerRadius: FinzTheme.radiusM, style: .continuous))
            .overlay(
                RoundedRectangle(cornerRadius: FinzTheme.radiusM, style: .continuous)
                    .stroke(FinzTheme.hairline, lineWidth: 1)
            )
    }
}

struct MoneyText: View {
    let minor: Int64
    var currency: String = "INR"
    var signed: Bool = false
    var font: Font = .body
    var weight: Font.Weight = .semibold
    var color: Color = FinzTheme.primaryText

    var body: some View {
        Text(MoneyFormat.string(minor: minor, currency: currency, signed: signed))
            .font(font.weight(weight))
            .monospacedDigit()
            .foregroundStyle(color)
            .minimumScaleFactor(0.55)
            .lineLimit(2)
            .multilineTextAlignment(.leading)
            .layoutPriority(1)
            .accessibilityLabel(MoneyFormat.string(minor: minor, currency: currency, signed: signed))
    }
}

struct StatusBanner: View {
    let text: String
    var tone: Tone = .info

    enum Tone { case info, warning, success }

    var body: some View {
        HStack(alignment: .top, spacing: FinzTheme.spaceS) {
            Image(systemName: icon)
                .font(.body.weight(.semibold))
            Text(text)
                .font(.subheadline)
                .fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 0)
        }
        .foregroundStyle(color)
        .padding(FinzTheme.spaceM)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(color.opacity(0.12), in: RoundedRectangle(cornerRadius: FinzTheme.radiusS, style: .continuous))
        .accessibilityElement(children: .combine)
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
        case .info: return FinzTheme.accent
        case .warning: return FinzTheme.warning
        case .success: return FinzTheme.positive
        }
    }
}

struct SectionLabel: View {
    let title: String
    var body: some View {
        Text(title)
            .font(.subheadline.weight(.semibold))
            .foregroundStyle(FinzTheme.secondaryText)
    }
}

struct EmptyState: View {
    let title: String
    let detail: String
    var systemImage: String = "tray"

    var body: some View {
        VStack(alignment: .leading, spacing: FinzTheme.spaceS) {
            Image(systemName: systemImage)
                .font(.title2)
                .foregroundStyle(FinzTheme.accent)
            Text(title)
                .font(.headline)
                .foregroundStyle(FinzTheme.primaryText)
            Text(detail)
                .font(.subheadline)
                .foregroundStyle(FinzTheme.secondaryText)
                .fixedSize(horizontal: false, vertical: true)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.vertical, FinzTheme.spaceS)
    }
}

struct MetricTile: View {
    let title: String
    let minor: Int64
    var currency: String = "INR"

    var body: some View {
        VStack(alignment: .leading, spacing: FinzTheme.spaceXS) {
            Text(title)
                .font(.caption)
                .foregroundStyle(FinzTheme.secondaryText)
            MoneyText(minor: minor, currency: currency, font: .headline)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

struct FilterChip: View {
    let title: String
    let selected: Bool
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            Text(title)
                .font(.subheadline.weight(.medium))
                .lineLimit(2)
                .multilineTextAlignment(.center)
                .padding(.horizontal, 12)
                .padding(.vertical, 8)
                .frame(minHeight: FinzTheme.minTarget)
                .background(selected ? FinzTheme.accent : FinzTheme.surfaceRaised, in: Capsule())
                .foregroundStyle(selected ? FinzTheme.onAccent : FinzTheme.primaryText)
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(selected ? .isSelected : [])
    }
}

enum CategoryIcon {
    static func symbol(for category: String?) -> String {
        switch (category ?? "").lowercased() {
        case "food": return "fork.knife"
        case "groceries": return "cart"
        case "transport": return "car"
        case "rent": return "house"
        case "utilities": return "bolt"
        case "shopping": return "bag"
        case "health": return "cross.case"
        case "entertainment": return "play.rectangle"
        case "emi": return "calendar"
        case "salary": return "banknote"
        case "deposit interest": return "percent"
        case "deposit principal": return "arrow.left.arrow.right"
        case "miscellaneous / unaccounted": return "slider.horizontal.3"
        case "transfer": return "arrow.left.arrow.right"
        default: return "circle.grid.2x2"
        }
    }
}

struct ProgressTrack: View {
    let value: Double
    var tint: Color = FinzTheme.accent

    var body: some View {
        GeometryReader { geo in
            ZStack(alignment: .leading) {
                Capsule().fill(FinzTheme.hairline)
                Capsule()
                    .fill(tint)
                    .frame(width: max(8, geo.size.width * min(max(value, 0), 1)))
            }
        }
        .frame(height: 8)
        .accessibilityValue("\(Int((min(max(value, 0), 1) * 100).rounded())) percent")
    }
}

struct UnhyphenatedText: UIViewRepresentable {
    let text: String
    var textStyle: UIFont.TextStyle = .body
    var weight: UIFont.Weight = .medium
    var color: UIColor
    var lineLimit: Int = 5

    func makeUIView(context: Context) -> UILabel {
        let label = UILabel()
        label.numberOfLines = lineLimit
        label.lineBreakMode = lineLimit == 1 ? .byTruncatingTail : .byWordWrapping
        label.setContentHuggingPriority(.required, for: .vertical)
        label.setContentCompressionResistancePriority(.required, for: .vertical)
        label.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
        return label
    }

    func updateUIView(_ label: UILabel, context: Context) {
        let font = UIFontMetrics(forTextStyle: textStyle).scaledFont(for: UIFont.systemFont(ofSize: UIFont.preferredFont(forTextStyle: textStyle).pointSize, weight: weight))
        let paragraph = NSMutableParagraphStyle()
        paragraph.hyphenationFactor = 0
        paragraph.lineBreakMode = lineLimit == 1 ? .byTruncatingTail : .byWordWrapping
        label.attributedText = NSAttributedString(string: text, attributes: [
            .font: font,
            .foregroundColor: color,
            .paragraphStyle: paragraph
        ])
        label.numberOfLines = lineLimit
        label.adjustsFontForContentSizeCategory = true
    }

    func sizeThatFits(_ proposal: ProposedViewSize, uiView: UILabel, context: Context) -> CGSize? {
        let width = max(proposal.width ?? 320, 1)
        uiView.preferredMaxLayoutWidth = width
        let size = uiView.sizeThatFits(CGSize(width: width, height: .greatestFiniteMagnitude))
        return CGSize(width: width, height: max(ceil(size.height), 1))
    }
}

struct ChipWrapLayout: Layout {
    var spacing: CGFloat

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let maxWidth = proposal.width ?? .infinity
        var x: CGFloat = 0
        var y: CGFloat = 0
        var rowHeight: CGFloat = 0
        var width: CGFloat = 0
        for subview in subviews {
            let size = subview.sizeThatFits(.unspecified)
            if x > 0 && x + size.width > maxWidth {
                x = 0
                y += rowHeight + spacing
                rowHeight = 0
            }
            rowHeight = max(rowHeight, size.height)
            x += size.width + spacing
            width = max(width, min(maxWidth, x - spacing))
        }
        return CGSize(width: proposal.width ?? width, height: y + rowHeight)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var x = bounds.minX
        var y = bounds.minY
        var rowHeight: CGFloat = 0
        for subview in subviews {
            let size = subview.sizeThatFits(.unspecified)
            if x > bounds.minX && x + size.width > bounds.maxX {
                x = bounds.minX
                y += rowHeight + spacing
                rowHeight = 0
            }
            subview.place(at: CGPoint(x: x, y: y), proposal: ProposedViewSize(size))
            rowHeight = max(rowHeight, size.height)
            x += size.width + spacing
        }
    }
}

struct EqualHeightRow: Layout {
    var spacing: CGFloat = FinzTheme.spaceL

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let count = CGFloat(max(subviews.count, 1))
        let width = proposal.width ?? 0
        let childWidth = max(0, (width - spacing * (count - 1)) / count)
        var height: CGFloat = 0
        for subview in subviews {
            let size = subview.sizeThatFits(ProposedViewSize(width: childWidth, height: nil))
            height = max(height, size.height)
        }
        return CGSize(width: width, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let count = CGFloat(max(subviews.count, 1))
        let childWidth = max(0, (bounds.width - spacing * (count - 1)) / count)
        var x = bounds.minX
        for subview in subviews {
            subview.place(
                at: CGPoint(x: x, y: bounds.minY),
                proposal: ProposedViewSize(width: childWidth, height: bounds.height)
            )
            x += childWidth + spacing
        }
    }
}

struct FinzScreenBackground: ViewModifier {
    func body(content: Content) -> some View {
        content
            .background(FinzTheme.canvas.ignoresSafeArea())
    }
}

extension View {
    func finzScreen() -> some View {
        modifier(FinzScreenBackground())
    }

    func finzProminentButton() -> some View {
        self
            .buttonStyle(.borderedProminent)
            .tint(FinzTheme.accentFill)
    }
}
