import Foundation

public struct Score: Codable {
    public let watchTime: Int64?
    public let viewCount: Int64?
    public let uniqueViewers: Int64?
    public let startedViews: Int64?
    public let totalPlayingTime: Int64?
    public let name: String
    public let endedViews: Int64?
    public let value: Double?
    public let type: String?
    public let metric: String?
    public let items: [Metric]?

    public init(
        watchTime: Int64? = nil,
        viewCount: Int64? = nil,
        uniqueViewers: Int64? = nil,
        startedViews: Int64? = nil,
        totalPlayingTime: Int64? = nil,
        name: String,
        endedViews: Int64? = nil,
        value: Double? = nil,
        type: String? = nil,
        metric: String? = nil,
        items: [Metric]? = nil
    ) {
        self.watchTime = watchTime
        self.viewCount = viewCount
        self.uniqueViewers = uniqueViewers
        self.startedViews = startedViews
        self.totalPlayingTime = totalPlayingTime
        self.name = name
        self.endedViews = endedViews
        self.value = value
        self.type = type
        self.metric = metric
        self.items = items
    }

    enum CodingKeys: String, CodingKey {
        case watchTime = "watch_time"
        case viewCount = "view_count"
        case uniqueViewers = "unique_viewers"
        case startedViews = "started_views"
        case totalPlayingTime = "total_playing_time"
        case name
        case endedViews = "ended_views"
        case value
        case type
        case metric
        case items
    }
}
