import Foundation

public struct CreatePlaybackIDRequest: Codable {
    public let policy: PlaybackPolicy?
    public let drmConfigurationId: String?

    public init(
        policy: PlaybackPolicy? = nil,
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
