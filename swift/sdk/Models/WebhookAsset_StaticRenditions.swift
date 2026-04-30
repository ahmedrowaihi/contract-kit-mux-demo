import Foundation

public struct WebhookAsset_StaticRenditions: Codable {
    public let status: WebhookAsset_StaticRenditions_Status?
    public let files: [WebhookAsset_StaticRenditions_Files]?

    public init(
        status: WebhookAsset_StaticRenditions_Status? = nil,
        files: [WebhookAsset_StaticRenditions_Files]? = nil
    ) {
        self.status = status
        self.files = files
    }
}
