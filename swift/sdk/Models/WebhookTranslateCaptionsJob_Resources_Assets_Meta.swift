import Foundation

public struct WebhookTranslateCaptionsJob_Resources_Assets_Meta: Codable {
    public let title: String?
    public let creatorId: String?
    public let externalId: String?

    public init(
        title: String? = nil,
        creatorId: String? = nil,
        externalId: String? = nil
    ) {
        self.title = title
        self.creatorId = creatorId
        self.externalId = externalId
    }

    enum CodingKeys: String, CodingKey {
        case title
        case creatorId = "creator_id"
        case externalId = "external_id"
    }
}
