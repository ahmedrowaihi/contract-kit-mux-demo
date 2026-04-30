import Foundation

public struct WebhookAsset_PlaybackIds: Codable {
    public let id: String
    public let policy: WebhookAsset_PlaybackIds_Policy
    public let drmConfigurationId: String?

    public init(
        id: String,
        policy: WebhookAsset_PlaybackIds_Policy,
        drmConfigurationId: String? = nil
    ) {
        self.id = id
        self.policy = policy
        self.drmConfigurationId = drmConfigurationId
    }

    enum CodingKeys: String, CodingKey {
        case id
        case policy
        case drmConfigurationId = "drm_configuration_id"
    }
}
