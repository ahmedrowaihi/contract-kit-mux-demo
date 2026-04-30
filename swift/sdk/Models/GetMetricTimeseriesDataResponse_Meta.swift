import Foundation

public struct GetMetricTimeseriesDataResponse_Meta: Codable {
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
