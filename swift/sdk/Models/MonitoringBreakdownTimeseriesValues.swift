import Foundation

public struct MonitoringBreakdownTimeseriesValues: Codable {
    public let values: [MonitoringBreakdownTimeseriesDatapoint]
    public let date: String

    public init(
        values: [MonitoringBreakdownTimeseriesDatapoint],
        date: String
    ) {
        self.values = values
        self.date = date
    }
}
