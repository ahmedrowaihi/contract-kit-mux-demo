import Foundation

public struct WebhookDirectUpload_NewAssetSettings_Inputs_GeneratedSubtitles: Codable {
    public let name: String?
    public let passthrough: String?
    public let languageCode: WebhookDirectUpload_NewAssetSettings_Inputs_GeneratedSubtitles_LanguageCode?

    public init(
        name: String? = nil,
        passthrough: String? = nil,
        languageCode: WebhookDirectUpload_NewAssetSettings_Inputs_GeneratedSubtitles_LanguageCode? = nil
    ) {
        self.name = name
        self.passthrough = passthrough
        self.languageCode = languageCode
    }

    enum CodingKeys: String, CodingKey {
        case name
        case passthrough
        case languageCode = "language_code"
    }
}
