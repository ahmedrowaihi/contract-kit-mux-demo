import Foundation

public struct WebhookSummarizeJob_Parameters_PromptOverrides: Codable {
    public let task: String?
    public let title: String?
    public let description: String?
    public let keywords: String?
    public let qualityGuidelines: String?

    public init(
        task: String? = nil,
        title: String? = nil,
        description: String? = nil,
        keywords: String? = nil,
        qualityGuidelines: String? = nil
    ) {
        self.task = task
        self.title = title
        self.description = description
        self.keywords = keywords
        self.qualityGuidelines = qualityGuidelines
    }

    enum CodingKeys: String, CodingKey {
        case task
        case title
        case description
        case keywords
        case qualityGuidelines = "quality_guidelines"
    }
}
