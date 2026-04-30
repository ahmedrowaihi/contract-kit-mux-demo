import Foundation

public struct WebhookAskQuestionsJob_Resources_Assets: Codable {
    public let id: String
    public let meta: WebhookAskQuestionsJob_Resources_Assets_Meta?
    public let passthrough: String?
    public let links: WebhookAskQuestionsJob_Resources_Assets_Links

    public init(
        id: String,
        meta: WebhookAskQuestionsJob_Resources_Assets_Meta? = nil,
        passthrough: String? = nil,
        links: WebhookAskQuestionsJob_Resources_Assets_Links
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
