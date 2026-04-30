import Foundation

public struct ListAnnotationsResponse: Codable {
    public let data: [Annotation]
    public let totalRowCount: Int
    public let timeframe: [Any]?

    public init(
        data: [Annotation],
        totalRowCount: Int,
        timeframe: [Any]? = nil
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
