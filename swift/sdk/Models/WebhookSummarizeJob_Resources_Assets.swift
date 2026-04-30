import Foundation

public struct WebhookSummarizeJob_Resources_Assets: Codable {
    public let id: String
    public let meta: WebhookSummarizeJob_Resources_Assets_Meta?
    public let passthrough: String?
    public let links: WebhookSummarizeJob_Resources_Assets_Links

    public init(
        id: String,
        meta: WebhookSummarizeJob_Resources_Assets_Meta? = nil,
        passthrough: String? = nil,
        links: WebhookSummarizeJob_Resources_Assets_Links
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
