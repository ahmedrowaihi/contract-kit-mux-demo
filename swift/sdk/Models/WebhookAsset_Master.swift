import Foundation

public struct WebhookAsset_Master: Codable {
    public let status: WebhookAsset_Master_Status?
    public let url: String?

    public init(
        status: WebhookAsset_Master_Status? = nil,
        url: String? = nil
    ) {
        self.status = status
        self.url = url
    }
}
