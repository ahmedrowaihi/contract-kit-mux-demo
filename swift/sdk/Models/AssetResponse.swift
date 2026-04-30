import Foundation

public struct AssetResponse: Codable {
    public let data: Asset

    public init(
        data: Asset
    ) {
        self.data = data
    }
}
