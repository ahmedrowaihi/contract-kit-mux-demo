import Foundation

public struct DRMConfiguration: Codable {
    public let id: String

    public init(
        id: String
    ) {
        self.id = id
    }
}
