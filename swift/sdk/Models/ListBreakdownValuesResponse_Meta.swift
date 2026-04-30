import Foundation

public struct ListBreakdownValuesResponse_Meta: Codable {
    public let granularity: String?
    public let aggregation: String?

    public init(
        granularity: String? = nil,
        aggregation: String? = nil
    ) {
        self.granularity = granularity
        self.aggregation = aggregation
    }
}
