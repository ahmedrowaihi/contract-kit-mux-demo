import Foundation

public struct ListMonitoringMetricsResponse: Codable {
    public let data: [ListMonitoringMetricsResponse_Data]
    public let totalRowCount: Int64
    public let timeframe: [Int64]

    public init(
        data: [ListMonitoringMetricsResponse_Data],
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
