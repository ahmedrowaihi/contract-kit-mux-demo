import Foundation

public struct WebhookModerateJob_Outputs: Codable {
    public let thumbnailScores: [WebhookModerateJob_Outputs_ThumbnailScores]
    public let maxScores: WebhookModerateJob_Outputs_MaxScores
    public let exceedsThreshold: Bool
    public let flaggedAction: WebhookModerateJob_Outputs_FlaggedAction?

    public init(
        thumbnailScores: [WebhookModerateJob_Outputs_ThumbnailScores],
        maxScores: WebhookModerateJob_Outputs_MaxScores,
        exceedsThreshold: Bool,
        flaggedAction: WebhookModerateJob_Outputs_FlaggedAction? = nil
    ) {
        self.thumbnailScores = thumbnailScores
        self.maxScores = maxScores
        self.exceedsThreshold = exceedsThreshold
        self.flaggedAction = flaggedAction
    }

    enum CodingKeys: String, CodingKey {
        case thumbnailScores = "thumbnail_scores"
        case maxScores = "max_scores"
        case exceedsThreshold = "exceeds_threshold"
        case flaggedAction = "flagged_action"
    }
}
