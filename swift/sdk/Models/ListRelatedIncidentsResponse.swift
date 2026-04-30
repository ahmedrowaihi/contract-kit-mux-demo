import Foundation

public struct ListRelatedIncidentsResponse: Codable {
    public let data: [Incident]
    public let totalRowCount: Int64
    public let timeframe: [Int64]

    public init(
        data: [Incident],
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
