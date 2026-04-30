import Foundation

public struct UserAgentRestrictionSettings: Codable {
    public let allowNoUserAgent: Bool?
    public let allowHighRiskUserAgent: Bool?

    public init(
        allowNoUserAgent: Bool? = nil,
        allowHighRiskUserAgent: Bool? = nil
    ) {
        self.allowNoUserAgent = allowNoUserAgent
        self.allowHighRiskUserAgent = allowHighRiskUserAgent
    }

    enum CodingKeys: String, CodingKey {
        case allowNoUserAgent = "allow_no_user_agent"
        case allowHighRiskUserAgent = "allow_high_risk_user_agent"
    }
}
