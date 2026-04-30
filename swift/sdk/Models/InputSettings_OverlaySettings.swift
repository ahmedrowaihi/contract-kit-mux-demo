import Foundation

public struct InputSettings_OverlaySettings: Codable {
    public let verticalAlign: InputSettings_OverlaySettings_VerticalAlign?
    public let verticalMargin: String?
    public let horizontalAlign: InputSettings_OverlaySettings_HorizontalAlign?
    public let horizontalMargin: String?
    public let width: String?
    public let height: String?
    public let opacity: String?

    public init(
        verticalAlign: InputSettings_OverlaySettings_VerticalAlign? = nil,
        verticalMargin: String? = nil,
        horizontalAlign: InputSettings_OverlaySettings_HorizontalAlign? = nil,
        horizontalMargin: String? = nil,
        width: String? = nil,
        height: String? = nil,
        opacity: String? = nil
    ) {
        self.verticalAlign = verticalAlign
        self.verticalMargin = verticalMargin
        self.horizontalAlign = horizontalAlign
        self.horizontalMargin = horizontalMargin
        self.width = width
        self.height = height
        self.opacity = opacity
    }

    enum CodingKeys: String, CodingKey {
        case verticalAlign = "vertical_align"
        case verticalMargin = "vertical_margin"
        case horizontalAlign = "horizontal_align"
        case horizontalMargin = "horizontal_margin"
        case width
        case height
        case opacity
    }
}
