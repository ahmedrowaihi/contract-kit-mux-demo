import Foundation

public struct CreateGenerateEngagementInsightsJobRequest: Codable {
    public let passthrough: String?
    public let parameters: GenerateEngagementInsightsJobParameters

    public init(
        passthrough: String? = nil,
        parameters: GenerateEngagementInsightsJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
