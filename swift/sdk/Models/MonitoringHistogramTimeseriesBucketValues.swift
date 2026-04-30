import Foundation

public struct MonitoringHistogramTimeseriesBucketValues: Codable {
    public let percentage: Double
    public let count: Int64

    public init(
        percentage: Double,
        count: Int64
    ) {
        self.percentage = percentage
        self.count = count
    }
}
