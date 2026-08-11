import Foundation

public struct WebhookAsset_Shots: Codable {
    public let status: WebhookAsset_Shots_Status
    public let shotsManifestUrl: String?
    public let errors: WebhookAsset_Shots_Errors?

    public init(
        status: WebhookAsset_Shots_Status,
        shotsManifestUrl: String? = nil,
        errors: WebhookAsset_Shots_Errors? = nil
    ) {
        self.status = status
        self.shotsManifestUrl = shotsManifestUrl
        self.errors = errors
    }

    enum CodingKeys: String, CodingKey {
        case status
        case shotsManifestUrl = "shots_manifest_url"
        case errors
    }
}
