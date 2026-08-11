import Foundation

public struct GenerateEngagementInsightsJobResponse: Codable {
    public let data: GenerateEngagementInsightsJob

    public init(
        data: GenerateEngagementInsightsJob
    ) {
        self.data = data
    }
}
