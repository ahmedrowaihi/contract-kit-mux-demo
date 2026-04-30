import Foundation

public struct GetRealTimeHistogramTimeseriesResponse_Meta: Codable {
    public let bucketUnit: String
    public let buckets: [RealTimeHistogramTimeseriesBucket]

    public init(
        bucketUnit: String,
        buckets: [RealTimeHistogramTimeseriesBucket]
    ) {
        self.bucketUnit = bucketUnit
        self.buckets = buckets
    }

    enum CodingKeys: String, CodingKey {
        case bucketUnit = "bucket_unit"
        case buckets
    }
}
