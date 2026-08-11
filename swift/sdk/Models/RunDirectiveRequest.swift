import Foundation

public struct RunDirectiveRequest: Codable {
    public let assetId: String

    public init(
        assetId: String
    ) {
        self.assetId = assetId
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
    }
}
