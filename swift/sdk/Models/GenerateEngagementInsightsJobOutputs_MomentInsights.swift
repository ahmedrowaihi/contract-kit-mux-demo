import Foundation

public struct GenerateEngagementInsightsJobOutputs_MomentInsights: Codable {
    public let startMs: Double
    public let endMs: Double
    public let engagementScore: Double
    public let insight: String

    public init(
        startMs: Double,
        endMs: Double,
        engagementScore: Double,
        insight: String
    ) {
        self.startMs = startMs
        self.endMs = endMs
        self.engagementScore = engagementScore
        self.insight = insight
    }

    enum CodingKeys: String, CodingKey {
        case startMs = "start_ms"
        case endMs = "end_ms"
        case engagementScore = "engagement_score"
        case insight
    }
}
