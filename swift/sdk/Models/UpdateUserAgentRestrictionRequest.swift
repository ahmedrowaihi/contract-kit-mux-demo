import Foundation

public struct UpdateUserAgentRestrictionRequest: Codable {
    public let allowNoUserAgent: Bool
    public let allowHighRiskUserAgent: Bool

    public init(
        allowNoUserAgent: Bool,
        allowHighRiskUserAgent: Bool
    ) {
        self.allowNoUserAgent = allowNoUserAgent
        self.allowHighRiskUserAgent = allowHighRiskUserAgent
    }

    enum CodingKeys: String, CodingKey {
        case allowNoUserAgent = "allow_no_user_agent"
        case allowHighRiskUserAgent = "allow_high_risk_user_agent"
    }
}
