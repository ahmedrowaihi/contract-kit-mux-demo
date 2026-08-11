import Foundation

public struct DirectiveListResponse: Codable {
    public let data: [Directive]
    public let totalRowCount: Int

    public init(
        data: [Directive],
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
