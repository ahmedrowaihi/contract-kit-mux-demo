import Foundation

public struct ReferrerDomainRestrictionSettings: Codable {
    public let allowedDomains: [String]?
    public let allowNoReferrer: Bool?

    public init(
        allowedDomains: [String]? = nil,
        allowNoReferrer: Bool? = nil
    ) {
        self.allowedDomains = allowedDomains
        self.allowNoReferrer = allowNoReferrer
    }

    enum CodingKeys: String, CodingKey {
        case allowedDomains = "allowed_domains"
        case allowNoReferrer = "allow_no_referrer"
    }
}
