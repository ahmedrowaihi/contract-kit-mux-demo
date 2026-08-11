import Foundation

public struct WebhookAssetShots: Codable {
    public let status: WebhookAssetShots_Status
    public let shotsManifestUrl: String?
    public let errors: WebhookAssetShots_Errors?

    public init(
        status: WebhookAssetShots_Status,
        shotsManifestUrl: String? = nil,
        errors: WebhookAssetShots_Errors? = nil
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
