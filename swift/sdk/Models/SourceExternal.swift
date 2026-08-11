import Foundation

public struct SourceExternal: Codable {
    public let via: SourceExternal_Via

    public init(
        via: SourceExternal_Via
    ) {
        self.via = via
    }
}
