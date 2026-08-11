import Foundation

public struct WebhookEditCaptionsJob_Resources_Assets: Codable {
    public let id: String
    public let meta: WebhookEditCaptionsJob_Resources_Assets_Meta?
    public let passthrough: String?
    public let links: WebhookEditCaptionsJob_Resources_Assets_Links

    public init(
        id: String,
        meta: WebhookEditCaptionsJob_Resources_Assets_Meta? = nil,
        passthrough: String? = nil,
        links: WebhookEditCaptionsJob_Resources_Assets_Links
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
