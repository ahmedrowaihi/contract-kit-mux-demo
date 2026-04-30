import Foundation

public struct WebhookAssetWarning: Codable {
    public let id: String?
    public let liveStreamId: String?
    public let sourceAssetId: String?
    public let uploadId: String?
    public let status: WebhookAssetWarning_Status?
    public let passthrough: String?
    public let warning: WebhookAssetWarning_Warning?

    public init(
        id: String? = nil,
        liveStreamId: String? = nil,
        sourceAssetId: String? = nil,
        uploadId: String? = nil,
        status: WebhookAssetWarning_Status? = nil,
        passthrough: String? = nil,
        warning: WebhookAssetWarning_Warning? = nil
    ) {
        self.id = id
        self.liveStreamId = liveStreamId
        self.sourceAssetId = sourceAssetId
        self.uploadId = uploadId
        self.status = status
        self.passthrough = passthrough
        self.warning = warning
    }

    enum CodingKeys: String, CodingKey {
        case id
        case liveStreamId = "live_stream_id"
        case sourceAssetId = "source_asset_id"
        case uploadId = "upload_id"
        case status
        case passthrough
        case warning
    }
}
