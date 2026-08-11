import Foundation

public struct EngagementHeatmap: Codable {
    public let value: [Double]
    public let totalViews: Int64

    public init(
        value: [Double],
        totalViews: Int64
    ) {
        self.value = value
        self.totalViews = totalViews
    }

    enum CodingKeys: String, CodingKey {
        case value
        case totalViews = "total_views"
    }
}
