import Foundation

public struct WebhookAssetWarning_Warning: Codable {
    public let type: String?
    public let message: String?

    public init(
        type: String? = nil,
        message: String? = nil
    ) {
        self.type = type
        self.message = message
    }
}
