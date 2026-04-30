import Foundation

public struct WebhookModerateJob_Outputs_ThumbnailScores: Codable {
    public let time: Double?
    public let sexual: Double
    public let violence: Double

    public init(
        time: Double? = nil,
        sexual: Double,
        violence: Double
    ) {
        self.time = time
        self.sexual = sexual
        self.violence = violence
    }
}
