import Foundation

public struct PlaybackID: Codable {
    public let id: String
    public let policy: PlaybackPolicy
    public let drmConfigurationId: String?

    public init(
        id: String,
        policy: PlaybackPolicy,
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
