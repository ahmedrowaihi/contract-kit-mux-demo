import Foundation

public struct UpdateLiveStreamNewAssetSettingsStaticRenditionsRequest: Codable {
    public let staticRenditions: [CreateStaticRenditionRequest]

    public init(
        staticRenditions: [CreateStaticRenditionRequest]
    ) {
        self.staticRenditions = staticRenditions
    }

    enum CodingKeys: String, CodingKey {
        case staticRenditions = "static_renditions"
    }
}
