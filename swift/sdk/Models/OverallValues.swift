import Foundation

public struct OverallValues: Codable {
    public let value: Double
    public let totalWatchTime: Int64
    public let totalViews: Int64
    public let totalPlayingTime: Int64
    public let globalValue: Double?

    public init(
        value: Double,
        totalWatchTime: Int64,
        totalViews: Int64,
        totalPlayingTime: Int64,
        globalValue: Double? = nil
    ) {
        self.value = value
        self.totalWatchTime = totalWatchTime
        self.totalViews = totalViews
        self.totalPlayingTime = totalPlayingTime
        self.globalValue = globalValue
    }

    enum CodingKeys: String, CodingKey {
        case value
        case totalWatchTime = "total_watch_time"
        case totalViews = "total_views"
        case totalPlayingTime = "total_playing_time"
        case globalValue = "global_value"
    }
}
