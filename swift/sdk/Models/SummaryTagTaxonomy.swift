import Foundation

public struct SummaryTagTaxonomy: Codable {
    public let name: String?
    public let values: [SummaryTagTaxonomy_Values]
    public let allowOther: Bool

    public init(
        name: String? = nil,
        values: [SummaryTagTaxonomy_Values],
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
