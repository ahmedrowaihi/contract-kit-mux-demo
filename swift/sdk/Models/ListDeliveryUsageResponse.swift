import Foundation

public struct ListDeliveryUsageResponse: Codable {
    public let data: [DeliveryReport]
    public let totalRowCount: Int64
    public let timeframe: [Int64]
    public let limit: Int64

    public init(
        data: [DeliveryReport],
        totalRowCount: Int64,
        timeframe: [Int64],
        limit: Int64
    ) {
        self.data = data
        self.totalRowCount = totalRowCount
        self.timeframe = timeframe
        self.limit = limit
    }

    enum CodingKeys: String, CodingKey {
        case data
        case totalRowCount = "total_row_count"
        case timeframe
        case limit
    }
}
