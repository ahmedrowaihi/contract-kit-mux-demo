import Foundation

public struct FindBestThumbnailsOutputSteering: Codable {
    public let scope: Any?
    public let selectionStrategy: FindBestThumbnailsSelectionStrategy?
    public let lookingFor: String?
    public let audience: String?
    public let campaignStyle: String?
    public let scoringPriorities: [FindBestThumbnailsScoringPriority]?

    public init(
        scope: Any? = nil,
        selectionStrategy: FindBestThumbnailsSelectionStrategy? = nil,
        lookingFor: String? = nil,
        audience: String? = nil,
        campaignStyle: String? = nil,
        scoringPriorities: [FindBestThumbnailsScoringPriority]? = nil
    ) {
        self.scope = scope
        self.selectionStrategy = selectionStrategy
        self.lookingFor = lookingFor
        self.audience = audience
        self.campaignStyle = campaignStyle
        self.scoringPriorities = scoringPriorities
    }

    enum CodingKeys: String, CodingKey {
        case scope
        case selectionStrategy = "selection_strategy"
        case lookingFor = "looking_for"
        case audience
        case campaignStyle = "campaign_style"
        case scoringPriorities = "scoring_priorities"
    }
}
