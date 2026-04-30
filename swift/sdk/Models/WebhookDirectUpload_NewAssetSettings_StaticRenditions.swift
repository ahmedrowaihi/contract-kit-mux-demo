import Foundation

public struct WebhookDirectUpload_NewAssetSettings_StaticRenditions: Codable {
    public let resolution: WebhookDirectUpload_NewAssetSettings_StaticRenditions_Resolution
    public let passthrough: String?

    public init(
        resolution: WebhookDirectUpload_NewAssetSettings_StaticRenditions_Resolution,
        passthrough: String? = nil
    ) {
        self.resolution = resolution
        self.passthrough = passthrough
    }
}
