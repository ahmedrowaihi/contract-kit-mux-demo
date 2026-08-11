import Foundation

public struct WebhookSummarizeJob_Parameters_OutputSteering_TagTaxonomy_Values: Codable {
    public let label: String
    public let description: String?
    public let aliases: [String]?

    public init(
        label: String,
        description: String? = nil,
        aliases: [String]? = nil
    ) {
        self.label = label
        self.description = description
        self.aliases = aliases
    }
}
