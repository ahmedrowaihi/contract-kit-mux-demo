import Foundation

public struct GetMonitoringHistogramTimeseriesResponse_Meta: Codable {
    public let bucketUnit: String
    public let buckets: [MonitoringHistogramTimeseriesBucket]

    public init(
        bucketUnit: String,
        buckets: [MonitoringHistogramTimeseriesBucket]
    ) {
        self.bucketUnit = bucketUnit
        self.buckets = buckets
    }

    enum CodingKeys: String, CodingKey {
        case bucketUnit = "bucket_unit"
        case buckets
    }
}
