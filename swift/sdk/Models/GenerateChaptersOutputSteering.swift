import Foundation

public struct GenerateChaptersOutputSteering: Codable {
    public let chapterStyle: ChapterStyle?
    public let chapterGranularity: ChapterGranularity?
    public let audience: String?
    public let brandTerms: OutputSteeringBrandTerms?

    public init(
        chapterStyle: ChapterStyle? = nil,
        chapterGranularity: ChapterGranularity? = nil,
        audience: String? = nil,
        brandTerms: OutputSteeringBrandTerms? = nil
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
