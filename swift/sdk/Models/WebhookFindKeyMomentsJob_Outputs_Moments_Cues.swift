import Foundation

public struct WebhookFindKeyMomentsJob_Outputs_Moments_Cues: Codable {
    public let startMs: Double
    public let endMs: Double
    public let text: String

    public init(
        startMs: Double,
        endMs: Double,
        text: String
    ) {
        self.startMs = startMs
        self.endMs = endMs
        self.text = text
    }

    enum CodingKeys: String, CodingKey {
        case startMs = "start_ms"
        case endMs = "end_ms"
        case text
    }
}
