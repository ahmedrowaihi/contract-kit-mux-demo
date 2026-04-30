import Foundation

public struct UpdateAssetTrackRequest: Codable {
    public let languageCode: String?
    public let name: String?
    public let closedCaptions: Bool?
    public let passthrough: String?

    public init(
        languageCode: String? = nil,
        name: String? = nil,
        closedCaptions: Bool? = nil,
        passthrough: String? = nil
    ) {
        self.languageCode = languageCode
        self.name = name
        self.closedCaptions = closedCaptions
        self.passthrough = passthrough
    }

    enum CodingKeys: String, CodingKey {
        case languageCode = "language_code"
        case name
        case closedCaptions = "closed_captions"
        case passthrough
    }
}
