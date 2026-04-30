import Foundation

public struct FindKeyMomentsJobParameters: Codable {
    public let assetId: String
    public let maxMoments: Int?
    public let targetDurationMs: FindKeyMomentsJobParameters_TargetDurationMs?

    public init(
        assetId: String,
        maxMoments: Int? = nil,
        targetDurationMs: FindKeyMomentsJobParameters_TargetDurationMs? = nil
    ) {
        self.assetId = assetId
        self.maxMoments = maxMoments
        self.targetDurationMs = targetDurationMs
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case maxMoments = "max_moments"
        case targetDurationMs = "target_duration_ms"
    }
}
