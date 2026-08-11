import Foundation

public struct WebhookGenerateChaptersJob_Parameters_OutputSteering: Codable {
    public let chapterStyle: WebhookGenerateChaptersJob_Parameters_OutputSteering_ChapterStyle?
    public let chapterGranularity: WebhookGenerateChaptersJob_Parameters_OutputSteering_ChapterGranularity?
    public let audience: String?
    public let brandTerms: [String]?

    public init(
        chapterStyle: WebhookGenerateChaptersJob_Parameters_OutputSteering_ChapterStyle? = nil,
        chapterGranularity: WebhookGenerateChaptersJob_Parameters_OutputSteering_ChapterGranularity? = nil,
        audience: String? = nil,
        brandTerms: [String]? = nil
    ) {
        self.chapterStyle = chapterStyle
        self.chapterGranularity = chapterGranularity
        self.audience = audience
        self.brandTerms = brandTerms
    }

    enum CodingKeys: String, CodingKey {
        case chapterStyle = "chapter_style"
        case chapterGranularity = "chapter_granularity"
        case audience
        case brandTerms = "brand_terms"
    }
}
