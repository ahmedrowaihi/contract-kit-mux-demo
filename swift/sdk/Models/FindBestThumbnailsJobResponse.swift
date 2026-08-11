import Foundation

public struct FindBestThumbnailsJobResponse: Codable {
    public let data: FindBestThumbnailsJob

    public init(
        data: FindBestThumbnailsJob
    ) {
        self.data = data
    }
}
