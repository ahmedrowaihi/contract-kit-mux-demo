import Foundation

public struct AssetGeneratedSubtitleSettings: Codable {
    public let name: String?
    public let passthrough: String?
    public let languageCode: AssetGeneratedSubtitleSettings_LanguageCode?

    public init(
        name: String? = nil,
        passthrough: String? = nil,
        languageCode: AssetGeneratedSubtitleSettings_LanguageCode? = nil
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
