import Foundation

public struct GetMonitoringBreakdownTimeseriesResponse: Codable {
    public let data: [MonitoringBreakdownTimeseriesValues]
    public let totalRowCount: Int64
    public let timeframe: [Int64]

    public init(
        data: [MonitoringBreakdownTimeseriesValues],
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
