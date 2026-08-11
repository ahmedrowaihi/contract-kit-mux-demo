import Foundation

public struct ModerateJobOutputs: Codable {
    public let thumbnailScores: [ModerateJobOutputs_ThumbnailScores]
    public let maxScores: ModerateJobOutputs_MaxScores
    public let exceedsThreshold: Bool
    public let flaggedAction: ModerateJobOutputs_FlaggedAction?

    public init(
        thumbnailScores: [ModerateJobOutputs_ThumbnailScores],
        maxScores: ModerateJobOutputs_MaxScores,
        exceedsThreshold: Bool,
        flaggedAction: ModerateJobOutputs_FlaggedAction? = nil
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
