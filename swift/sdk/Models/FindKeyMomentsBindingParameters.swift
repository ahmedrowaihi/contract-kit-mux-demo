import Foundation

public struct FindKeyMomentsBindingParameters: Codable {
    public let maxMoments: Int?
    public let targetDurationMs: FindKeyMomentsBindingParameters_TargetDurationMs?
    public let outputSteering: FindKeyMomentsOutputSteering?

    public init(
        maxMoments: Int? = nil,
        targetDurationMs: FindKeyMomentsBindingParameters_TargetDurationMs? = nil,
        outputSteering: FindKeyMomentsOutputSteering? = nil
    ) {
        self.maxMoments = maxMoments
        self.targetDurationMs = targetDurationMs
        self.outputSteering = outputSteering
    }

    enum CodingKeys: String, CodingKey {
        case maxMoments = "max_moments"
        case targetDurationMs = "target_duration_ms"
        case outputSteering = "output_steering"
    }
}
