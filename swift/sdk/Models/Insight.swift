import Foundation

public struct Insight: Codable {
    public let totalWatchTime: Int64
    public let totalPlayingTime: Int64
    public let totalViews: Int64
    public let negativeImpactScore: Float
    public let metric: Double
    public let filterValue: String
    public let filterColumn: String

    public init(
        totalWatchTime: Int64,
        totalPlayingTime: Int64,
        totalViews: Int64,
        negativeImpactScore: Float,
        metric: Double,
        filterValue: String,
        filterColumn: String
    ) {
        self.totalWatchTime = totalWatchTime
        self.totalPlayingTime = totalPlayingTime
        self.totalViews = totalViews
        self.negativeImpactScore = negativeImpactScore
        self.metric = metric
        self.filterValue = filterValue
        self.filterColumn = filterColumn
    }

    enum CodingKeys: String, CodingKey {
        case totalWatchTime = "total_watch_time"
        case totalPlayingTime = "total_playing_time"
        case totalViews = "total_views"
        case negativeImpactScore = "negative_impact_score"
        case metric
        case filterValue = "filter_value"
        case filterColumn = "filter_column"
    }
}
