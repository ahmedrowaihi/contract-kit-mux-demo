import Foundation

public struct GenerateEngagementInsightsJobOutputs: Codable {
    public let momentInsights: [GenerateEngagementInsightsJobOutputs_MomentInsights]
    public let overallInsight: GenerateEngagementInsightsJobOutputs_OverallInsight

    public init(
        momentInsights: [GenerateEngagementInsightsJobOutputs_MomentInsights],
        overallInsight: GenerateEngagementInsightsJobOutputs_OverallInsight
    ) {
        self.momentInsights = momentInsights
        self.overallInsight = overallInsight
    }

    enum CodingKeys: String, CodingKey {
        case momentInsights = "moment_insights"
        case overallInsight = "overall_insight"
    }
}
