import Foundation

public struct MonitoringHistogramTimeseriesDatapoint: Codable {
    public let timestamp: String
    public let sum: Int64
    public let p95: Double
    public let median: Double
    public let maxPercentage: Double
    public let bucketValues: [MonitoringHistogramTimeseriesBucketValues]
    public let average: Double

    public init(
        timestamp: String,
        sum: Int64,
        p95: Double,
        median: Double,
        maxPercentage: Double,
        bucketValues: [MonitoringHistogramTimeseriesBucketValues],
        average: Double
    ) {
        self.timestamp = timestamp
        self.sum = sum
        self.p95 = p95
        self.median = median
        self.maxPercentage = maxPercentage
        self.bucketValues = bucketValues
        self.average = average
    }

    enum CodingKeys: String, CodingKey {
        case timestamp
        case sum
        case p95
        case median
        case maxPercentage = "max_percentage"
        case bucketValues = "bucket_values"
        case average
    }
}
