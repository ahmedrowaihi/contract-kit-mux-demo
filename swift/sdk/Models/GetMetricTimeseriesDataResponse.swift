import Foundation

public struct GetMetricTimeseriesDataResponse: Codable {
    public let data: [[String]]
    public let totalRowCount: Int64
    public let timeframe: [Int64]
    public let meta: GetMetricTimeseriesDataResponse_Meta

    public init(
        data: [[String]],
        totalRowCount: Int64,
        timeframe: [Int64],
        meta: GetMetricTimeseriesDataResponse_Meta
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
