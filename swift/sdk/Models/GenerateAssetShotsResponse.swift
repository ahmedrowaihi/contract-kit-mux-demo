import Foundation

public struct GenerateAssetShotsResponse: Codable {
    public let data: AssetShots

    public init(
        data: AssetShots
    ) {
        self.data = data
    }
}
