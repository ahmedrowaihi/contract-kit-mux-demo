import Foundation

public struct SummarizeBindingParameters: Codable {
    public let tone: SummarizeBindingParameters_Tone?
    public let outputSteering: SummarizeOutputSteering?
    public let promptOverrides: SummarizeBindingParameters_PromptOverrides?
    public let titleLength: Int?
    public let descriptionLength: Int?
    public let tagCount: Int?
    public let languageCode: String?
    public let outputLanguageCode: String?
    public let updateAssetMeta: Bool?

    public init(
        tone: SummarizeBindingParameters_Tone? = nil,
        outputSteering: SummarizeOutputSteering? = nil,
        promptOverrides: SummarizeBindingParameters_PromptOverrides? = nil,
        titleLength: Int? = nil,
        descriptionLength: Int? = nil,
        tagCount: Int? = nil,
        languageCode: String? = nil,
        outputLanguageCode: String? = nil,
        updateAssetMeta: Bool? = nil
    ) {
        self.tone = tone
        self.outputSteering = outputSteering
        self.promptOverrides = promptOverrides
        self.titleLength = titleLength
        self.descriptionLength = descriptionLength
        self.tagCount = tagCount
        self.languageCode = languageCode
        self.outputLanguageCode = outputLanguageCode
        self.updateAssetMeta = updateAssetMeta
    }

    enum CodingKeys: String, CodingKey {
        case tone
        case outputSteering = "output_steering"
        case promptOverrides = "prompt_overrides"
        case titleLength = "title_length"
        case descriptionLength = "description_length"
        case tagCount = "tag_count"
        case languageCode = "language_code"
        case outputLanguageCode = "output_language_code"
        case updateAssetMeta = "update_asset_meta"
    }
}
