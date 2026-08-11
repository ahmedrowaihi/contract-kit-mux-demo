import Foundation

public struct FindBestThumbnailsBindingParameters: Codable {
    public let maxThumbnails: Int?
    public let outputSteering: FindBestThumbnailsOutputSteering?

    public init(
        maxThumbnails: Int? = nil,
        outputSteering: FindBestThumbnailsOutputSteering? = nil
    ) {
        self.maxThumbnails = maxThumbnails
        self.outputSteering = outputSteering
    }

    enum CodingKeys: String, CodingKey {
        case maxThumbnails = "max_thumbnails"
        case outputSteering = "output_steering"
    }
}
