import Foundation

public struct WebhookFindKeyMomentsJob_Parameters: Codable {
    public let assetId: String
    public let maxMoments: Int?
    public let targetDurationMs: WebhookFindKeyMomentsJob_Parameters_TargetDurationMs?
    public let outputSteering: WebhookFindKeyMomentsJob_Parameters_OutputSteering?

    public init(
        assetId: String,
        maxMoments: Int? = nil,
        targetDurationMs: WebhookFindKeyMomentsJob_Parameters_TargetDurationMs? = nil,
        outputSteering: WebhookFindKeyMomentsJob_Parameters_OutputSteering? = nil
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
