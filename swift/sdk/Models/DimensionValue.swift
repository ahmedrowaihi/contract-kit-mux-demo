import Foundation

public struct DimensionValue: Codable {
    public let value: String
    public let totalCount: Int64

    public init(
        value: String,
        totalCount: Int64
    ) {
        self.value = value
        self.totalCount = totalCount
    }

    enum CodingKeys: String, CodingKey {
        case value
        case totalCount = "total_count"
    }
}
