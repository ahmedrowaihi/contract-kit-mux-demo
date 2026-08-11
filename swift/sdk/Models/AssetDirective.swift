import Foundation

public struct AssetDirective: Codable {
    public let id: String

    public init(
        id: String
    ) {
        self.id = id
    }
}
