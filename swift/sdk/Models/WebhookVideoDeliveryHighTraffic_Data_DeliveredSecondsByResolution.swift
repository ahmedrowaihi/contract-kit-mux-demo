import Foundation

public struct WebhookVideoDeliveryHighTraffic_Data_DeliveredSecondsByResolution: Codable {
    public let tier2160p: Double?
    public let tier1440p: Double?
    public let tier1080p: Double?
    public let tier720p: Double?
    public let tierAudioOnly: Double?

    public init(
        tier2160p: Double? = nil,
        tier1440p: Double? = nil,
        tier1080p: Double? = nil,
        tier720p: Double? = nil,
        tierAudioOnly: Double? = nil
    ) {
        self.tier2160p = tier2160p
        self.tier1440p = tier1440p
        self.tier1080p = tier1080p
        self.tier720p = tier720p
        self.tierAudioOnly = tierAudioOnly
    }

    enum CodingKeys: String, CodingKey {
        case tier2160p = "tier_2160p"
        case tier1440p = "tier_1440p"
        case tier1080p = "tier_1080p"
        case tier720p = "tier_720p"
        case tierAudioOnly = "tier_audio_only"
    }
}
