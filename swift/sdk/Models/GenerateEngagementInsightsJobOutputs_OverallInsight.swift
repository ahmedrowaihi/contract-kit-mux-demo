import Foundation

public struct GenerateEngagementInsightsJobOutputs_OverallInsight: Codable {
    public let summary: String
    public let trends: [String]

    public init(
        summary: String,
        trends: [String]
    ) {
        self.summary = summary
        self.trends = trends
    }
}
