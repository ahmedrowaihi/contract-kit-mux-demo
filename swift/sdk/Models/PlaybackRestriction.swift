import Foundation

public struct PlaybackRestriction: Codable {
    public let id: String
    public let createdAt: String
    public let updatedAt: String
    public let referrer: ReferrerDomainRestrictionSettings
    public let userAgent: UserAgentRestrictionSettings

    public init(
        id: String,
        createdAt: String,
        updatedAt: String,
        referrer: ReferrerDomainRestrictionSettings,
        userAgent: UserAgentRestrictionSettings
    ) {
        self.id = id
        self.createdAt = createdAt
        self.updatedAt = updatedAt
        self.referrer = referrer
        self.userAgent = userAgent
    }

    enum CodingKeys: String, CodingKey {
        case id
        case createdAt = "created_at"
        case updatedAt = "updated_at"
        case referrer
        case userAgent = "user_agent"
    }
}
