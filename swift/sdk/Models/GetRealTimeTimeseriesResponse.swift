import Foundation

public struct GetRealTimeTimeseriesResponse: Codable {
    public let data: [RealTimeTimeseriesDatapoint]
    public let totalRowCount: Int64
    public let timeframe: [Int64]

    public init(
        data: [RealTimeTimeseriesDatapoint],
        totalRowCount: Int64,
        timeframe: [Int64]
    ) {
        self.data = data
        self.totalRowCount = totalRowCount
        self.timeframe = timeframe
    }

    enum CodingKeys: String, CodingKey {
        case data
        case totalRowCount = "total_row_count"
        case timeframe
    }
}
