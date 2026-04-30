import Foundation

public struct SlimlineAsset: Codable {
    public let id: String
    public let meta: SlimlineAsset_Meta?
    public let passthrough: String?
    public let links: SlimlineAsset_Links

    public init(
        id: String,
        meta: SlimlineAsset_Meta? = nil,
        passthrough: String? = nil,
        links: SlimlineAsset_Links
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
