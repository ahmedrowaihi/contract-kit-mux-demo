import Foundation

public struct WebhookModerateJob_Resources_Assets: Codable {
    public let id: String
    public let meta: WebhookModerateJob_Resources_Assets_Meta?
    public let passthrough: String?
    public let links: WebhookModerateJob_Resources_Assets_Links

    public init(
        id: String,
        meta: WebhookModerateJob_Resources_Assets_Meta? = nil,
        passthrough: String? = nil,
        links: WebhookModerateJob_Resources_Assets_Links
    ) {
        self.id = id
        self.meta = meta
        self.passthrough = passthrough
        self.links = links
    }

    enum CodingKeys: String, CodingKey {
        case id
        case meta
        case passthrough
        case links = "_links"
    }
}
