import Foundation

public struct WebhookLiveStream_EmbeddedSubtitles: Codable {
    public let name: String
    public let passthrough: String?
    public let languageCode: String
    public let languageChannel: WebhookLiveStream_EmbeddedSubtitles_LanguageChannel

    public init(
        name: String,
        passthrough: String? = nil,
        languageCode: String,
        languageChannel: WebhookLiveStream_EmbeddedSubtitles_LanguageChannel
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
