import Foundation

public struct WebhookLiveStream_NewAssetSettings_StaticRenditions: Codable {
    public let resolution: WebhookLiveStream_NewAssetSettings_StaticRenditions_Resolution
    public let passthrough: String?

    public init(
        resolution: WebhookLiveStream_NewAssetSettings_StaticRenditions_Resolution,
        passthrough: String? = nil
    ) {
        self.resolution = resolution
        self.passthrough = passthrough
    }
}
