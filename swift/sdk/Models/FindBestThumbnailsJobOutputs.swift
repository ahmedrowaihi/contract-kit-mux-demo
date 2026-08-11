import Foundation

public struct FindBestThumbnailsJobOutputs: Codable {
    public let bestThumbnails: [FindBestThumbnailsJobOutputs_BestThumbnails]

    public init(
        bestThumbnails: [FindBestThumbnailsJobOutputs_BestThumbnails]
    ) {
        self.bestThumbnails = bestThumbnails
    }

    enum CodingKeys: String, CodingKey {
        case bestThumbnails = "best_thumbnails"
    }
}
