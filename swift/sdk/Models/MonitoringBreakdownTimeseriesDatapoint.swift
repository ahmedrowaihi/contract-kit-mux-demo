import Foundation

public struct MonitoringBreakdownTimeseriesDatapoint: Codable {
    public let value: String
    public let metricValue: Double
    public let concurrentViewers: Int64
    public let startingUpViewers: Int64

    public init(
        value: String,
        metricValue: Double,
        concurrentViewers: Int64,
        startingUpViewers: Int64
    ) {
        self.value = value
        self.metricValue = metricValue
        self.concurrentViewers = concurrentViewers
        self.startingUpViewers = startingUpViewers
    }

    enum CodingKeys: String, CodingKey {
        case value
        case metricValue = "metric_value"
        case concurrentViewers = "concurrent_viewers"
        case startingUpViewers = "starting_up_viewers"
    }
}
