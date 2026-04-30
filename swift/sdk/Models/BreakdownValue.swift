import Foundation

public struct BreakdownValue: Codable {
    public let views: Int64
    public let value: Double
    public let totalWatchTime: Int64
    public let totalPlayingTime: Int64
    public let negativeImpact: Int32
    public let field: String

    public init(
        views: Int64,
        value: Double,
        totalWatchTime: Int64,
        totalPlayingTime: Int64,
        negativeImpact: Int32,
        field: String
    ) {
        self.views = views
        self.value = value
        self.totalWatchTime = totalWatchTime
        self.totalPlayingTime = totalPlayingTime
        self.negativeImpact = negativeImpact
        self.field = field
    }

    enum CodingKeys: String, CodingKey {
        case views
        case value
        case totalWatchTime = "total_watch_time"
        case totalPlayingTime = "total_playing_time"
        case negativeImpact = "negative_impact"
        case field
    }
}
