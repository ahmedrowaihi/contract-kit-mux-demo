import Foundation

public struct GenerateChaptersJobParameters: Codable {
    public let assetId: String
    public let languageCode: String?
    public let outputLanguageCode: String?
    public let promptOverrides: GenerateChaptersJobParameters_PromptOverrides?

    public init(
        assetId: String,
        languageCode: String? = nil,
        outputLanguageCode: String? = nil,
        promptOverrides: GenerateChaptersJobParameters_PromptOverrides? = nil
    ) {
        self.assetId = assetId
        self.languageCode = languageCode
        self.outputLanguageCode = outputLanguageCode
        self.promptOverrides = promptOverrides
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case languageCode = "language_code"
        case outputLanguageCode = "output_language_code"
        case promptOverrides = "prompt_overrides"
    }
}
