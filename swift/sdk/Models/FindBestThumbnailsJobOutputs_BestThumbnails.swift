import Foundation

public struct FindBestThumbnailsJobOutputs_BestThumbnails: Codable {
    public let timestampMs: Int
    public let subscores: FindBestThumbnailsJobOutputs_BestThumbnails_Subscores
    public let overall: Double
    public let description: String
    public let altText: String?

    public init(
        timestampMs: Int,
        subscores: FindBestThumbnailsJobOutputs_BestThumbnails_Subscores,
        overall: Double,
        description: String,
        altText: String? = nil
    ) {
        self.timestampMs = timestampMs
        self.subscores = subscores
        self.overall = overall
        self.description = description
        self.altText = altText
    }

    enum CodingKeys: String, CodingKey {
        case timestampMs = "timestamp_ms"
        case subscores
        case overall
        case description
        case altText = "alt_text"
    }
}
