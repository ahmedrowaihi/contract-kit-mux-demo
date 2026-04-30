import Foundation

public struct ListInsightsResponse: Codable {
    public let data: [Insight]
    public let totalRowCount: Int64
    public let timeframe: [Int64]
    public let meta: ListInsightsResponse_Meta

    public init(
        data: [Insight],
        totalRowCount: Int64,
        timeframe: [Int64],
        meta: ListInsightsResponse_Meta
    ) {
        self.data = data
        self.totalRowCount = totalRowCount
        self.timeframe = timeframe
        self.meta = meta
    }

    enum CodingKeys: String, CodingKey {
        case data
        case totalRowCount = "total_row_count"
        case timeframe
        case meta
    }
}
