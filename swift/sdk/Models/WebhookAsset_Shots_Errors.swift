import Foundation

public struct WebhookAsset_Shots_Errors: Codable {
    public let type: String?
    public let messages: [String]?

    public init(
        type: String? = nil,
        messages: [String]? = nil
    ) {
        self.type = type
        self.messages = messages
    }
}
