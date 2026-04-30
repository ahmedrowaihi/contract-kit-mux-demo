import Foundation

public struct BaseWebhookEvent_Object: Codable {
    public let type: String
    public let id: String

    public init(
        type: String,
        id: String
    ) {
        self.type = type
        self.id = id
    }
}
