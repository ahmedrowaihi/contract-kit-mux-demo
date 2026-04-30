import Foundation

public struct UpdateAssetTrackResponse: Codable {
    public let data: Track

    public init(
        data: Track
    ) {
        self.data = data
    }
}
