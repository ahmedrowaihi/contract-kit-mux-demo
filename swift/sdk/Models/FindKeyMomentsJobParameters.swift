import Foundation

public struct FindKeyMomentsJobParameters: Codable {
    public let assetId: String
    public let maxMoments: Int?
    public let targetDurationMs: FindKeyMomentsJobParameters_TargetDurationMs?
    public let outputSteering: FindKeyMomentsOutputSteering?

    public init(
        assetId: String,
        maxMoments: Int? = nil,
        targetDurationMs: FindKeyMomentsJobParameters_TargetDurationMs? = nil,
        outputSteering: FindKeyMomentsOutputSteering? = nil
    ) {
        self.assetId = assetId
        self.maxMoments = maxMoments
        self.targetDurationMs = targetDurationMs
        self.outputSteering = outputSteering
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case maxMoments = "max_moments"
        case targetDurationMs = "target_duration_ms"
        case outputSteering = "output_steering"
    }
}
