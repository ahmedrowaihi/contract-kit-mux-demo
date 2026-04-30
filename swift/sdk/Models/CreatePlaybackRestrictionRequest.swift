import Foundation

public struct CreatePlaybackRestrictionRequest: Codable {
    public let referrer: ReferrerDomainRestrictionRequest
    public let userAgent: UserAgentRestrictionRequest

    public init(
        referrer: ReferrerDomainRestrictionRequest,
        userAgent: UserAgentRestrictionRequest
    ) {
        self.referrer = referrer
        self.userAgent = userAgent
    }

    enum CodingKeys: String, CodingKey {
        case referrer
        case userAgent = "user_agent"
    }
}
