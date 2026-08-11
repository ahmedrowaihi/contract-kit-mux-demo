import Foundation

public struct WebhookSummarizeJob_Parameters_OutputSteering_TagTaxonomy: Codable {
    public let name: String?
    public let values: [WebhookSummarizeJob_Parameters_OutputSteering_TagTaxonomy_Values]
    public let allowOther: Bool

    public init(
        name: String? = nil,
        values: [WebhookSummarizeJob_Parameters_OutputSteering_TagTaxonomy_Values],
        allowOther: Bool
    ) {
        self.name = name
        self.values = values
        self.allowOther = allowOther
    }

    enum CodingKeys: String, CodingKey {
        case name
        case values
        case allowOther = "allow_other"
    }
}
