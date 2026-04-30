import Foundation

public struct GetRealTimeHistogramTimeseriesResponse: Codable {
    public let meta: GetRealTimeHistogramTimeseriesResponse_Meta
    public let data: [RealTimeHistogramTimeseriesDatapoint]
    public let totalRowCount: Int64
    public let timeframe: [Int64]

    public init(
        meta: GetRealTimeHistogramTimeseriesResponse_Meta,
        data: [RealTimeHistogramTimeseriesDatapoint],
        totalRowCount: Int64,
        timeframe: [Int64]
    ) {
        self.meta = meta
        self.data = data
        self.totalRowCount = totalRowCount
        self.timeframe = timeframe
    }

    enum CodingKeys: String, CodingKey {
        case meta
        case data
        case totalRowCount = "total_row_count"
        case timeframe
    }
}
