import Foundation

public struct GetMonitoringBreakdownResponse: Codable {
    public let data: [MonitoringBreakdownValue]
    public let totalRowCount: Int64
    public let timeframe: [Int64]

    public init(
        data: [MonitoringBreakdownValue],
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
