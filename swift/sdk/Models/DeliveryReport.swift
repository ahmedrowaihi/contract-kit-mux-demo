import Foundation

public struct DeliveryReport: Codable {
    public let liveStreamId: String?
    public let assetId: String
    public let passthrough: String?
    public let createdAt: String
    public let deletedAt: String?
    public let assetState: DeliveryReport_AssetState
    public let assetDuration: Double
    public let assetResolutionTier: DeliveryReport_AssetResolutionTier
    public let assetEncodingTier: DeliveryReport_AssetEncodingTier
    public let assetVideoQuality: DeliveryReport_AssetVideoQuality?
    public let deliveredSeconds: Double
    public let deliveredSecondsByResolution: DeliveryReport_DeliveredSecondsByResolution

    public init(
        liveStreamId: String? = nil,
        assetId: String,
        passthrough: String? = nil,
        createdAt: String,
        deletedAt: String? = nil,
        assetState: DeliveryReport_AssetState,
        assetDuration: Double,
        assetResolutionTier: DeliveryReport_AssetResolutionTier,
        assetEncodingTier: DeliveryReport_AssetEncodingTier,
        assetVideoQuality: DeliveryReport_AssetVideoQuality? = nil,
        deliveredSeconds: Double,
        deliveredSecondsByResolution: DeliveryReport_DeliveredSecondsByResolution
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
