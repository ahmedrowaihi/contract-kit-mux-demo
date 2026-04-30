import Foundation

public struct ListVideoViewExportsResponse: Codable {
    public let data: [ExportDate]
    public let totalRowCount: Int32
    public let timeframe: [Int32]

    public init(
        data: [ExportDate],
        totalRowCount: Int32,
        timeframe: [Int32]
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
