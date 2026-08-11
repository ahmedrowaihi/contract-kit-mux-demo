import Foundation

public struct SourceMuxApiRequestShotsParams: Codable {
    public let imageSource: SourceMuxApiRequestShotsParams_ImageSource?

    public init(
        imageSource: SourceMuxApiRequestShotsParams_ImageSource? = nil
    ) {
        self.imageSource = imageSource
    }

    enum CodingKeys: String, CodingKey {
        case imageSource = "image_source"
    }
}
