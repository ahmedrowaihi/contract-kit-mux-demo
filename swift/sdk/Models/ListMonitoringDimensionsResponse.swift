import Foundation

public struct ListMonitoringDimensionsResponse: Codable {
    public let data: [ListMonitoringDimensionsResponse_Data]
    public let totalRowCount: Int64
    public let timeframe: [Int64]

    public init(
        data: [ListMonitoringDimensionsResponse_Data],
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
