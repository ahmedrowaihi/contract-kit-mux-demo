import Foundation

public struct SourceRequired: Codable {
    public let via: SourceRequired_Via

    public init(
        via: SourceRequired_Via
    ) {
        self.via = via
    }
}
