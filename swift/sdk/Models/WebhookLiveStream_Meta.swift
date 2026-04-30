import Foundation

public struct WebhookLiveStream_Meta: Codable {
    public let title: String?

    public init(
        title: String? = nil
    ) {
        self.title = title
    }
}
