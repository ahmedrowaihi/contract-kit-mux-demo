import Foundation

public struct GetAssetShotsResponse: Codable {
    public let data: AssetShots

    public init(
        data: AssetShots
    ) {
        self.data = data
    }
}
