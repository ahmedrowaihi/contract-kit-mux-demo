import Foundation

public struct DirectiveRunListResponse: Codable {
    public let data: [DirectiveRunDetail]
    public let totalRowCount: Int

    public init(
        data: [DirectiveRunDetail],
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
