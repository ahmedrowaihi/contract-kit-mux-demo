import Foundation

public struct WebhookSummarizeJob_Parameters: Codable {
    public let assetId: String
    public let tone: WebhookSummarizeJob_Parameters_Tone?
    public let promptOverrides: WebhookSummarizeJob_Parameters_PromptOverrides?
    public let titleLength: Int?
    public let descriptionLength: Int?
    public let tagCount: Int?
    public let languageCode: String?
    public let outputLanguageCode: String?

    public init(
        assetId: String,
        tone: WebhookSummarizeJob_Parameters_Tone? = nil,
        promptOverrides: WebhookSummarizeJob_Parameters_PromptOverrides? = nil,
        titleLength: Int? = nil,
        descriptionLength: Int? = nil,
        tagCount: Int? = nil,
        languageCode: String? = nil,
        outputLanguageCode: String? = nil
    ) {
        self.assetId = assetId
        self.tone = tone
        self.promptOverrides = promptOverrides
        self.titleLength = titleLength
        self.descriptionLength = descriptionLength
        self.tagCount = tagCount
        self.languageCode = languageCode
        self.outputLanguageCode = outputLanguageCode
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case tone
        case promptOverrides = "prompt_overrides"
        case titleLength = "title_length"
        case descriptionLength = "description_length"
        case tagCount = "tag_count"
        case languageCode = "language_code"
        case outputLanguageCode = "output_language_code"
    }
}
