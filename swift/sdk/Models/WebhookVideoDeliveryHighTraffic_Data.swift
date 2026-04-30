import Foundation

public struct WebhookVideoDeliveryHighTraffic_Data: Codable {
    public let liveStreamId: String?
    public let assetId: String
    public let passthrough: String?
    public let createdAt: Int32
    public let deletedAt: Int32?
    public let assetState: WebhookVideoDeliveryHighTraffic_Data_AssetState
    public let assetDuration: Double
    public let assetResolutionTier: WebhookVideoDeliveryHighTraffic_Data_AssetResolutionTier
    public let assetEncodingTier: WebhookVideoDeliveryHighTraffic_Data_AssetEncodingTier
    public let assetVideoQuality: WebhookVideoDeliveryHighTraffic_Data_AssetVideoQuality?
    public let deliveredSeconds: Double
    public let deliveredSecondsByResolution: WebhookVideoDeliveryHighTraffic_Data_DeliveredSecondsByResolution

    public init(
        liveStreamId: String? = nil,
        assetId: String,
        passthrough: String? = nil,
        createdAt: Int32,
        deletedAt: Int32? = nil,
        assetState: WebhookVideoDeliveryHighTraffic_Data_AssetState,
        assetDuration: Double,
        assetResolutionTier: WebhookVideoDeliveryHighTraffic_Data_AssetResolutionTier,
        assetEncodingTier: WebhookVideoDeliveryHighTraffic_Data_AssetEncodingTier,
        assetVideoQuality: WebhookVideoDeliveryHighTraffic_Data_AssetVideoQuality? = nil,
        deliveredSeconds: Double,
        deliveredSecondsByResolution: WebhookVideoDeliveryHighTraffic_Data_DeliveredSecondsByResolution
    ) {
        self.liveStreamId = liveStreamId
        self.assetId = assetId
        self.passthrough = passthrough
        self.createdAt = createdAt
        self.deletedAt = deletedAt
        self.assetState = assetState
        self.assetDuration = assetDuration
        self.assetResolutionTier = assetResolutionTier
        self.assetEncodingTier = assetEncodingTier
        self.assetVideoQuality = assetVideoQuality
        self.deliveredSeconds = deliveredSeconds
        self.deliveredSecondsByResolution = deliveredSecondsByResolution
    }

    enum CodingKeys: String, CodingKey {
        case liveStreamId = "live_stream_id"
        case assetId = "asset_id"
        case passthrough
        case createdAt = "created_at"
        case deletedAt = "deleted_at"
        case assetState = "asset_state"
        case assetDuration = "asset_duration"
        case assetResolutionTier = "asset_resolution_tier"
        case assetEncodingTier = "asset_encoding_tier"
        case assetVideoQuality = "asset_video_quality"
        case deliveredSeconds = "delivered_seconds"
        case deliveredSecondsByResolution = "delivered_seconds_by_resolution"
    }
}
