import Foundation

public struct GetMonitoringHistogramTimeseriesResponse: Codable {
    public let meta: GetMonitoringHistogramTimeseriesResponse_Meta
    public let data: [MonitoringHistogramTimeseriesDatapoint]
    public let totalRowCount: Int64
    public let timeframe: [Int64]

    public init(
        meta: GetMonitoringHistogramTimeseriesResponse_Meta,
        data: [MonitoringHistogramTimeseriesDatapoint],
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
