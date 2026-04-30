import Foundation

public struct GetOverallValuesResponse: Codable {
    public let data: OverallValues
    public let totalRowCount: Int64
    public let timeframe: [Int64]
    public let meta: GetOverallValuesResponse_Meta

    public init(
        data: OverallValues,
        totalRowCount: Int64,
        timeframe: [Int64],
        meta: GetOverallValuesResponse_Meta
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
