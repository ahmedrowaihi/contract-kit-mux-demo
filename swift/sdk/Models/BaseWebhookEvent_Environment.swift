import Foundation

public struct BaseWebhookEvent_Environment: Codable {
    public let name: String
    public let id: String

    public init(
        name: String,
        id: String
    ) {
        self.name = name
        self.id = id
    }
}
