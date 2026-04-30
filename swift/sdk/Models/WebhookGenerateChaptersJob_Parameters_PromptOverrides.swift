import Foundation

public struct WebhookGenerateChaptersJob_Parameters_PromptOverrides: Codable {
    public let task: String?
    public let outputFormat: String?
    public let chapterGuidelines: String?
    public let titleGuidelines: String?

    public init(
        task: String? = nil,
        outputFormat: String? = nil,
        chapterGuidelines: String? = nil,
        titleGuidelines: String? = nil
    ) {
        self.task = task
        self.outputFormat = outputFormat
        self.chapterGuidelines = chapterGuidelines
        self.titleGuidelines = titleGuidelines
    }

    enum CodingKeys: String, CodingKey {
        case task
        case outputFormat = "output_format"
        case chapterGuidelines = "chapter_guidelines"
        case titleGuidelines = "title_guidelines"
    }
}
