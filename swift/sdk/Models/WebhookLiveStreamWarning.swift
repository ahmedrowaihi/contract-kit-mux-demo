import Foundation

public struct WebhookLiveStreamWarning: Codable {
    public let id: String?
    public let streamKey: String?
    public let activeAssetId: String?
    public let status: WebhookLiveStreamWarning_Status?
    public let passthrough: String?
    public let warning: WebhookLiveStreamWarning_Warning?

    public init(
        id: String? = nil,
        streamKey: String? = nil,
        activeAssetId: String? = nil,
        status: WebhookLiveStreamWarning_Status? = nil,
        passthrough: String? = nil,
        warning: WebhookLiveStreamWarning_Warning? = nil
    ) {
        self.id = id
        self.streamKey = streamKey
        self.activeAssetId = activeAssetId
        self.status = status
        self.passthrough = passthrough
        self.warning = warning
    }

    enum CodingKeys: String, CodingKey {
        case id
        case streamKey = "stream_key"
        case activeAssetId = "active_asset_id"
        case status
        case passthrough
        case warning
    }
}
