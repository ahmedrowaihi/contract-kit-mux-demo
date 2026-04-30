import Foundation

public struct WebhookGenerateChaptersJob_Parameters: Codable {
    public let assetId: String
    public let languageCode: String?
    public let outputLanguageCode: String?
    public let promptOverrides: WebhookGenerateChaptersJob_Parameters_PromptOverrides?

    public init(
        assetId: String,
        languageCode: String? = nil,
        outputLanguageCode: String? = nil,
        promptOverrides: WebhookGenerateChaptersJob_Parameters_PromptOverrides? = nil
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
