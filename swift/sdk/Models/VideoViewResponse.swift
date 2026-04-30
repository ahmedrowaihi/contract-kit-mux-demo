import Foundation

public struct VideoViewResponse: Codable {
    public let data: VideoView
    public let timeframe: [Int64]
    public let totalRowCount: Int64

    public init(
        data: VideoView,
        timeframe: [Int64],
        totalRowCount: Int64
    ) {
        self.data = data
        self.timeframe = timeframe
        self.totalRowCount = totalRowCount
    }

    enum CodingKeys: String, CodingKey {
        case data
        case timeframe
        case totalRowCount = "total_row_count"
    }
}
