import Foundation

public struct CreateFindBestThumbnailsJobRequest: Codable {
    public let passthrough: String?
    public let parameters: FindBestThumbnailsJobParameters

    public init(
        passthrough: String? = nil,
        parameters: FindBestThumbnailsJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
