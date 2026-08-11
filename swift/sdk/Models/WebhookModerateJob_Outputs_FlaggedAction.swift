import Foundation

public struct WebhookModerateJob_Outputs_FlaggedAction: Codable {
    public let action: WebhookModerateJob_Outputs_FlaggedAction_Action
    public let deletedPlaybackIds: [String]

    public init(
        action: WebhookModerateJob_Outputs_FlaggedAction_Action,
        deletedPlaybackIds: [String]
    ) {
        self.action = action
        self.deletedPlaybackIds = deletedPlaybackIds
    }

    enum CodingKeys: String, CodingKey {
        case action
        case deletedPlaybackIds = "deleted_playback_ids"
    }
}
