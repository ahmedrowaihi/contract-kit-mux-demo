import Foundation

public struct ListBreakdownValuesResponse: Codable {
    public let data: [BreakdownValue]
    public let totalRowCount: Int64
    public let timeframe: [Int64]
    public let meta: ListBreakdownValuesResponse_Meta

    public init(
        data: [BreakdownValue],
        totalRowCount: Int64,
        timeframe: [Int64],
        meta: ListBreakdownValuesResponse_Meta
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
