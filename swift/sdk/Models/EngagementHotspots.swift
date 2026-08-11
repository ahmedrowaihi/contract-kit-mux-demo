import Foundation

public struct EngagementHotspots: Codable {
    public let hotspots: [Hotspot]
    public let totalViews: Int64

    public init(
        hotspots: [Hotspot],
        totalViews: Int64
    ) {
        self.hotspots = hotspots
        self.totalViews = totalViews
    }

    enum CodingKeys: String, CodingKey {
        case hotspots
        case totalViews = "total_views"
    }
}
