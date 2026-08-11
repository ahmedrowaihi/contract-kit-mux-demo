import Foundation

public struct WebhookSummarizeJob_Parameters_OutputSteering: Codable {
    public let tagTaxonomy: WebhookSummarizeJob_Parameters_OutputSteering_TagTaxonomy?
    public let summaryStyle: WebhookSummarizeJob_Parameters_OutputSteering_SummaryStyle?
    public let audience: String?
    public let brandTerms: [String]?

    public init(
        tagTaxonomy: WebhookSummarizeJob_Parameters_OutputSteering_TagTaxonomy? = nil,
        summaryStyle: WebhookSummarizeJob_Parameters_OutputSteering_SummaryStyle? = nil,
        audience: String? = nil,
        brandTerms: [String]? = nil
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
