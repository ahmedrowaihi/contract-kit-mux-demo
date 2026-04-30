import Foundation

public struct WebhookDirectUpload_NewAssetSettings_AdvancedPlaybackPolicies: Codable {
    public let policy: WebhookDirectUpload_NewAssetSettings_AdvancedPlaybackPolicies_Policy?
    public let drmConfigurationId: String?

    public init(
        policy: WebhookDirectUpload_NewAssetSettings_AdvancedPlaybackPolicies_Policy? = nil,
        drmConfigurationId: String? = nil
    ) {
        self.policy = policy
        self.drmConfigurationId = drmConfigurationId
    }

    enum CodingKeys: String, CodingKey {
        case policy
        case drmConfigurationId = "drm_configuration_id"
    }
}
