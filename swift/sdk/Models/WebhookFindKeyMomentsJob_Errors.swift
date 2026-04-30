import Foundation

public struct WebhookFindKeyMomentsJob_Errors: Codable {
    public let type: String
    public let message: String
    public let retryable: Bool?

    public init(
        type: String,
        message: String,
        retryable: Bool? = nil
    ) {
        self.type = type
        self.message = message
        self.retryable = retryable
    }
}
