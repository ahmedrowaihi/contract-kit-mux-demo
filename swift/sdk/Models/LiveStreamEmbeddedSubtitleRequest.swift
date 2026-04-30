import Foundation

public struct LiveStreamEmbeddedSubtitleRequest: Codable {
    public let name: String?
    public let passthrough: String?
    public let languageCode: String?
    public let languageChannel: LiveStreamEmbeddedSubtitleRequest_LanguageChannel?

    public init(
        name: String? = nil,
        passthrough: String? = nil,
        languageCode: String? = nil,
        languageChannel: LiveStreamEmbeddedSubtitleRequest_LanguageChannel? = nil
    ) {
        self.name = name
        self.passthrough = passthrough
        self.languageCode = languageCode
        self.languageChannel = languageChannel
    }

    enum CodingKeys: String, CodingKey {
        case name
        case passthrough
        case languageCode = "language_code"
        case languageChannel = "language_channel"
    }
}
