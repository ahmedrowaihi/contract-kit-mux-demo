import Foundation

public struct OutputSteeringTaxonomy: Codable {
    public let name: String?
    public let values: [OutputSteeringTaxonomyValue]
    public let allowOther: Bool

    public init(
        name: String? = nil,
        values: [OutputSteeringTaxonomyValue],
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
