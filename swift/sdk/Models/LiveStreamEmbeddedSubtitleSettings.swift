import Foundation

public struct LiveStreamEmbeddedSubtitleSettings: Codable {
    public let name: String
    public let passthrough: String?
    public let languageCode: String
    public let languageChannel: LiveStreamEmbeddedSubtitleSettings_LanguageChannel

    public init(
        name: String,
        passthrough: String? = nil,
        languageCode: String,
        languageChannel: LiveStreamEmbeddedSubtitleSettings_LanguageChannel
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
