import Foundation

public struct SourceWorkflow: Codable {
    public let via: SourceWorkflow_Via
    public let binding: String

    public init(
        via: SourceWorkflow_Via,
        binding: String
    ) {
        self.via = via
        self.binding = binding
    }
}
