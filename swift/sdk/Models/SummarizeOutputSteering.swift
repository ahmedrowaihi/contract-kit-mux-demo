import Foundation

public struct SummarizeOutputSteering: Codable {
    public let tagTaxonomy: SummaryTagTaxonomy?
    public let summaryStyle: SummaryStyle?
    public let audience: String?
    public let brandTerms: OutputSteeringBrandTerms?

    public init(
        tagTaxonomy: SummaryTagTaxonomy? = nil,
        summaryStyle: SummaryStyle? = nil,
        audience: String? = nil,
        brandTerms: OutputSteeringBrandTerms? = nil
    ) {
        self.tagTaxonomy = tagTaxonomy
        self.summaryStyle = summaryStyle
        self.audience = audience
        self.brandTerms = brandTerms
    }

    enum CodingKeys: String, CodingKey {
        case tagTaxonomy = "tag_taxonomy"
        case summaryStyle = "summary_style"
        case audience
        case brandTerms = "brand_terms"
    }
}
