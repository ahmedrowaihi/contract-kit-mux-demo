import Foundation

public struct WebhookModerateJob_Outputs_MaxScores: Codable {
    public let sexual: Double
    public let violence: Double

    public init(
        sexual: Double,
        violence: Double
    ) {
        self.sexual = sexual
        self.violence = violence
    }
}
