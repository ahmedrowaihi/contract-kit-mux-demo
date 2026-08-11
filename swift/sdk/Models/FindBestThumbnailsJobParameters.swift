import Foundation

public struct FindBestThumbnailsJobParameters: Codable {
    public let assetId: String
    public let maxThumbnails: Int?
    public let outputSteering: FindBestThumbnailsOutputSteering?

    public init(
        assetId: String,
        maxThumbnails: Int? = nil,
        outputSteering: FindBestThumbnailsOutputSteering? = nil
    ) {
        self.assetId = assetId
        self.maxThumbnails = maxThumbnails
        self.outputSteering = outputSteering
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case maxThumbnails = "max_thumbnails"
        case outputSteering = "output_steering"
    }
}
