import Foundation

public struct GenerateChaptersBindingParameters: Codable {
    public let languageCode: String?
    public let outputLanguageCode: String?
    public let outputSteering: GenerateChaptersOutputSteering?
    public let promptOverrides: GenerateChaptersBindingParameters_PromptOverrides?

    public init(
        languageCode: String? = nil,
        outputLanguageCode: String? = nil,
        outputSteering: GenerateChaptersOutputSteering? = nil,
        promptOverrides: GenerateChaptersBindingParameters_PromptOverrides? = nil
    ) {
        self.languageCode = languageCode
        self.outputLanguageCode = outputLanguageCode
        self.outputSteering = outputSteering
        self.promptOverrides = promptOverrides
    }

    enum CodingKeys: String, CodingKey {
        case languageCode = "language_code"
        case outputLanguageCode = "output_language_code"
        case outputSteering = "output_steering"
        case promptOverrides = "prompt_overrides"
    }
}
