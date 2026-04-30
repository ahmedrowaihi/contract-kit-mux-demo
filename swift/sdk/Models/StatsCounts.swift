import Foundation

public struct StatsCounts: Codable {
    public let views: Any?
    public let viewers: Any?
    public let updatedAt: Any?

    public init(
        views: Any? = nil,
        viewers: Any? = nil,
        updatedAt: Any? = nil
    ) {
        self.views = views
        self.viewers = viewers
        self.updatedAt = updatedAt
    }

    enum CodingKeys: String, CodingKey {
        case views
        case viewers
        case updatedAt = "updated_at"
    }
}
