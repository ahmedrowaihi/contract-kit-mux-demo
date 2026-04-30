import Foundation

public struct MonitoringBreakdownValue: Codable {
    public let value: String
    public let negativeImpact: Int64
    public let metricValue: Double
    public let displayValue: String?
    public let concurrentViewers: Int64
    public let startingUpViewers: Int64

    public init(
        value: String,
        negativeImpact: Int64,
        metricValue: Double,
        displayValue: String? = nil,
        concurrentViewers: Int64,
        startingUpViewers: Int64
    ) {
        self.value = value
        self.negativeImpact = negativeImpact
        self.metricValue = metricValue
        self.displayValue = displayValue
        self.concurrentViewers = concurrentViewers
        self.startingUpViewers = startingUpViewers
    }

    enum CodingKeys: String, CodingKey {
        case value
        case negativeImpact = "negative_impact"
        case metricValue = "metric_value"
        case displayValue = "display_value"
        case concurrentViewers = "concurrent_viewers"
        case startingUpViewers = "starting_up_viewers"
    }
}
