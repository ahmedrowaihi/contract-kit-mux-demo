import Foundation

public struct ListJobsResponse: Codable {
    public let data: [JobSummary]
    public let totalRowCount: Int

    public init(
        data: [JobSummary],
        totalRowCount: Int
    ) {
        self.data = data
        self.totalRowCount = totalRowCount
    }

    enum CodingKeys: String, CodingKey {
        case data
        case totalRowCount = "total_row_count"
    }
}
