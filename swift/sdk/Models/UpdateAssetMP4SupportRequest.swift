import Foundation

public struct UpdateAssetMP4SupportRequest: Codable {
    public let mp4Support: UpdateAssetMP4SupportRequest_Mp4Support

    public init(
        mp4Support: UpdateAssetMP4SupportRequest_Mp4Support
    ) {
        self.mp4Support = mp4Support
    }

    enum CodingKeys: String, CodingKey {
        case mp4Support = "mp4_support"
    }
}
